// Package adjust settles a survey's loops so that the coordinates it hands out are
// the same whichever way round the cave you reach a station.
//
// The provisional coordinates come from one route to each station, so a loop ends
// up with a misclosure hanging off its last leg and every station is a little
// wrong. The usual remedy is the compass rule: share the misclosure of a loop out
// over its legs in proportion to their length, on the argument that a long leg has
// had more chance to go wrong than a short one. Applied to one loop that closes it
// exactly.
//
// It does not close a network of loops exactly, because loops share legs. Putting
// one loop right moves a leg that another loop walks, which knocks that one out
// again by some smaller amount. So the sharing out is repeated until nothing moves:
// each sweep leaves a residue smaller than the one before, and a few sweeps take a
// network of the size a cave survey ever reaches down to nothing measurable. A
// single sweep is enough only where no two loops have a leg in common, and that is
// not something a survey can be relied on to arrange.
package adjust

import (
	"fmt"
	"sort"
	"strings"

	"sumpline/internal/geom"
	"sumpline/internal/loop"
	"sumpline/internal/network"
)

// Tolerance is how small the worst remaining misclosure has to get before the
// sharing out is done, in metres. It is far below anything a tape can read and is
// there only to stop the sweeps running for ever.
const Tolerance = 1e-9

// MaxSweeps is the most times the misclosures will be shared out.
const MaxSweeps = 200

// Adjustment is a settled survey.
type Adjustment struct {
	net *network.Network
	set *loop.Set

	correction []geom.Point
	before     []geom.Point
	after      []geom.Point

	// Sweeps is how many times the misclosures were shared out.
	Sweeps int
	// Worst is the largest misclosure left on any loop when the sharing out stopped.
	Worst float64
	// Settled says the sharing out got everything inside the tolerance.
	Settled bool
	// Moved is how far the station that moved most moved.
	Moved float64
	// MovedName is that station.
	MovedName string
}

// Distribute shares every loop's misclosure out over its legs, and repeats until
// the loops all close.
func Distribute(s *loop.Set) (*Adjustment, error) {
	if s == nil {
		return nil, fmt.Errorf("there are no loops to settle")
	}
	a := &Adjustment{
		net:        s.Network(),
		set:        s,
		correction: make([]geom.Point, s.Network().LegCount()),
		before:     s.Network().Coords(),
	}
	for sweep := 1; sweep <= MaxSweeps; sweep++ {
		a.sweep()
		a.Sweeps = sweep
		if a.worstMisclosure() <= Tolerance {
			break
		}
	}
	a.Worst = a.worstMisclosure()
	a.Settled = a.Worst <= Tolerance
	a.rebuild()
	return a, nil
}

// sweep shares out every loop's misclosure once.
func (a *Adjustment) sweep() {
	for _, held := range a.set.All() {
		legs := held.Legs()
		total := 0.0
		for _, ref := range legs {
			total += a.net.Displacement(ref.Which).Length()
		}
		if total <= 0 {
			continue
		}
		out := a.misclosure(held)
		if out.IsZero() {
			continue
		}
		// The legs are put in order longest first so that the whole of the
		// misclosure is accounted for: every leg but the last takes its share, and
		// the last takes whatever is left over rather than its own share, which
		// keeps the shares adding up to the misclosure exactly however they round.
		sort.SliceStable(legs, func(i, j int) bool {
			return a.net.Displacement(legs[i].Which).Length() >
				a.net.Displacement(legs[j].Which).Length()
		})
		given := geom.Point{}
		for at, ref := range legs {
			var delta geom.Point
			if at == len(legs)-1 {
				delta = out.Negate().Sub(given)
			} else {
				delta = out.Scale(-a.net.Displacement(ref.Which).Length() / total)
				given = given.Add(delta)
			}
			if !ref.Forward {
				delta = delta.Negate()
			}
			a.correction[ref.Which] = a.correction[ref.Which].Add(delta)
		}
	}
}

// misclosure is what a loop has left over with the corrections so far applied.
func (a *Adjustment) misclosure(held *loop.Loop) geom.Point {
	total := geom.Point{}
	for _, ref := range held.Legs() {
		along := a.Adjusted(ref.Which)
		if !ref.Forward {
			along = along.Negate()
		}
		total = total.Add(along)
	}
	return total
}

func (a *Adjustment) worstMisclosure() float64 {
	worst := 0.0
	for _, held := range a.set.All() {
		if got := a.misclosure(held).Length(); got > worst {
			worst = got
		}
	}
	return worst
}

// rebuild works the coordinates out again along the tree with the corrected legs.
func (a *Adjustment) rebuild() {
	a.after = make([]geom.Point, a.net.Count())
	for _, at := range a.net.Order() {
		which, from, ok := a.net.Parent(at)
		if !ok {
			a.after[at] = a.net.Coord(at)
			continue
		}
		along := a.Adjusted(which)
		if a.net.Leg(which).FromIndex != from {
			along = along.Negate()
		}
		a.after[at] = a.after[from].Add(along)
	}
	a.Moved = 0
	for at := range a.after {
		if moved := a.after[at].Sub(a.before[at]).Length(); moved > a.Moved {
			a.Moved = moved
			a.MovedName = a.net.Stations().At(at).String()
		}
	}
}

// Adjusted is the offset of a leg with its correction applied.
func (a *Adjustment) Adjusted(which int) geom.Point {
	return a.net.Displacement(which).Add(a.correction[which])
}

// Correction is what was added to one leg.
func (a *Adjustment) Correction(which int) geom.Point { return a.correction[which] }

// Coords lists the settled positions in station order, in the caller's own copy.
func (a *Adjustment) Coords() []geom.Point {
	out := make([]geom.Point, len(a.after))
	copy(out, a.after)
	return out
}

// Coord is the settled position of one station.
func (a *Adjustment) Coord(at int) geom.Point { return a.after[at] }

// Closes reports whether every loop closes now, and says which one does not.
func (a *Adjustment) Closes(tolerance float64) (bool, string) {
	for _, held := range a.set.All() {
		if out := a.misclosure(held).Length(); out > tolerance {
			return false, fmt.Sprintf("loop %d is still %.6f m out", held.Number, out)
		}
	}
	return true, ""
}

// Stretched is the largest fraction by which any leg's length was changed, which
// says whether the sharing out has done violence to the measurements.
func (a *Adjustment) Stretched() (float64, string) {
	worst, name := 0.0, ""
	for which := 0; which < a.net.LegCount(); which++ {
		was := a.net.Displacement(which).Length()
		if was <= 0 {
			continue
		}
		now := a.Adjusted(which).Length()
		got := (now - was) / was
		if got < 0 {
			got = -got
		}
		if got > worst {
			worst = got
			held := a.net.Leg(which)
			name = fmt.Sprintf("%s-%s", held.From, held.To)
		}
	}
	return worst, name
}

// Render prints the adjustment.
func (a *Adjustment) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "adjust    %s\n", a.net.Survey.Name)
	fmt.Fprintf(&b, "loops     %d shared out over %d sweep(s)\n", a.set.Len(), a.Sweeps)
	fmt.Fprintf(&b, "shared    %d leg(s) walked by more than one loop\n", a.set.SharedLegs())
	fmt.Fprintf(&b, "residue   %.9f m left on the worst loop\n", a.Worst)
	if a.Settled {
		fmt.Fprintf(&b, "settled   every loop closes to within %g m\n", Tolerance)
	} else {
		fmt.Fprintf(&b, "settled   no; the loops still do not close after %d sweep(s)\n", a.Sweeps)
	}
	fmt.Fprintf(&b, "moved     %s moved furthest, by %.3f m\n", a.MovedName, a.Moved)
	if worst, name := a.Stretched(); name != "" {
		fmt.Fprintf(&b, "stretched %s changed length most, by %.4f%%\n", name, 100*worst)
	}
	return b.String()
}
