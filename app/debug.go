package app

import (
	"github.com/FelineStateMachine/puzzletea/internal/markdown"
	"github.com/FelineStateMachine/puzzletea/theme"
)

// debugWrapWidth caps the debug overlay at a comfortable reading width.
const debugWrapWidth = 80

func (m model) renderDebugInfo() string {
	width := debugWrapWidth
	if m.width > 0 {
		width = min(width, m.width-4)
	}
	return markdown.Render(m.session.game.GetDebugInfo(), width, theme.Current())
}
