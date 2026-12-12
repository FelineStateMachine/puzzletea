package difficulty

// AddLogicMetrics records a logic solver's grade: whether it finished, the
// hardest technique it needed, how often it used each technique, and the
// effort those uses add up to under the game's per-technique weights.
func AddLogicMetrics(metrics Metrics, solved bool, hardest int, names []string, uses []int, effort []float64) {
	total := 0.0
	for t, name := range names {
		total += effort[t] * float64(uses[t])
		metrics["uses_"+name] = float64(uses[t])
	}
	metrics["logic_solved"] = 0
	if solved {
		metrics["logic_solved"] = 1
	}
	metrics["hardest_technique"] = float64(hardest)
	metrics["logic_effort"] = total
}
