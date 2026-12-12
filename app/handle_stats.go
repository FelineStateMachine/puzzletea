package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/FelineStateMachine/puzzletea/daily"
	"github.com/FelineStateMachine/puzzletea/registry"
	"github.com/FelineStateMachine/puzzletea/stats"
	"github.com/FelineStateMachine/puzzletea/store"
	"github.com/FelineStateMachine/puzzletea/ui"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

// loadProfile reads the player's profile banner and per-game stat cards.
func (m model) loadProfile(now time.Time) (stats.ProfileBanner, []stats.Card, error) {
	catStats, err := m.store.GetCategoryStats()
	if err != nil {
		return stats.ProfileBanner{}, nil, fmt.Errorf("could not load category stats: %w", err)
	}
	modeStats, err := m.store.GetModeStats()
	if err != nil {
		return stats.ProfileBanner{}, nil, fmt.Errorf("could not load mode stats: %w", err)
	}
	streakDates, err := m.store.GetDailyStreakDates()
	if err != nil {
		return stats.ProfileBanner{}, nil, fmt.Errorf("could not load streak data: %w", err)
	}
	weekliesCompleted, err := m.store.GetCompletedWeeklyGauntlets()
	if err != nil {
		return stats.ProfileBanner{}, nil, fmt.Errorf("could not load weekly progress: %w", err)
	}
	currentYear, currentWeek := now.ISOWeek()
	thisWeekHighestIndex, err := m.store.GetCurrentWeeklyHighestCompletedIndex(currentYear, currentWeek)
	if err != nil {
		return stats.ProfileBanner{}, nil, fmt.Errorf("could not load this week’s progress: %w", err)
	}
	rec, err := m.store.GetDailyGame(daily.Name(now))
	if err != nil {
		return stats.ProfileBanner{}, nil, fmt.Errorf("could not check today’s daily puzzle: %w", err)
	}

	weights := stats.WeightsFromDefinitions(registry.Definitions())
	cards := stats.BuildCards(weights, catStats, modeStats)
	profile := stats.BuildProfileBanner(
		catStats,
		modeStats,
		weights,
		streakDates,
		rec != nil && rec.Status == store.StatusCompleted,
		weekliesCompleted,
		thisWeekHighestIndex,
	)
	return profile, cards, nil
}

func (m model) handleStatsEnter() (model, tea.Cmd) {
	m = m.clearNotice()

	profile, cards, err := m.loadProfile(time.Now())
	if err != nil {
		message := err.Error()
		return m.setErrorf("%s", strings.ToUpper(message[:1])+message[1:]), nil
	}
	m.stats.cards = cards
	m.stats.profile = profile

	statsWidth, statsHeight := statsViewportSize(m.width, m.height, m.stats.cards)
	m.stats.viewport = viewport.New(
		viewport.WithWidth(statsWidth),
		viewport.WithHeight(statsHeight),
	)
	m.stats.viewport.SetContent(ui.RenderStatsCardGrid(m.stats.cards, statsWidth))
	m.state = statsView
	m = m.initScreen(statsView)
	return m, nil
}
