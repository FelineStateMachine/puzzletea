package app

import (
	"github.com/FelineStateMachine/puzzletea/theme"
	"github.com/FelineStateMachine/puzzletea/ui"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
)

// newThemeState builds the theme picker with the cursor on the saved theme.
func newThemeState(previous string, width, height int) themeState {
	names := theme.ThemeNames()
	items := make([]list.Item, len(names))
	for i, n := range names {
		desc := "dark theme"
		if n == theme.DefaultThemeName {
			desc = "built-in earth-tone palette"
		} else if t := theme.LookupTheme(n); t != nil && !t.Meta.IsDark {
			desc = "light theme"
		}
		items[i] = ui.MenuItem{ItemTitle: n, Desc: desc}
	}

	const maxVisibleItems = 8
	listH := min(height, maxVisibleItems*3)
	listW := min(width, theme.MaxNameLen+4)

	t := themeState{previous: previous, list: ui.InitThemeList(items, listW, listH)}
	t.list.Select(0)
	for i, n := range names {
		if n == previous {
			t.list.Select(i)
			break
		}
	}
	return t
}

type confirmThemeAction struct {
	name string
}

func (a confirmThemeAction) applyToModel(m model) (model, tea.Cmd) {
	themeName := a.name
	if themeName == theme.DefaultThemeName {
		themeName = ""
	}

	_ = theme.Apply(a.name)
	m.cfg.Theme = themeName
	if err := m.cfg.Save(m.configPath); err != nil {
		m = m.setErrorf("Theme changed, but saving config failed: %v", err)
	}

	return m.showScreen(mainMenuView), nil
}

type previewThemeAction struct {
	name string
}

func (a previewThemeAction) applyToModel(m model) (model, tea.Cmd) {
	_ = theme.Apply(a.name)
	if ts, ok := m.screens[themeSelectView].(themeSelectScreen); ok {
		ui.UpdateThemeListStyles(&ts.theme.list)
		m.screens[themeSelectView] = ts
	}
	return m, nil
}
