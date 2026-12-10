package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Variant is one version of the agent-facing instruction file.
type Variant struct {
	Name    string `json:"name"`
	Content string `json:"-"`
}

// instructionLines returns the indexes of lines in doc that count as one
// instruction unit: every non-blank line except Markdown headings.
func instructionLines(doc string) []int {
	var idx []int
	for i, line := range strings.Split(doc, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		idx = append(idx, i)
	}
	return idx
}

// parseGroups reads a spec such as "1;2,3;4-11" into groups of 1-based
// instruction numbers. Each group is dropped together in one variant.
func parseGroups(spec string, n int) ([][]int, error) {
	var groups [][]int
	for _, part := range strings.Split(spec, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		var g []int
		for _, item := range strings.Split(part, ",") {
			lo, hi, isRange := strings.Cut(strings.TrimSpace(item), "-")
			a, err := strconv.Atoi(lo)
			if err != nil {
				return nil, fmt.Errorf("bad group item %q", item)
			}
			b := a
			if isRange {
				if b, err = strconv.Atoi(hi); err != nil {
					return nil, fmt.Errorf("bad group item %q", item)
				}
			}
			if a < 1 || b > n || a > b {
				return nil, fmt.Errorf("group item %q out of range 1-%d", item, n)
			}
			for k := a; k <= b; k++ {
				g = append(g, k)
			}
		}
		groups = append(groups, g)
	}
	return groups, nil
}

// buildVariants returns the baseline, one drop variant per group (or per
// instruction when groups is empty), an empty variant, and one add variant per
// candidate line.
func buildVariants(doc string, groups [][]int, adds []string) []Variant {
	lines := strings.Split(doc, "\n")
	units := instructionLines(doc)
	if len(groups) == 0 {
		for i := range units {
			groups = append(groups, []int{i + 1})
		}
	}

	vs := []Variant{{Name: "baseline", Content: doc}}
	for _, g := range groups {
		drop := map[int]bool{}
		names := make([]string, 0, len(g))
		for _, k := range g {
			drop[units[k-1]] = true
			names = append(names, strconv.Itoa(k))
		}
		kept := make([]string, 0, len(lines))
		for i, l := range lines {
			if !drop[i] {
				kept = append(kept, l)
			}
		}
		vs = append(vs, Variant{Name: "drop-" + strings.Join(names, "+"), Content: strings.Join(kept, "\n")})
	}
	vs = append(vs, Variant{Name: "empty", Content: ""})
	for i, a := range adds {
		vs = append(vs, Variant{
			Name:    fmt.Sprintf("add-%d", i+1),
			Content: strings.TrimRight(doc, "\n") + "\n" + a + "\n",
		})
	}
	return vs
}
