package pdfexport

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"codeberg.org/go-pdf/fpdf"
)

func TestWritePDFReturnsAdapterRenderError(t *testing.T) {
	const category = "Render Error Test"

	output := filepath.Join(t.TempDir(), "error.pdf")
	puzzles := []Puzzle{
		{
			Category:  category,
			Name:      "broken-page",
			Index:     1,
			Printable: renderErrorPrintable{},
		},
	}

	err := WritePDF(output, nil, puzzles, RenderConfig{VolumeNumber: 1})
	if err == nil {
		t.Fatal("expected adapter render error")
	}
	if !strings.Contains(err.Error(), "failed to render body") {
		t.Fatalf("error = %q, want render failure context", err.Error())
	}
	if !strings.Contains(err.Error(), "broken-page") {
		t.Fatalf("error = %q, want puzzle name context", err.Error())
	}
}

type renderErrorPrintable struct{}

func (renderErrorPrintable) RenderPDFBody(*fpdf.Fpdf) error {
	return errors.New("failed to render body")
}
