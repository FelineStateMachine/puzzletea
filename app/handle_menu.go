package app

import "time"

// currentWeeklyMenuIndex is the gauntlet puzzle the player is up to this week.
func (m model) currentWeeklyMenuIndex(now time.Time) int {
	if m.store == nil {
		return 1
	}

	year, week := now.ISOWeek()
	highestCompleted, err := m.store.GetCurrentWeeklyHighestCompletedIndex(year, week)
	if err != nil {
		return 1
	}
	if highestCompleted >= weeklyEntryCount {
		return weeklyEntryCount
	}
	if highestCompleted < 1 {
		return 1
	}
	return highestCompleted + 1
}
