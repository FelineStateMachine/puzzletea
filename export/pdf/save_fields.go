package pdfexport

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// DecodeSave unmarshals a game's save into v. It reports false, with no
// error, for a blank save, which has nothing to print.
func DecodeSave(save []byte, v any, game string) (bool, error) {
	if len(bytes.TrimSpace(save)) == 0 {
		return false, nil
	}
	if err := json.Unmarshal(save, v); err != nil {
		return false, fmt.Errorf("decode %s save: %w", game, err)
	}
	return true, nil
}

// SplitLines splits a save's multi-line field on any newline style. A blank
// field has no lines.
func SplitLines(raw string) []string {
	normalized := strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\r", "\n")
	if strings.TrimSpace(normalized) == "" {
		return nil
	}
	return strings.Split(normalized, "\n")
}
