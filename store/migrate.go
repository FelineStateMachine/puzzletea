package store

import (
	"database/sql"
	"fmt"

	"github.com/FelineStateMachine/puzzletea/internal/legacypreset"
)

const currentSchemaVersion = 9

// sqlExecer is the subset of *sql.DB and *sql.Tx that migrations use, so
// each migration can run inside its own transaction.
type sqlExecer interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type migration struct {
	version int
	name    string
	apply   func(sqlExecer) error
}

var schemaMigrations = []migration{
	{version: 1, name: "create games table", apply: createGamesSchema},
	{version: 2, name: "add game metadata columns", apply: migrateGameMetadata},
	{version: 3, name: "refresh stats views", apply: refreshStatsViews},
	{version: 4, name: "add difficulty metadata", apply: migrateDifficultyMetadata},
	{version: 5, name: "add variant metadata", apply: migrateVariantMetadata},
	{version: 6, name: "backfill Elo for named difficulty presets", apply: backfillLegacyModeElo},
	{version: 7, name: "drop preferred mode from stats views", apply: refreshStatsViews},
	{version: 8, name: "add active play time", apply: ensureActivePlayColumn},
	{version: 9, name: "add weekly XP to stats views and index games", apply: refreshStatsViewsAndIndexes},
}

type gameRowMeta struct {
	ID       int64
	Name     string
	GameType string
	Mode     string
	GameID   string
	ModeID   string
	RunKind  string
}

func runMigrations(db *sql.DB) error {
	if err := ensureSchemaMigrationsTable(db); err != nil {
		return err
	}

	version, err := schemaVersion(db)
	if err != nil {
		return err
	}
	if version == 0 {
		version, err = detectSchemaVersion(db)
		if err != nil {
			return err
		}
		if version == 0 {
			// A fresh database gets the current schema in one step instead of
			// replaying every historical migration.
			return inTx(db, func(tx sqlExecer) error {
				if err := createCurrentSchema(tx); err != nil {
					return err
				}
				return setSchemaVersion(tx, currentSchemaVersion)
			})
		}
		if err := setSchemaVersion(db, version); err != nil {
			return err
		}
	}

	for _, m := range schemaMigrations {
		if m.version <= version {
			continue
		}
		err := inTx(db, func(tx sqlExecer) error {
			if err := m.apply(tx); err != nil {
				return fmt.Errorf("applying migration %d (%s): %w", m.version, m.name, err)
			}
			return setSchemaVersion(tx, m.version)
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// inTx runs fn in a transaction, so a failed migration leaves the database at
// its previous schema version instead of half-applied.
func inTx(db *sql.DB, fn func(sqlExecer) error) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("starting migration transaction: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing migration: %w", err)
	}
	return nil
}

func createCurrentSchema(db sqlExecer) error {
	if err := createGamesSchema(db); err != nil {
		return err
	}
	return refreshStatsViewsAndIndexes(db)
}

func refreshStatsViewsAndIndexes(db sqlExecer) error {
	if err := refreshStatsViews(db); err != nil {
		return err
	}
	if _, err := db.Exec(createGamesIndexesSQL); err != nil {
		return fmt.Errorf("creating games indexes: %w", err)
	}
	return nil
}

func ensureSchemaMigrationsTable(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS schema_migrations (
    id         INTEGER PRIMARY KEY CHECK(id = 1),
    version    INTEGER NOT NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);`)
	if err != nil {
		return fmt.Errorf("creating schema_migrations table: %w", err)
	}
	return nil
}

func schemaVersion(db sqlExecer) (int, error) {
	var version int
	err := db.QueryRow(`SELECT version FROM schema_migrations WHERE id = 1`).Scan(&version)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("reading schema version: %w", err)
	}
	return version, nil
}

func setSchemaVersion(db sqlExecer, version int) error {
	_, err := db.Exec(`
INSERT INTO schema_migrations (id, version)
VALUES (1, ?)
ON CONFLICT(id) DO UPDATE
SET version = excluded.version,
    updated_at = CURRENT_TIMESTAMP
`, version)
	if err != nil {
		return fmt.Errorf("writing schema version %d: %w", version, err)
	}
	return nil
}

func detectSchemaVersion(db sqlExecer) (int, error) {
	exists, err := tableExists(db, "games")
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, nil
	}

	columns, err := tableColumns(db, "games")
	if err != nil {
		return 0, err
	}

	required := []string{
		"game_id",
		"mode_id",
		"run_kind",
		"run_date",
		"week_year",
		"week_number",
		"week_index",
		"seed_text",
	}
	for _, column := range required {
		if !columns[column] {
			return 1, nil
		}
	}
	for _, column := range []string{"target_difficulty_elo", "actual_difficulty_elo", "difficulty_confidence"} {
		if !columns[column] {
			return 2, nil
		}
	}
	for _, column := range []string{"variant_id", "variant"} {
		if !columns[column] {
			return 4, nil
		}
	}

	return 5, nil
}

func createGamesSchema(db sqlExecer) error {
	if _, err := db.Exec(createTableSQL); err != nil {
		return fmt.Errorf("creating games table: %w", err)
	}
	return nil
}

func migrateGameMetadata(db sqlExecer) error {
	if err := ensureGameColumns(db); err != nil {
		return err
	}
	if err := backfillGameMetadata(db); err != nil {
		return err
	}
	return nil
}

func refreshStatsViews(db sqlExecer) error {
	if _, err := db.Exec(`DROP VIEW IF EXISTS category_stats`); err != nil {
		return fmt.Errorf("dropping category_stats view: %w", err)
	}
	if _, err := db.Exec(`DROP VIEW IF EXISTS mode_stats`); err != nil {
		return fmt.Errorf("dropping mode_stats view: %w", err)
	}
	if _, err := db.Exec(createCategoryStatsViewSQL); err != nil {
		return fmt.Errorf("creating category_stats view: %w", err)
	}
	if _, err := db.Exec(createModeStatsViewSQL); err != nil {
		return fmt.Errorf("creating mode_stats view: %w", err)
	}
	return nil
}

func migrateDifficultyMetadata(db sqlExecer) error {
	if err := ensureDifficultyColumns(db); err != nil {
		return err
	}
	return refreshStatsViews(db)
}

func migrateVariantMetadata(db sqlExecer) error {
	if err := ensureVariantColumns(db); err != nil {
		return err
	}
	if err := backfillVariantMetadata(db); err != nil {
		return err
	}
	return refreshStatsViews(db)
}

func backfillLegacyModeElo(db sqlExecer) error {
	rows, err := db.Query(`SELECT id, game_id, game_type, mode_id, mode FROM games
		WHERE target_difficulty_elo IS NULL AND actual_difficulty_elo IS NULL`)
	if err != nil {
		return fmt.Errorf("querying records without Elo: %w", err)
	}
	type update struct {
		id       int64
		elo      int
		gameType string
	}
	var updates []update
	for rows.Next() {
		var (
			id                             int64
			gameID, gameType, modeID, mode string
		)
		if err := rows.Scan(&id, &gameID, &gameType, &modeID, &mode); err != nil {
			rows.Close()
			return fmt.Errorf("scanning record without Elo: %w", err)
		}
		elo, ok := legacypreset.Elo(gameType, mode)
		if !ok {
			elo, ok = legacypreset.Elo(gameID, modeID)
		}
		if ok {
			updates = append(updates, update{id: id, elo: int(elo), gameType: gameType})
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("reading records without Elo: %w", err)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, u := range updates {
		if _, err := db.Exec(
			`UPDATE games SET target_difficulty_elo = ?, variant = ?, variant_id = ? WHERE id = ?`,
			u.elo, u.gameType, CanonicalModeID(u.gameType), u.id,
		); err != nil {
			return fmt.Errorf("backfilling Elo for record %d: %w", u.id, err)
		}
	}
	return refreshStatsViews(db)
}

func ensureGameColumns(db sqlExecer) error {
	columns := []struct {
		name       string
		definition string
	}{
		{name: "game_id", definition: "TEXT NOT NULL DEFAULT ''"},
		{name: "variant_id", definition: "TEXT NOT NULL DEFAULT ''"},
		{name: "variant", definition: "TEXT NOT NULL DEFAULT ''"},
		{name: "mode_id", definition: "TEXT NOT NULL DEFAULT ''"},
		{name: "run_kind", definition: "TEXT NOT NULL DEFAULT 'normal'"},
		{name: "run_date", definition: "DATE"},
		{name: "week_year", definition: "INTEGER"},
		{name: "week_number", definition: "INTEGER"},
		{name: "week_index", definition: "INTEGER"},
		{name: "seed_text", definition: "TEXT"},
	}

	existing, err := tableColumns(db, "games")
	if err != nil {
		return err
	}
	for _, column := range columns {
		if existing[column.name] {
			continue
		}
		if _, err := db.Exec(fmt.Sprintf("ALTER TABLE games ADD COLUMN %s %s", column.name, column.definition)); err != nil {
			return fmt.Errorf("adding games.%s: %w", column.name, err)
		}
	}
	return nil
}

func ensureVariantColumns(db sqlExecer) error {
	columns := []struct {
		name       string
		definition string
	}{
		{name: "variant_id", definition: "TEXT NOT NULL DEFAULT ''"},
		{name: "variant", definition: "TEXT NOT NULL DEFAULT ''"},
	}

	existing, err := tableColumns(db, "games")
	if err != nil {
		return err
	}
	for _, column := range columns {
		if existing[column.name] {
			continue
		}
		if _, err := db.Exec(fmt.Sprintf("ALTER TABLE games ADD COLUMN %s %s", column.name, column.definition)); err != nil {
			return fmt.Errorf("adding games.%s: %w", column.name, err)
		}
	}
	return nil
}

func ensureDifficultyColumns(db sqlExecer) error {
	columns := []struct {
		name       string
		definition string
	}{
		{name: "target_difficulty_elo", definition: "INTEGER"},
		{name: "actual_difficulty_elo", definition: "INTEGER"},
		{name: "difficulty_confidence", definition: "TEXT"},
	}

	existing, err := tableColumns(db, "games")
	if err != nil {
		return err
	}
	for _, column := range columns {
		if existing[column.name] {
			continue
		}
		if _, err := db.Exec(fmt.Sprintf("ALTER TABLE games ADD COLUMN %s %s", column.name, column.definition)); err != nil {
			return fmt.Errorf("adding games.%s: %w", column.name, err)
		}
	}
	return nil
}

func ensureActivePlayColumn(db sqlExecer) error {
	existing, err := tableColumns(db, "games")
	if err != nil {
		return err
	}
	if existing["active_play_ms"] {
		return nil
	}
	if _, err := db.Exec("ALTER TABLE games ADD COLUMN active_play_ms INTEGER NOT NULL DEFAULT 0"); err != nil {
		return fmt.Errorf("adding games.active_play_ms: %w", err)
	}
	return nil
}

func backfillVariantMetadata(db sqlExecer) error {
	_, err := db.Exec(`
UPDATE games
   SET variant = CASE WHEN variant = '' THEN mode ELSE variant END,
       variant_id = CASE
           WHEN variant_id != '' THEN variant_id
           WHEN mode_id != '' THEN mode_id
           ELSE lower(trim(replace(replace(mode, '-', ' '), '_', ' ')))
       END
 WHERE variant = ''
    OR variant_id = ''`)
	if err != nil {
		return fmt.Errorf("backfilling variant metadata: %w", err)
	}
	return nil
}

func tableColumns(db sqlExecer, table string) (map[string]bool, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return nil, fmt.Errorf("querying %s columns: %w", table, err)
	}
	defer rows.Close()

	columns := map[string]bool{}
	for rows.Next() {
		var (
			cid        int
			name       string
			typ        string
			notNull    int
			defaultV   any
			primaryKey int
		)
		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultV, &primaryKey); err != nil {
			return nil, fmt.Errorf("scanning %s column: %w", table, err)
		}
		columns[name] = true
	}
	return columns, rows.Err()
}

func tableExists(db sqlExecer, table string) (bool, error) {
	var name string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("checking %s existence: %w", table, err)
	}
	return true, nil
}

func backfillGameMetadata(db sqlExecer) error {
	rows, err := db.Query(`SELECT id, name, game_type, mode, game_id, mode_id, run_kind FROM games`)
	if err != nil {
		return fmt.Errorf("querying game metadata for backfill: %w", err)
	}
	defer rows.Close()

	var metas []gameRowMeta
	for rows.Next() {
		var meta gameRowMeta
		if err := rows.Scan(&meta.ID, &meta.Name, &meta.GameType, &meta.Mode, &meta.GameID, &meta.ModeID, &meta.RunKind); err != nil {
			return fmt.Errorf("scanning game metadata for backfill: %w", err)
		}
		metas = append(metas, meta)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("reading game metadata for backfill: %w", err)
	}

	for _, meta := range metas {
		gameID := meta.GameID
		if gameID == "" {
			gameID = CanonicalGameID(meta.GameType)
		}
		modeID := meta.ModeID
		if modeID == "" {
			modeID = CanonicalModeID(meta.Mode)
		}
		runKind := RunKind(meta.RunKind)
		if runKind == "" || runKind == RunKindNormal {
			runKind = RunKindForName(meta.Name)
		}
		runDate := RunDateForName(meta.Name)
		seedText := SeedTextForName(meta.Name)
		year, week, index, ok := WeeklyIdentityForName(meta.Name)
		if _, err := db.Exec(
			`UPDATE games
			 SET game_id = ?, mode_id = ?, run_kind = ?, run_date = ?,
			     week_year = ?, week_number = ?, week_index = ?, seed_text = ?
			 WHERE id = ?`,
			gameID, modeID, string(runKind), runDate,
			nullableIntIf(ok, year), nullableIntIf(ok, week), nullableIntIf(ok, index),
			nullableString(seedText), meta.ID,
		); err != nil {
			return fmt.Errorf("backfilling game metadata for %d: %w", meta.ID, err)
		}
	}
	return nil
}

func nullableInt(value int) any {
	if value == 0 {
		return nil
	}
	return value
}

func nullableIntPtr(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableIntIf(ok bool, value int) any {
	if !ok || value == 0 {
		return nil
	}
	return value
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
