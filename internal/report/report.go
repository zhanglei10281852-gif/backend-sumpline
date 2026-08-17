// Package report writes the tables the tool prints.
//
// Nothing here works anything out. It is here so that the shape of a printed table
// is decided in one place and so that the packages that do the arithmetic are not
// also in the business of lining columns up.
package report

import (
	"fmt"
	"sort"
	"strings"

	"sumpline/internal/geom"
	"sumpline/internal/leg"
	"sumpline/internal/network"
)

// Legs writes a window of the legs out as they were read, with the offset each one
// comes to once the corrections are applied. The window starts at the leg given,
// counted from one.
func Legs(s *leg.Survey, from, count int) string {
	var b strings.Builder
	if from < 1 {
		from = 1
	}
	to := from + count - 1
	if to > s.Len() {
		to = s.Len()
	}
	if from > s.Len() {
		fmt.Fprintf(&b, "there are only %d leg(s) in this survey\n", s.Len())
		return b.String()
	}
	fmt.Fprintf(&b, "leg   from       to           tape  compass   clino       east      north         up\n")
	held := s.Legs()
	for at := from; at <= to; at++ {
		one := held[at-1]
		compass := fmt.Sprintf("%7.1f", one.Compass)
		if one.Plumbed {
			compass = "      -"
		}
		point, err := s.Displacement(one)
		if err != nil {
			fmt.Fprintf(&b, "%-4d  %-10s %-10s %6.2f  %s  %+6.1f   %s\n",
				at, one.From, one.To, one.Tape, compass, one.Clino, err)
			continue
		}
		fmt.Fprintf(&b, "%-4d  %-10s %-10s %6.2f  %s  %+6.1f  %9.3f  %9.3f  %9.3f\n",
			at, one.From, one.To, one.Tape, compass, one.Clino,
			point.East, point.North, point.Up)
	}
	if to < s.Len() {
		fmt.Fprintf(&b, "more  %d further leg(s) not printed\n", s.Len()-to)
	}
	return b.String()
}

// Stations writes every station out with its coordinates, in name order.
func Stations(n *network.Network, coords []geom.Point) string {
	var b strings.Builder
	names := n.Stations()
	order := make([]int, 0, names.Len())
	for at := 0; at < names.Len(); at++ {
		order = append(order, at)
	}
	sort.Slice(order, func(i, j int) bool { return names.At(order[i]) < names.At(order[j]) })
	fmt.Fprintf(&b, "station      piece  legs  depth       east      north         up  fixed\n")
	touching := make([]int, names.Len())
	for which := 0; which < n.LegCount(); which++ {
		one := n.Leg(which)
		touching[one.FromIndex]++
		touching[one.ToIndex]++
	}
	for _, at := range order {
		fixed := ""
		if held := n.Survey.Fix(names.At(at)); held != nil {
			fixed = "fix"
			if held.Entrance {
				fixed = "entrance"
			}
		}
		point := coords[at]
		fmt.Fprintf(&b, "%-12s %5d  %4d  %5d  %9.3f  %9.3f  %9.3f  %s\n",
			names.At(at), n.PieceOf(at)+1, touching[at], n.Depth(at),
			point.East, point.North, point.Up, fixed)
	}
	return b.String()
}

// Ends lists the stations only one leg touches, which are the dead ends of the
// survey: the sumps, the chokes and the places somebody stopped.
func Ends(n *network.Network) string {
	names := n.Stations()
	touching := make([]int, names.Len())
	for which := 0; which < n.LegCount(); which++ {
		one := n.Leg(which)
		touching[one.FromIndex]++
		touching[one.ToIndex]++
	}
	var out []string
	for at := range touching {
		if touching[at] == 1 {
			out = append(out, names.At(at).String())
		}
	}
	sort.Strings(out)
	if len(out) == 0 {
		return "ends      every station has passage on both sides of it\n"
	}
	return fmt.Sprintf("ends      %d dead end(s): %s\n", len(out), strings.Join(out, ", "))
}
