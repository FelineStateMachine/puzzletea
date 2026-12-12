package game

import "strings"

// EncodeMask writes a boolean grid as rows of '#' (true) and '.' (false)
// joined by newlines. Saves use it to record which cells were given.
func EncodeMask(mask [][]bool) string {
	var b strings.Builder
	for y, row := range mask {
		if y > 0 {
			b.WriteByte('\n')
		}
		for _, v := range row {
			if v {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
	}
	return b.String()
}

// DecodeMask reads a grid written by EncodeMask into a width×height mask.
// Missing rows or columns read as false.
func DecodeMask(encoded string, width, height int) [][]bool {
	rows := strings.Split(encoded, "\n")
	mask := make([][]bool, height)
	for y := range height {
		mask[y] = make([]bool, width)
		if y >= len(rows) {
			continue
		}
		for x := range width {
			if x < len(rows[y]) && rows[y][x] == '#' {
				mask[y][x] = true
			}
		}
	}
	return mask
}
