// Package theme provides color theming for PuzzleTea. It loads terminal
// color schemes from an embedded JSON file and exposes a semantic [Palette]
// derived from the active theme's 16-color ANSI palette.
package theme

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// Theme represents a terminal color scheme with the standard 16 ANSI colors
// plus background, foreground, and cursor colors.
type Theme struct {
	Name                string `json:"name"`
	Black               string `json:"black"`
	Red                 string `json:"red"`
	Green               string `json:"green"`
	Yellow              string `json:"yellow"`
	Blue                string `json:"blue"`
	Purple              string `json:"purple"`
	Cyan                string `json:"cyan"`
	White               string `json:"white"`
	BrightBlack         string `json:"brightBlack"`
	BrightRed           string `json:"brightRed"`
	BrightGreen         string `json:"brightGreen"`
	BrightYellow        string `json:"brightYellow"`
	BrightBlue          string `json:"brightBlue"`
	BrightPurple        string `json:"brightPurple"`
	BrightCyan          string `json:"brightCyan"`
	BrightWhite         string `json:"brightWhite"`
	Background          string `json:"background"`
	Foreground          string `json:"foreground"`
	CursorColor         string `json:"cursorColor,omitempty"`
	SelectionBackground string `json:"selectionBackground,omitempty"`
	Meta                struct {
		IsDark bool `json:"isDark"`
	} `json:"meta"`
}

// Palette returns the semantic color palette derived from this theme.
func (t Theme) Palette() Palette {
	return derivePalette(t)
}

// MaxNameLen is the length of the longest theme name (including the default).
// Useful for sizing UI elements like the theme picker list. It is a constant
// so callers need not parse the embedded themes; TestMaxNameLen keeps it in
// sync with themes.json.
const MaxNameLen = 30

var (
	mu      sync.RWMutex
	current = defaultPalette()
)

type themeIndex struct {
	all    []Theme
	byName map[string]int
}

// loadThemes parses the embedded themes on first use, so commands that never
// touch themes skip the work.
var loadThemes = sync.OnceValue(func() themeIndex {
	all := parseEmbeddedThemes()
	byName := make(map[string]int, len(all))
	for i, t := range all {
		byName[strings.ToLower(t.Name)] = i
	}
	return themeIndex{all: all, byName: byName}
})

// Current returns the active palette. Safe for concurrent use.
func Current() Palette {
	mu.RLock()
	defer mu.RUnlock()
	return current
}

// Apply activates the named theme. An empty name applies the built-in default.
// Returns an error if the theme name is not found.
func Apply(name string) error {
	if name == "" || strings.EqualFold(name, DefaultThemeName) {
		mu.Lock()
		current = defaultPalette()
		mu.Unlock()
		return nil
	}

	t := LookupTheme(name)
	if t == nil {
		return fmt.Errorf("unknown theme %q", name)
	}
	palette := t.Palette()
	mu.Lock()
	current = palette
	mu.Unlock()
	return nil
}

// AllThemes returns every available theme.
func AllThemes() []Theme { return loadThemes().all }

// ThemeNames returns the list of all theme names, with the default first.
func ThemeNames() []string {
	all := loadThemes().all
	names := make([]string, 0, len(all)+1)
	names = append(names, DefaultThemeName)
	for _, t := range all {
		names = append(names, t.Name)
	}
	return names
}

// LookupTheme returns the theme with the given name, or nil if not found.
func LookupTheme(name string) *Theme {
	idx := loadThemes()
	i, ok := idx.byName[strings.ToLower(name)]
	if !ok {
		return nil
	}
	t := idx.all[i]
	return &t
}

func parseEmbeddedThemes() []Theme {
	var themes []Theme
	if err := json.Unmarshal(themesJSON, &themes); err != nil {
		panic(fmt.Sprintf("theme: failed to parse embedded themes.json: %v", err))
	}
	return themes
}
