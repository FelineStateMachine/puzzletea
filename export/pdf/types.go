package pdfexport

import "time"

type SheetLayout int

const (
	SheetLayoutHalfLetter SheetLayout = iota
	SheetLayoutDuplexBooklet
)

type PackMetadata struct {
	GeneratedRaw   string
	GeneratedAt    time.Time
	Version        string
	Category       string
	ModeSelection  string
	Count          int
	Seed           string
	Format         string
	SourceFileName string
}

type PackDocument struct {
	SourcePath string
	Metadata   PackMetadata
	Puzzles    []Puzzle
}

type DifficultyConfidence string

const (
	DifficultyConfidenceHigh   DifficultyConfidence = "high"
	DifficultyConfidenceMedium DifficultyConfidence = "medium"
	DifficultyConfidenceLow    DifficultyConfidence = "low"
)

type Puzzle struct {
	SourcePath           string
	SourceFileName       string
	Category             string
	ModeSelection        string
	Name                 string
	Index                int
	Body                 string
	SaveData             []byte
	Printable            Printable
	DifficultyScore      float64
	DifficultyConfidence DifficultyConfidence
	DifficultySource     string
	TargetDifficultyElo  *int
	ActualDifficultyElo  *int
}

type RenderConfig struct {
	Title         string
	CoverSubtitle string
	HeaderText    string
	VolumeNumber  int
	AdvertText    string
	GeneratedAt   time.Time
	ShuffleSeed   string
	SheetLayout   SheetLayout
}
