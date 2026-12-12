package app

import "charm.land/bubbles/v2/key"

type rootKeyMap struct {
	Quit      key.Binding
	Enter     key.Binding
	Escape    key.Binding
	Debug     key.Binding
	FullHelp  key.Binding
	ResetGame key.Binding
}

var rootKeys = rootKeyMap{
	Quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
	),
	Escape: key.NewBinding(
		key.WithKeys("esc"),
	),
	Debug: key.NewBinding(
		key.WithKeys("ctrl+e"),
	),
	FullHelp: key.NewBinding(
		key.WithKeys("ctrl+h"),
	),
	ResetGame: key.NewBinding(
		key.WithKeys("ctrl+r"),
	),
}

// homeKeyMap drives the home screen. Item shortcuts are not listed here:
// each item underlines its own letter.
type homeKeyMap struct {
	Up       key.Binding
	Down     key.Binding
	Open     key.Binding
	Shortcut key.Binding
}

var homeKeys = homeKeyMap{
	Up:   key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/↓", "move")),
	Down: key.NewBinding(key.WithKeys("down", "j")),
	Open: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open")),
	// Shortcut only documents the per-item letters; its key never matches.
	Shortcut: key.NewBinding(key.WithKeys("underlined letter"), key.WithHelp("letter", "jump")),
}

func (k homeKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Open, k.Shortcut}
}

// savedKeyMap drives the saved-games browser.
type savedKeyMap struct {
	Move     key.Binding
	Page     key.Binding
	Ends     key.Binding
	NextTab  key.Binding
	PrevTab  key.Binding
	Filter   key.Binding
	Open     key.Binding
	Abandon  key.Binding
	Help     key.Binding
	Back     key.Binding
	Apply    key.Binding
	Clear    key.Binding
	TabsHelp key.Binding
}

var savedKeys = savedKeyMap{
	Move:     key.NewBinding(key.WithKeys("up", "down", "k", "j"), key.WithHelp("↑/↓", "move")),
	Page:     key.NewBinding(key.WithKeys("pgup", "pgdown"), key.WithHelp("pgup/pgdn", "page")),
	Ends:     key.NewBinding(key.WithKeys("home", "end", "g", "G"), key.WithHelp("g/G", "first/last")),
	NextTab:  key.NewBinding(key.WithKeys("tab", "right", "l")),
	PrevTab:  key.NewBinding(key.WithKeys("shift+tab", "left", "h")),
	TabsHelp: key.NewBinding(key.WithKeys("tab", "shift+tab"), key.WithHelp("←/→", "tab")),
	Filter:   key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
	Open:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open")),
	Abandon:  key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "abandon")),
	Help:     key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "more")),
	Back:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
	Apply:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "keep filter")),
	Clear:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "clear filter")),
}

func (k savedKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Move, k.TabsHelp, k.Filter, k.Open, k.Help, k.Back}
}

func (k savedKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Move, k.Page, k.Ends},
		{k.TabsHelp, k.Filter, k.Open},
		{k.Abandon, k.Help, k.Back},
	}
}

func (k savedKeyMap) FilterHelp() []key.Binding {
	return []key.Binding{k.Move, k.Apply, k.Clear}
}
