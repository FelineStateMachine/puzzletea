package store

import "time"

type (
	GameStatus string
	RunKind    string
)

type RunMetadata struct {
	Kind       RunKind
	Date       *time.Time
	WeekYear   int
	WeekNumber int
	WeekIndex  int
	SeedText   string
}

const (
	StatusNew        GameStatus = "new"
	StatusInProgress GameStatus = "in_progress"
	StatusCompleted  GameStatus = "completed"
	StatusAbandoned  GameStatus = "abandoned"

	RunKindNormal RunKind = "normal"
	RunKindDaily  RunKind = "daily"
	RunKindWeekly RunKind = "weekly"
	RunKindSeeded RunKind = "seeded"
)

type GameRecord struct {
	ID                   int64
	Name                 string
	GameID               string
	GameType             string
	VariantID            string
	Variant              string
	ModeID               string
	Mode                 string
	InitialState         string
	SaveState            string
	Status               GameStatus
	RunKind              RunKind
	RunDate              *time.Time
	WeekYear             int
	WeekNumber           int
	WeekIndex            int
	SeedText             string
	TargetDifficultyElo  *int
	ActualDifficultyElo  *int
	DifficultyConfidence string
	ActivePlay           time.Duration
	CreatedAt            time.Time
	UpdatedAt            time.Time
	CompletedAt          *time.Time
}
