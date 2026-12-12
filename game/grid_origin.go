package game

// GridOrigin remembers the terminal size and where a game's grid starts on
// screen, so mouse handling does not re-render the view on every event.
// Games keep one in their model, call Resize on tea.WindowSizeMsg, and
// Invalidate whenever the layout around the grid may move.
type GridOrigin struct {
	width, height int
	x, y          int
	valid         bool
}

// NewGridOrigin returns an origin cache for a terminal of the given size.
func NewGridOrigin(width, height int) GridOrigin {
	return GridOrigin{width: width, height: height}
}

// Resize records a new terminal size and drops the cached origin.
func (o *GridOrigin) Resize(width, height int) {
	o.width, o.height = width, height
	o.valid = false
}

// Invalidate drops the cached origin.
func (o *GridOrigin) Invalidate() {
	o.valid = false
}

// Width is the terminal width.
func (o GridOrigin) Width() int { return o.width }

// Height is the terminal height.
func (o GridOrigin) Height() int { return o.height }

// Get returns the cached origin, computing it first when it is stale.
func (o *GridOrigin) Get(compute func() (x, y int)) (x, y int) {
	if !o.valid {
		o.x, o.y = compute()
		o.valid = true
	}
	return o.x, o.y
}

// PinnedGridOrigin returns an origin cache that already holds (x, y).
func PinnedGridOrigin(width, height, x, y int) GridOrigin {
	return GridOrigin{width: width, height: height, x: x, y: y, valid: true}
}

// Valid reports whether the cached origin is current.
func (o GridOrigin) Valid() bool { return o.valid }
