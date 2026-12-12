package stats

const CardInnerWidth = 30

const (
	panelChrome   = 8
	bannerHeight  = 5
	CardFullWidth = CardInnerWidth + 4
)

func StaticHeight(cards []Card) int {
	if len(cards) == 0 {
		return panelChrome
	}
	return panelChrome + bannerHeight
}
