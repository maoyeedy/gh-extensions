package ui

import "time"

// doubleClick is the longest time between the two presses of a double click.
const doubleClick = 400 * time.Millisecond

// Clicks tells double clicks from single ones. Give it every press of the left
// button before acting on it.
type Clicks struct {
	zone string
	x, y int
	at   time.Time
}

// Press takes the zone and cell of a press. double is true for the second
// press on the same zone. ok is false when a second press on the same cell
// finds something else there, because the first one opened a dialog or changed
// the page: the user meant what was there before, so do nothing.
func (c *Clicks) Press(zone string, x, y int, now time.Time) (double, ok bool) {
	soon := !c.at.IsZero() && now.Sub(c.at) <= doubleClick
	switch {
	case soon && zone == c.zone && zone != "":
		*c = Clicks{}
		return true, true
	case soon && zone != c.zone && x == c.x && y == c.y:
		*c = Clicks{}
		return false, false
	}
	*c = Clicks{zone, x, y, now}
	return false, true
}

// OverDetails reports whether a cell belongs to the details, so the wheel
// scrolls what is under the pointer.
func (l Layout) OverDetails(x, y int) bool {
	return l.Side && x > l.ListW && y < l.Detail.Max.Y || l.Below && y >= l.Detail.Min.Y && y < l.Detail.Max.Y
}
