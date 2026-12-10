// Package puzzle holds the static metadata that describes each game: its
// identity, aliases, and the variants a player can generate at any Elo.
package puzzle

import (
	"strings"

	"github.com/FelineStateMachine/puzzletea/difficulty"
)

type GameID string

// ModeID is the canonical form of the mode string stored with each saved game.
// New records store the variant title there; older records may hold the name
// of a difficulty preset that no longer exists.
type ModeID string

type VariantID string

// VariantDef describes one rule set of a game. Difficulty within a variant is
// chosen by Elo, starting from DefaultElo.
type VariantDef struct {
	ID          VariantID
	Title       string
	Description string
	DefaultElo  difficulty.Elo
}

type Definition struct {
	ID          GameID
	Name        string
	Description string
	Aliases     []string
	Variants    []VariantDef
}

type DefinitionSpec struct {
	ID          GameID
	Name        string
	Description string
	Aliases     []string
	Variants    []VariantDef
}

func NewDefinition(spec DefinitionSpec) Definition {
	id := spec.ID
	if id == "" {
		id = CanonicalGameID(spec.Name)
	}
	variants := append([]VariantDef(nil), spec.Variants...)
	for i := range variants {
		if variants[i].ID == "" {
			variants[i].ID = CanonicalVariantID(variants[i].Title)
		}
	}
	return Definition{
		ID:          id,
		Name:        spec.Name,
		Description: spec.Description,
		Aliases:     append([]string(nil), spec.Aliases...),
		Variants:    variants,
	}
}

func NormalizeName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.ReplaceAll(s, "_", " ")
	return strings.Join(strings.Fields(s), " ")
}

func CanonicalGameID(name string) GameID {
	return GameID(NormalizeName(name))
}

func CanonicalModeID(title string) ModeID {
	return ModeID(NormalizeName(title))
}

func CanonicalVariantID(title string) VariantID {
	return VariantID(NormalizeName(title))
}
