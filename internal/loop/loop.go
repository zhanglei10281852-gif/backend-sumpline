// Package loop finds the loops in a survey and works out how far each one fails to
// close.
//
// A loop is a route through the cave that comes back to where it started. Walking
// it and adding up the offsets of the legs ought to bring the total back to
// nothing, because the walk ended where it began. Whatever is left over is the
// misclosure, and it is the only check a cave survey has on itself: there is
// nothing else underground to compare a tape and a compass against.
//
// There are exactly as many independent loops as there are legs that the spanning
// tree did not need. Each of those spare legs closes one loop, made of the spare leg
// itself and the route through the tree between its two ends. Those loops are
// independent in the sense that no one of them is the sum of the others, which is
// what makes their misclosures worth quoting separately.
//
// A loop is held as an ordered ring of legs, each marked with the way round it is
// walked, because a leg is recorded in whichever direction the surveyor shot it and
// that is not always the way round the loop goes. The order is what makes the ring a
// ring: the legs of a loop taken in some other order are the same set of legs and no
// longer a route anybody could walk.
package loop

import (
	"fmt"
	"math"
	"strings"

	"sumpline/internal/geom"
	"sumpline/internal/network"
	"sumpline/internal/station"
)

// Ref is one leg walked one way round.
type Ref struct {
	// Which is the number of the leg in the survey.
	Which int
	// Forward says the leg is walked from the station it was recorded from towards
	// the station it was recorded to.
	Forward bool
}

// Loop is a ring of legs that comes back to where it started.
type Loop struct {
	// Number counts the loops from one, in the order they were found.
	Number int
	// Start is the station the ring is written from.
	Start int
	// Closing is the leg the spanning tree did not need, which is the leg that made
	// this a loop.
	Closing int

	net  *network.Network
	legs []Ref
}

// Legs lists the legs of the ring in the order they are walked, in the caller's
// own copy. It is a copy because whoever works on a loop sorts it, filters it or
// extends it, and the ring would not survive any of that.
func (l *Loop) Legs() []Ref {
	out := make([]Ref, len(l.legs))
	copy(out, l.legs)
	return out
}

// Size is how many legs the ring holds.
func (l *Loop) Size() int { return len(l.legs) }

// Length is the sum of the slope lengths of the legs, which is how much passage
// the loop runs through.
func (l *Loop) Length() float64 {
	total := 0.0
	for _, ref := range l.legs {
		total += l.net.Displacement(ref.Which).Length()
	}
	return total
}

// PlanLength is the sum of the plan lengths of the legs, which is how far the loop
// runs across the map and is less than its length wherever the passage is steep.
func (l *Loop) PlanLength() float64 {
	total := 0.0
	for _, ref := range l.legs {
		total += l.net.Displacement(ref.Which).Plan()
	}
	return total
}

// Misclosure is what is left over after walking the ring and adding up the offsets
// of the legs the way round they are walked. It would be nothing if the tapes and
// the compasses all agreed.
func (l *Loop) Misclosure() geom.Point {
	total := geom.Point{}
	for _, ref := range l.legs {
		total = total.Add(l.Along(ref))
	}
	return total
}

// Along is the offset of one leg the way round the ring walks it.
func (l *Loop) Along(ref Ref) geom.Point {
	held := l.net.Displacement(ref.Which)
	if ref.Forward {
		return held
	}
	return held.Negate()
}

// Trace walks the ring and answers with the stations it goes through, starting and
// ending at the same one. It reports whether the ring really is a route: each leg
// has to start where the one before it finished, and the last has to finish where
// the first began.
func (l *Loop) Trace() ([]station.Name, bool, string) {
	names := l.net.Stations()
	out := []station.Name{names.At(l.Start)}
	here := l.Start
	for at, ref := range l.legs {
		held := l.net.Leg(ref.Which)
		var from, to int
		if ref.Forward {
			from, to = held.FromIndex, held.ToIndex
		} else {
			from, to = held.ToIndex, held.FromIndex
		}
		if from != here {
			return out, false, fmt.Sprintf("leg %d of the ring runs from %s and the ring had reached %s",
				at+1, names.At(from), names.At(here))
		}
		here = to
		out = append(out, names.At(here))
	}
	if here != l.Start {
		return out, false, fmt.Sprintf("the ring starts at %s and finishes at %s",
			names.At(l.Start), names.At(here))
	}
	return out, true, ""
}

// Path writes the trace out with arrows.
func (l *Loop) Path() string {
	trace, _, _ := l.Trace()
	parts := make([]string, 0, len(trace))
	for _, name := range trace {
		parts = append(parts, name.String())
	}
	return strings.Join(parts, " -> ")
}

// Contains reports whether the ring walks a given leg.
func (l *Loop) Contains(which int) bool {
	for _, ref := range l.legs {
		if ref.Which == which {
			return true
		}
	}
	return false
}

// Set is the independent loops of a network.
type Set struct {
	net   *network.Network
	loops []*Loop
	// shared[which] is how many of the loops walk leg which.
	shared []int
}

// Len is how many loops there are.
func (s *Set) Len() int { return len(s.loops) }

// At is one loop, counted from one.
func (s *Set) At(number int) *Loop {
	if number < 1 || number > len(s.loops) {
		return nil
	}
	return s.loops[number-1]
}

// All lists the loops, in the caller's own copy of the list.
func (s *Set) All() []*Loop {
	out := make([]*Loop, len(s.loops))
	copy(out, s.loops)
	return out
}

// Network is the network the loops were found in.
func (s *Set) Network() *network.Network { return s.net }

// Shared is how many loops walk a given leg. A leg that no loop walks is on a
// dead-end branch and nothing checks it.
func (s *Set) Shared(which int) int { return s.shared[which] }

// SharedLegs is how many legs are walked by more than one loop. Where loops share
// legs they cannot be settled one at a time, because putting one right disturbs
// the other.
func (s *Set) SharedLegs() int {
	n := 0
	for _, held := range s.shared {
		if held > 1 {
			n++
		}
	}
	return n
}

// Worst answers with the loop whose misclosure is the largest fraction of its
// length, which is the one worth looking at first, and nil when there are none.
func (s *Set) Worst() *Loop {
	var worst *Loop
	ratio := -1.0
	for _, held := range s.loops {
		if held.Length() <= 0 {
			continue
		}
		if got := held.Misclosure().Length() / held.Length(); got > ratio {
			ratio, worst = got, held
		}
	}
	return worst
}

// Find works out the independent loops of a network.
func Find(n *network.Network) *Set {
	s := &Set{net: n, shared: make([]int, n.LegCount())}
	for _, closing := range n.Spare() {
		held := n.Leg(closing)
		a, b := held.FromIndex, held.ToIndex
		ring := []Ref{{Which: closing, Forward: true}}
		up, down := split(n, b, a)
		ring = append(ring, up...)
		ring = append(ring, down...)
		s.loops = append(s.loops, &Loop{
			Number:  len(s.loops) + 1,
			Start:   a,
			Closing: closing,
			net:     n,
			legs:    ring,
		})
	}
	for _, held := range s.loops {
		for _, ref := range held.legs {
			s.shared[ref.Which]++
		}
	}
	return s
}

// split answers with the two halves of the route through the tree from b back to a:
// the climb from b up to the station the two of them meet at, and the descent from
// there down to a.
func split(n *network.Network, b, a int) (up, down []Ref) {
	high, low := b, a
	for n.Depth(high) > n.Depth(low) {
		which, parent, ok := n.Parent(high)
		if !ok {
			break
		}
		up = append(up, ref(n, which, high))
		high = parent
	}
	for n.Depth(low) > n.Depth(high) {
		which, parent, ok := n.Parent(low)
		if !ok {
			break
		}
		down = append(down, ref(n, which, low))
		low = parent
	}
	for high != low {
		which, parent, ok := n.Parent(high)
		if !ok {
			break
		}
		up = append(up, ref(n, which, high))
		high = parent

		which, parent, ok = n.Parent(low)
		if !ok {
			break
		}
		down = append(down, ref(n, which, low))
		low = parent
	}
	// The descent was gathered from a upwards, so it is walked the other way about.
	reversed := make([]Ref, 0, len(down))
	for at := len(down) - 1; at >= 0; at-- {
		reversed = append(reversed, Ref{Which: down[at].Which, Forward: !down[at].Forward})
	}
	return up, reversed
}

// ref marks a tree leg walked in the direction that leaves the station given.
func ref(n *network.Network, which, leaving int) Ref {
	return Ref{Which: which, Forward: n.Leg(which).FromIndex == leaving}
}

// Render prints the loops.
func (s *Set) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "loops     %s\n", s.net.Survey.Name)
	fmt.Fprintf(&b, "count     %d independent loop(s), %d leg(s) walked by more than one\n",
		len(s.loops), s.SharedLegs())
	if len(s.loops) == 0 {
		fmt.Fprintf(&b, "verdict   nothing in this survey checks anything else\n")
		return b.String()
	}
	fmt.Fprintf(&b, "loop  legs      length     misclosure          east    north       up\n")
	for _, held := range s.loops {
		out := held.Misclosure()
		fmt.Fprintf(&b, "%-4d  %4d  %9.2f  %13.3f  %8.3f %8.3f %8.3f\n",
			held.Number, held.Size(), held.Length(), out.Length(), out.East, out.North, out.Up)
	}
	for _, held := range s.loops {
		fmt.Fprintf(&b, "ring %-2d   %s\n", held.Number, held.Path())
	}
	unwalked := 0
	for which := 0; which < s.net.LegCount(); which++ {
		if s.shared[which] == 0 {
			unwalked++
		}
	}
	fmt.Fprintf(&b, "unchecked %d leg(s) lie on no loop at all\n", unwalked)
	if worst := s.Worst(); worst != nil {
		fmt.Fprintf(&b, "worst     loop %d, %.3f m out over %.2f m\n",
			worst.Number, worst.Misclosure().Length(), worst.Length())
	}
	return b.String()
}

// Closes reports whether every loop of the set closes to within a tolerance, and
// says which one does not.
func (s *Set) Closes(tolerance float64) (bool, string) {
	for _, held := range s.loops {
		if out := held.Misclosure().Length(); out > tolerance {
			return false, fmt.Sprintf("loop %d is %.6f m out", held.Number, out)
		}
	}
	return true, ""
}

// Rings reports whether every loop really is a route that comes back to where it
// started, and says which one is not.
func (s *Set) Rings() (bool, string) {
	for _, held := range s.loops {
		if _, ok, why := held.Trace(); !ok {
			return false, fmt.Sprintf("loop %d is no longer a route: %s", held.Number, why)
		}
	}
	return true, ""
}

// Shut is the misclosure below which a loop is taken to close exactly, in metres.
// Nothing underground is measured to a nanometre, so a loop inside this is shut and
// what is left of it is the arithmetic and not the survey.
const Shut = 1e-9

// Worth is a small helper the reports use: the misclosure of a loop as one part in
// so many of its length. It answers with positive infinity for a loop that closes
// exactly.
func Worth(l *Loop) float64 {
	out := l.Misclosure().Length()
	if out <= Shut {
		return math.Inf(1)
	}
	return l.Length() / out
}
