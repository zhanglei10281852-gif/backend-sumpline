// Package network hangs a survey's legs together into a graph and gives every
// station a provisional set of coordinates.
//
// The legs of a survey are a graph: the stations are its vertices and the legs its
// edges. Two things fall out of that graph before any arithmetic is done. The first
// is which stretches of passage hang together at all: a survey that has been typed
// in with a station name misspelt has a piece of cave floating free of the rest,
// and the misspelling shows up as a break in the graph and nowhere else. The second
// is which legs are needed to reach every station once and which are spare: a leg
// that joins two stations already reached closes a loop, and the loops are where
// the survey can be checked against itself.
//
// Coordinates are provisional because they are worked out along a spanning tree,
// which is to say by one route to each station out of however many there are. Any
// other route would give slightly different coordinates, and the difference is the
// loop closure error. Nothing is adjusted here.
//
// A stretch of passage with no fixed station anywhere in it has no coordinates at
// all. It has a shape, and that shape can be drawn, but there is nothing to say
// where in the hill it sits or how deep it is; hanging it off the origin would put
// it on top of whatever else is there and quietly spoil every figure taken from the
// survey as a whole. So it is refused.
package network

import (
	"fmt"
	"sort"
	"strings"

	"sumpline/internal/geom"
	"sumpline/internal/leg"
	"sumpline/internal/station"
)

// Network is a survey hung together, with provisional coordinates.
type Network struct {
	Survey *leg.Survey

	legs  []leg.Leg
	disp  []geom.Point
	names *station.Set

	// touching[s] lists the numbers of the legs that touch station s.
	touching [][]int

	component []int
	roots     []int

	// parentLeg[s] is the leg that station s was first reached along, or -1 for a
	// root. parentOf[s] is the station at the other end of it.
	parentLeg []int
	parentOf  []int
	depth     []int
	order     []int

	tree    []bool
	spare   []int
	coords  []geom.Point
	misfits []Misfit
}

// Misfit is a fixed station whose provisional coordinates do not agree with where
// the file says it is, which happens when a component holds more than one fix.
type Misfit struct {
	Name station.Name
	Says geom.Point
	Puts geom.Point
}

// Off is how far the provisional coordinates sit from the fix.
func (m Misfit) Off() float64 { return m.Puts.Sub(m.Says).Length() }

// Build hangs a survey together.
func Build(s *leg.Survey) (*Network, error) {
	if s == nil {
		return nil, fmt.Errorf("there is no survey to hang together")
	}
	n := &Network{Survey: s, legs: s.Legs(), names: s.Stations()}
	count := n.names.Len()
	if count == 0 || len(n.legs) == 0 {
		return nil, fmt.Errorf("%s holds no legs", s.Name)
	}

	n.disp = make([]geom.Point, len(n.legs))
	for at, held := range n.legs {
		point, err := s.Displacement(held)
		if err != nil {
			return nil, err
		}
		n.disp[at] = point
	}

	n.touching = make([][]int, count)
	for at, held := range n.legs {
		n.touching[held.FromIndex] = append(n.touching[held.FromIndex], at)
		n.touching[held.ToIndex] = append(n.touching[held.ToIndex], at)
	}

	n.findComponents()
	if err := n.findRoots(); err != nil {
		return nil, err
	}
	n.walk()
	return n, nil
}

// findComponents labels every station with the piece of cave it belongs to,
// numbering the pieces in the order their first station was met.
func (n *Network) findComponents() {
	count := n.names.Len()
	n.component = make([]int, count)
	for at := range n.component {
		n.component[at] = -1
	}
	pieces := 0
	queue := make([]int, 0, count)
	for start := 0; start < count; start++ {
		if n.component[start] >= 0 {
			continue
		}
		n.component[start] = pieces
		queue = append(queue[:0], start)
		for len(queue) > 0 {
			here := queue[0]
			queue = queue[1:]
			for _, which := range n.touching[here] {
				far, _ := n.legs[which].Other(here)
				if n.component[far] < 0 {
					n.component[far] = pieces
					queue = append(queue, far)
				}
			}
		}
		pieces++
	}
	n.roots = make([]int, pieces)
	for at := range n.roots {
		n.roots[at] = -1
	}
}

// findRoots picks the fixed station each piece of cave is to be hung from, and
// refuses a survey with a piece that has none.
func (n *Network) findRoots() error {
	for _, fix := range n.Survey.Fixes() {
		at, ok := n.names.Index(fix.Name)
		if !ok {
			continue
		}
		piece := n.component[at]
		if n.roots[piece] < 0 {
			n.roots[piece] = at
		}
	}
	var floating []string
	for piece, root := range n.roots {
		if root >= 0 {
			continue
		}
		var held []string
		first := -1
		for at := 0; at < n.names.Len(); at++ {
			if n.component[at] == piece {
				held = append(held, n.names.At(at).String())
				if first < 0 {
					first = at
				}
			}
		}
		// Hang it from its own first station all the same, so that its shape can be
		// worked out and printed. Where that shape sits is another matter: the
		// station is at the origin because nothing says where else to put it.
		n.roots[piece] = first
		sort.Strings(held)
		floating = append(floating, strings.Join(held, ", "))
	}
	if len(floating) > 0 {
		return fmt.Errorf("%s: %d piece(s) of the survey have no fixed station anywhere in them, so there is nothing to say where in the hill they sit: %s; fix a station in each, or find the leg that should join them to the rest",
			n.Survey.Name, len(floating), strings.Join(floating, " | "))
	}
	return nil
}

// walk works the tree out from each root and hangs the coordinates on it.
func (n *Network) walk() {
	count := n.names.Len()
	n.parentLeg = make([]int, count)
	n.parentOf = make([]int, count)
	n.depth = make([]int, count)
	n.coords = make([]geom.Point, count)
	n.tree = make([]bool, len(n.legs))
	seen := make([]bool, count)
	for at := range n.parentLeg {
		n.parentLeg[at] = -1
		n.parentOf[at] = -1
	}
	queue := make([]int, 0, count)
	for _, root := range n.roots {
		if root < 0 || seen[root] {
			continue
		}
		seen[root] = true
		if fix := n.Survey.Fix(n.names.At(root)); fix != nil {
			n.coords[root] = fix.At
		}
		n.order = append(n.order, root)
		queue = append(queue[:0], root)
		for len(queue) > 0 {
			here := queue[0]
			queue = queue[1:]
			for _, which := range n.touching[here] {
				held := n.legs[which]
				far, _ := held.Other(here)
				if seen[far] {
					continue
				}
				seen[far] = true
				n.tree[which] = true
				n.parentLeg[far] = which
				n.parentOf[far] = here
				n.depth[far] = n.depth[here] + 1
				n.coords[far] = n.coords[here].Add(n.Along(which, here))
				n.order = append(n.order, far)
				queue = append(queue, far)
			}
		}
	}
	for at := range n.tree {
		if !n.tree[at] {
			n.spare = append(n.spare, at)
		}
	}
	for _, fix := range n.Survey.Fixes() {
		at, ok := n.names.Index(fix.Name)
		if !ok {
			continue
		}
		if off := n.coords[at].Sub(fix.At); !off.IsZero() {
			n.misfits = append(n.misfits, Misfit{Name: fix.Name, Says: fix.At, Puts: n.coords[at]})
		}
	}
}

// Along answers with the offset from one end of a leg to the other, in the
// direction that leaves the station given. A leg read the other way about is the
// same leg backwards.
func (n *Network) Along(which, from int) geom.Point {
	held := n.legs[which]
	if from == held.FromIndex {
		return n.disp[which]
	}
	return n.disp[which].Negate()
}

// Displacement is the offset of a leg as it was read, from its first station to
// its second.
func (n *Network) Displacement(which int) geom.Point { return n.disp[which] }

// Legs lists the legs, in the caller's own copy.
func (n *Network) Legs() []leg.Leg {
	out := make([]leg.Leg, len(n.legs))
	copy(out, n.legs)
	return out
}

// Leg is one leg, counted from nought.
func (n *Network) Leg(which int) leg.Leg { return n.legs[which] }

// LegCount is how many legs the network holds.
func (n *Network) LegCount() int { return len(n.legs) }

// Stations is the set of station names.
func (n *Network) Stations() *station.Set { return n.names }

// Count is how many stations the network holds.
func (n *Network) Count() int { return n.names.Len() }

// Coord is the provisional position of one station.
func (n *Network) Coord(at int) geom.Point { return n.coords[at] }

// Coords lists the provisional positions in station order, in the caller's own
// copy.
func (n *Network) Coords() []geom.Point {
	out := make([]geom.Point, len(n.coords))
	copy(out, n.coords)
	return out
}

// Pieces is how many separate stretches of passage the survey holds.
func (n *Network) Pieces() int { return len(n.roots) }

// PieceOf is which stretch a station belongs to.
func (n *Network) PieceOf(at int) int { return n.component[at] }

// Root is the station a stretch is hung from.
func (n *Network) Root(piece int) int { return n.roots[piece] }

// IsTree reports whether a leg was needed to reach a station for the first time.
func (n *Network) IsTree(which int) bool { return n.tree[which] }

// Spare lists the legs that were not needed to reach anything, which are the ones
// that close loops, in the caller's own copy.
func (n *Network) Spare() []int {
	out := make([]int, len(n.spare))
	copy(out, n.spare)
	return out
}

// Parent answers with the leg a station was first reached along and the station at
// the other end of it. A root has neither.
func (n *Network) Parent(at int) (which, from int, ok bool) {
	if n.parentLeg[at] < 0 {
		return -1, -1, false
	}
	return n.parentLeg[at], n.parentOf[at], true
}

// Depth is how many legs a station sits from the root of its stretch.
func (n *Network) Depth(at int) int { return n.depth[at] }

// Order lists the stations in the order the tree reached them, which is an order
// every station comes after the one it hangs off, in the caller's own copy. It is
// the order coordinates have to be worked out in.
func (n *Network) Order() []int {
	out := make([]int, len(n.order))
	copy(out, n.order)
	return out
}

// Misfits lists the fixed stations whose provisional coordinates do not agree with
// the file, in the caller's own copy.
func (n *Network) Misfits() []Misfit {
	out := make([]Misfit, len(n.misfits))
	copy(out, n.misfits)
	return out
}

// Loops is how many independent loops the network holds. It is the number of legs
// less the number of stations plus the number of separate stretches, and it is the
// number of legs that were spare.
func (n *Network) Loops() int { return len(n.legs) - n.names.Len() + len(n.roots) }

// Render prints what the network came to.
func (n *Network) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "network   %s\n", n.Survey.Name)
	fmt.Fprintf(&b, "graph     %d leg(s) over %d station(s) in %d piece(s)\n",
		len(n.legs), n.names.Len(), len(n.roots))
	fmt.Fprintf(&b, "tree      %d leg(s) reach every station, %d spare\n",
		n.names.Len()-len(n.roots), len(n.spare))
	fmt.Fprintf(&b, "loops     %d independent loop(s)\n", n.Loops())
	for piece, root := range n.roots {
		held := 0
		for at := 0; at < n.names.Len(); at++ {
			if n.component[at] == piece {
				held++
			}
		}
		fmt.Fprintf(&b, "piece     %d hung from %s, %d station(s)\n", piece+1, n.names.At(root), held)
	}
	if len(n.spare) > 0 {
		fmt.Fprintf(&b, "closing   ")
		which := make([]string, 0, len(n.spare))
		for _, at := range n.spare {
			which = append(which, fmt.Sprintf("%s-%s", n.legs[at].From, n.legs[at].To))
		}
		fmt.Fprintf(&b, "%s\n", strings.Join(which, ", "))
	}
	for _, held := range n.misfits {
		fmt.Fprintf(&b, "misfit    %s is fixed at %s and the tree puts it at %s, %.3f m off\n",
			held.Name, held.Says, held.Puts, held.Off())
	}
	deepest, shallowest := 0, 0
	for at := range n.coords {
		if n.coords[at].Up < n.coords[deepest].Up {
			deepest = at
		}
		if n.coords[at].Up > n.coords[shallowest].Up {
			shallowest = at
		}
	}
	fmt.Fprintf(&b, "provisional the tree puts %s highest at %.2f m and %s lowest at %.2f m\n",
		n.names.At(shallowest), n.coords[shallowest].Up, n.names.At(deepest), n.coords[deepest].Up)
	return b.String()
}
