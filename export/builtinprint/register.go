// Package builtinprint registers the print builders of the games in the
// registry with the export pipeline, under each game's name and aliases.
package builtinprint

import (
	"sync"

	"github.com/FelineStateMachine/puzzletea/export/pdf"
	"github.com/FelineStateMachine/puzzletea/registry"
)

var registerOnce sync.Once

func Register() {
	registerOnce.Do(func() {
		for _, entry := range registry.Entries() {
			if entry.Print == nil {
				continue
			}
			pdfexport.RegisterPrintBuilder(entry.Definition.Name, entry.Definition.Aliases, entry.Print)
		}
	})
}
