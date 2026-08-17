// Package extent works out the figures a cave is described by.
//
// Length, depth and vertical range are what get quoted, and they are three
// different measurements. Length is the passage the tape was run along, added up.
// Vertical range is the top of the survey to the bottom of it, whichever stations
// those turn out to be. Depth is the entrance down to the lowest point, and it is
// the one figure here that needs something the survey may not have: a station named
// as the way in.
//
// A cave need not have one. A system surveyed upstream from a resurgence is fixed
// at the rising, which is a way out for the water and no way in for anybody. A dig
// is fixed at the dig. A shaft found on the surface and bottomed on a rope is fixed
// at the shaft head, which is an entrance, and the same cave surveyed from the far
// end of a connection is not. So the depth is quoted only where there is an entrance
// to quote it from, and the other figures stand on their own without one.
package extent

import (
	"fmt"
	"strings"

	"sumpline/internal/geom"
	"sumpline/internal/network"
	"sumpline/internal/station"
)

// Extent is what a survey came to.
type Extent struct {
	Name     string
	Stations int
	Legs     int

	// Tape is the corrected tape length of every leg added up, which is what a cave
	// is said to be long. Plan is the same laid flat.
	Tape float64
	Plan float64

	// The corners of the box the survey sits in.
	MinEast, MaxEast   float64
	MinNorth, MaxNorth float64
	MinUp, MaxUp       float64

	// Highest and Lowest are the stations at the top and the bottom of the survey.
	Highest station.Name
	Lowest  station.Name
	// Range is the top of the survey to the bottom of it.
	Range float64

	// HasEntrance says the survey named a way in. Entrance, Depth and Rise mean
	// nothing without it.
	HasEntrance bool
	Entrance    station.Name
	// Depth is the entrance down to the lowest station, and Rise the entrance up to
	// the highest.
	Depth float64
	Rise  float64
}

// Of works the figures out from a network and a set of coordinates, which may be
// the provisional ones or the settled ones.
func Of(n *network.Network, coords []geom.Point) (*Extent, error) {
	if n == nil {
		return nil, fmt.Errorf("there is no network to measure")
	}
	if len(coords) != n.Count() {
		return nil, fmt.Errorf("%s has %d station(s) and %d set(s) of coordinates",
			n.Survey.Name, n.Count(), len(coords))
	}
	out := &Extent{
		Name:     n.Survey.Name,
		Stations: n.Count(),
		Legs:     n.LegCount(),
		Tape:     n.Survey.TotalTape(),
	}
	for which := 0; which < n.LegCount(); which++ {
		out.Plan += n.Displacement(which).Plan()
	}
	highest, lowest := 0, 0
	for at, held := range coords {
		if at == 0 {
			out.MinEast, out.MaxEast = held.East, held.East
			out.MinNorth, out.MaxNorth = held.North, held.North
			out.MinUp, out.MaxUp = held.Up, held.Up
		}
		out.MinEast = min(out.MinEast, held.East)
		out.MaxEast = max(out.MaxEast, held.East)
		out.MinNorth = min(out.MinNorth, held.North)
		out.MaxNorth = max(out.MaxNorth, held.North)
		out.MinUp = min(out.MinUp, held.Up)
		out.MaxUp = max(out.MaxUp, held.Up)
		if held.Up > coords[highest].Up {
			highest = at
		}
		if held.Up < coords[lowest].Up {
			lowest = at
		}
	}
	out.Highest = n.Stations().At(highest)
	out.Lowest = n.Stations().At(lowest)
	out.Range = out.MaxUp - out.MinUp

	if entrance := n.Survey.Entrance(); entrance != nil {
		out.HasEntrance = true
		out.Entrance = entrance.Name
		out.Depth = entrance.At.Up - out.MinUp
		out.Rise = out.MaxUp - entrance.At.Up
	}
	return out, nil
}

// Width is how far the survey reaches east to west.
func (e *Extent) Width() float64 { return e.MaxEast - e.MinEast }

// Breadth is how far the survey reaches north to south.
func (e *Extent) Breadth() float64 { return e.MaxNorth - e.MinNorth }

// Sound reports whether the figures hang together: the plan length cannot be more
// than the tape length, the vertical range cannot be more than the tape length, and
// where there is an entrance the depth and the rise have to add up to the range.
func (e *Extent) Sound() (bool, string) {
	switch {
	case e.Plan > e.Tape+1e-6:
		return false, fmt.Sprintf("the plan length is %.3f m and the tape length is %.3f m, and passage laid flat cannot be longer than the passage",
			e.Plan, e.Tape)
	case e.Range > e.Tape+1e-6:
		return false, fmt.Sprintf("the vertical range is %.3f m over %.3f m of passage",
			e.Range, e.Tape)
	case e.HasEntrance && absDiff(e.Depth+e.Rise, e.Range) > 1e-6:
		return false, fmt.Sprintf("the depth is %.3f m and the rise is %.3f m, which do not add up to a range of %.3f m",
			e.Depth, e.Rise, e.Range)
	}
	return true, ""
}

func absDiff(a, b float64) float64 {
	if a > b {
		return a - b
	}
	return b - a
}

// Render prints the figures.
func (e *Extent) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "extent    %s\n", e.Name)
	fmt.Fprintf(&b, "size      %d leg(s) over %d station(s)\n", e.Legs, e.Stations)
	fmt.Fprintf(&b, "length    %.2f m of passage, %.2f m of it on the plan\n", e.Tape, e.Plan)
	fmt.Fprintf(&b, "box       %.2f m east to west by %.2f m north to south\n", e.Width(), e.Breadth())
	fmt.Fprintf(&b, "east      %.2f to %.2f\n", e.MinEast, e.MaxEast)
	fmt.Fprintf(&b, "north     %.2f to %.2f\n", e.MinNorth, e.MaxNorth)
	fmt.Fprintf(&b, "height    %.2f to %.2f\n", e.MinUp, e.MaxUp)
	fmt.Fprintf(&b, "range     %.2f m from %s at the top to %s at the bottom\n",
		e.Range, e.Highest, e.Lowest)
	if e.HasEntrance {
		fmt.Fprintf(&b, "entrance  %s\n", e.Entrance)
		fmt.Fprintf(&b, "depth     %.2f m below the entrance\n", e.Depth)
		if e.Rise > 0 {
			fmt.Fprintf(&b, "rise      %.2f m above the entrance\n", e.Rise)
		} else {
			fmt.Fprintf(&b, "rise      nothing lies above the entrance\n")
		}
	} else {
		fmt.Fprintf(&b, "entrance  none named\n")
		fmt.Fprintf(&b, "depth     not quoted; there is no entrance to measure down from\n")
	}
	if ok, why := e.Sound(); !ok {
		fmt.Fprintf(&b, "check     these figures do not hang together: %s\n", why)
	} else {
		fmt.Fprintf(&b, "check     the figures hang together\n")
	}
	return b.String()
}
