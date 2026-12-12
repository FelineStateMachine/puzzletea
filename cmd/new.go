package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/FelineStateMachine/puzzletea/config"
	"github.com/FelineStateMachine/puzzletea/difficulty"
	"github.com/FelineStateMachine/puzzletea/game"
	"github.com/FelineStateMachine/puzzletea/internal/seedhash"
	"github.com/FelineStateMachine/puzzletea/registry"
	"github.com/FelineStateMachine/puzzletea/resolve"
	sessionflow "github.com/FelineStateMachine/puzzletea/session"
	"github.com/FelineStateMachine/puzzletea/store"

	"github.com/spf13/cobra"
)

var (
	flagSetSeed       string
	flagWithSeed      string
	flagDifficulty    int
	flagDifficultySet bool
	flagExport        int
	flagOutput        string
)

var newCmd = &cobra.Command{
	Use:   "new <game> [variant]",
	Short: "Start a new puzzle game",
	Long: fmt.Sprintf("Start a new puzzle game. Set difficulty with --difficulty (Elo 0..3000).\n"+
		"Use --set-seed to generate a deterministic puzzle from a seed string.\n\nAvailable games:\n  %s",
		strings.Join(registry.Names(), "\n  ")),
	Args: cobra.RangeArgs(0, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		flagDifficultySet = cmd.Flags().Changed("difficulty")
		if flagOutput != "" || cmd.Flags().Changed("export") {
			return runNewExport(cmd, args)
		}

		cfg := loadActiveConfig()

		if flagSetSeed != "" {
			if len(args) > 0 {
				return fmt.Errorf("cannot specify game/variant arguments with --set-seed; the seed determines the puzzle type")
			}
			return launchSeededGameFn(flagSetSeed, cfg)
		}
		if len(args) == 0 {
			return fmt.Errorf("requires at least 1 arg(s), only received 0")
		}
		gameArg := args[0]
		var variantArg string
		if len(args) > 1 {
			variantArg = args[1]
		}
		return launchNewGameFn(gameArg, variantArg, flagWithSeed, cfg)
	},
}

func init() {
	newCmd.Flags().StringVar(&flagSetSeed, "set-seed", "", "seed string for deterministic puzzle selection and generation")
	newCmd.Flags().StringVar(&flagWithSeed, "with-seed", "", "seed string for deterministic puzzle generation within the selected game/variant")
	newCmd.Flags().IntVar(&flagDifficulty, "difficulty", -1, "target Elo difficulty for Elo-capable generation (0..3000)")
	newCmd.Flags().IntVarP(&flagExport, "export", "e", 1, "number of puzzles to export")
	newCmd.Flags().StringVarP(&flagOutput, "output", "o", "", "write puzzles to a jsonl file (defaults to stdout)")
}

func launchNewGame(gameArg, variantArg, seed string, cfg *config.Config) error {
	entry, ok := registry.Resolve(gameArg)
	if !ok {
		err := fmt.Errorf("unknown game %q", gameArg)
		return err
	}

	variant, err := resolve.VariantEntry(entry, variantArg)
	if err != nil {
		return err
	}

	targetElo, err := difficultyFlag()
	if err != nil {
		return err
	}

	s, err := openStoreFn(cfg.DBPath)
	if err != nil {
		return err
	}
	defer s.Close()

	name := sessionflow.GenerateUniqueName(s)

	g, report, err := spawnFromVariant(variant, seed, targetElo, name)
	if err != nil {
		return fmt.Errorf("failed to spawn game: %w", err)
	}
	g = g.SetTitle(name)

	meta := difficultyMetadataFromReport(report)
	rec, err := sessionflow.CreateRecordWithDifficulty(s, g, name, entry.Definition.Name, variant.Definition.Title, store.NormalRunMetadata(), meta)
	if err != nil {
		return err
	}

	return runGameProgramFn(s, cfg, activeConfigPath(), g, rec.ID, false)
}

func spawnFromVariant(variant registry.VariantEntry, seed string, targetElo *difficulty.Elo, fallbackEloSeed string) (game.Gamer, difficulty.Report, error) {
	effectiveElo := targetElo
	if effectiveElo == nil {
		elo := variant.Definition.DefaultElo
		effectiveElo = &elo
	}
	if variant.Elo == nil {
		return nil, difficulty.Report{}, fmt.Errorf("variant does not support Elo difficulty")
	}
	eloSeed := seed
	if eloSeed == "" {
		eloSeed = fallbackEloSeed
	}
	g, report, err := variant.Elo.SpawnElo(eloSeed, *effectiveElo)
	if err != nil {
		return nil, difficulty.Report{}, err
	}
	return g, report, nil
}

func difficultyFlag() (*difficulty.Elo, error) {
	if !flagDifficultySet {
		return nil, nil
	}
	elo := difficulty.Elo(flagDifficulty)
	if err := difficulty.ValidateElo(elo); err != nil {
		return nil, err
	}
	return &elo, nil
}

func difficultyMetadataFromReport(report difficulty.Report) sessionflow.DifficultyMetadata {
	if report.Confidence == "" {
		return sessionflow.DifficultyMetadata{}
	}
	target := report.TargetElo
	actual := report.ActualElo
	return sessionflow.DifficultyMetadata{
		TargetElo:  &target,
		ActualElo:  &actual,
		Confidence: report.Confidence,
	}
}

func launchSeededGame(seed string, cfg *config.Config) error {
	seed = sessionflow.NormalizeSeed(seed)
	name := sessionflow.SeededName(seed)

	s, err := openStoreFn(cfg.DBPath)
	if err != nil {
		return err
	}
	defer s.Close()

	rec, err := s.GetDailyGame(name)
	if err != nil {
		return err
	}
	if rec != nil {
		g, err := sessionflow.ImportRecord(rec)
		if err != nil {
			return err
		}
		completed := rec.Status == store.StatusCompleted

		if err := sessionflow.ResumeAbandonedDeterministicRecord(s, rec); err != nil {
			return err
		}

		return runGameProgramFn(s, cfg, activeConfigPath(), g, rec.ID, completed)
	}

	spawner, gameType, modeTitle, err := resolve.SeededMode(seed, registry.Entries())
	if err != nil {
		return err
	}

	rng := seedhash.Rand(seed)
	g, report, err := game.SpawnSeededWithReport(context.Background(), spawner, rng)
	if err != nil {
		return fmt.Errorf("failed to spawn game: %w", err)
	}
	g = g.SetTitle(name)

	rec, err = sessionflow.CreateRecordWithDifficulty(s, g, name, gameType, modeTitle, store.SeededRunMetadata(seed), difficultyMetadataFromReport(report))
	if err != nil {
		return err
	}

	return runGameProgramFn(s, cfg, activeConfigPath(), g, rec.ID, false)
}
