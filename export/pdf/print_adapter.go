// Package pdfexport owns the printable export pipeline: print builder
// registration, JSONL ingestion, ordering, and PDF rendering.
package pdfexport

import (
	"strings"

	"codeberg.org/go-pdf/fpdf"
	"github.com/FelineStateMachine/puzzletea/puzzle"
)

// Printable is one puzzle decoded from a save and ready to draw on a page.
type Printable interface {
	RenderPDFBody(pdf *fpdf.Fpdf) error
}

// PrintBuilder decodes a game's save into a Printable. It returns nil, nil
// when the save holds nothing to print.
type PrintBuilder func(save []byte) (Printable, error)

var printBuilders = map[string]PrintBuilder{}

// RegisterPrintBuilder makes build the builder for gameType, for the game type
// written without spaces, and for each alias.
func RegisterPrintBuilder(gameType string, aliases []string, build PrintBuilder) {
	if build == nil {
		return
	}
	names := append([]string{gameType, strings.ReplaceAll(gameType, " ", "")}, aliases...)
	for _, name := range names {
		if normalized := puzzle.NormalizeName(name); normalized != "" {
			printBuilders[normalized] = build
		}
	}
}

func LookupPrintBuilder(gameType string) (PrintBuilder, bool) {
	build, ok := printBuilders[puzzle.NormalizeName(gameType)]
	return build, ok
}

func CanPrint(gameType string) bool {
	_, ok := LookupPrintBuilder(gameType)
	return ok
}
