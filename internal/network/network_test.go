package network

import (
	"math"
	"strings"
	"testing"

	"sumpline/internal/leg"
	"sumpline/internal/station"
)

// square is four stations round a loop with a branch hanging off one of them, so
// there is one spare leg and one leg that no loop touches.
const square = `# name: Square Hole
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
p3   p4  10.00    270.0   0.0
p4   p1  10.00      0.0   0.0
p2   q1   5.00     45.0 +10.0
`

func hang(t *testing.T, text string) *Network {
	t.Helper()
	held, err := leg.ParseString("test.dat", text)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	n, err := Build(held)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return n
}

func TestBuildHangsTheLegsTogether(t *testing.T) {
	n := hang(t, square)
	if n.LegCount() != 5 || n.Count() != 5 {
		t.Fatalf("%d legs over %d stations, want 5 over 5", n.LegCount(), n.Count())
	}
	if n.Pieces() != 1 {
		t.Fatalf("%d pieces, want 1", n.Pieces())
	}
	if got := n.Root(0); n.Stations().At(got) != "p1" {
		t.Fatalf("the piece is hung from %s", n.Stations().At(got))
	}
	// Four legs reach all five stations and the fifth is spare, which is one loop.
	spare := n.Spare()
	if len(spare) != 1 {
		t.Fatalf("%d spare legs, want 1: %v", len(spare), spare)
	}
	if got := n.Leg(spare[0]); got.From != "p3" || got.To != "p4" {
		t.Fatalf("the spare leg is %s to %s", got.From, got.To)
	}
	if n.Loops() != 1 {
		t.Fatalf("%d loops, want 1", n.Loops())
	}
	if n.Loops() != len(spare) {
		t.Fatalf("%d loops against %d spare legs", n.Loops(), len(spare))
	}
	tree := 0
	for which := 0; which < n.LegCount(); which++ {
		if n.IsTree(which) {
			tree++
		}
	}
	if tree != n.Count()-n.Pieces() {
		t.Fatalf("%d tree legs for %d stations in %d pieces", tree, n.Count(), n.Pieces())
	}
	// Every station but the root hangs off one leg, and the root hangs off none.
	for at := 0; at < n.Count(); at++ {
		which, from, ok := n.Parent(at)
		if at == n.Root(0) {
			if ok {
				t.Fatalf("the root hangs off leg %d", which)
			}
			if n.Depth(at) != 0 {
				t.Fatalf("the root is %d legs from the root", n.Depth(at))
			}
			continue
		}
		if !ok {
			t.Fatalf("%s hangs off nothing", n.Stations().At(at))
		}
		if !n.IsTree(which) {
			t.Fatalf("%s hangs off a spare leg", n.Stations().At(at))
		}
		if _, touches := n.Leg(which).Other(from); !touches {
			t.Fatalf("%s hangs off a leg that does not touch its parent", n.Stations().At(at))
		}
		if n.Depth(at) != n.Depth(from)+1 {
			t.Fatalf("%s is at depth %d and hangs off a station at depth %d",
				n.Stations().At(at), n.Depth(at), n.Depth(from))
		}
	}
	// The order the tree reached the stations in puts every station after its parent.
	seen := make(map[int]bool)
	order := n.Order()
	if len(order) != n.Count() {
		t.Fatalf("%d stations in the order, want %d", len(order), n.Count())
	}
	for _, at := range order {
		if _, from, ok := n.Parent(at); ok && !seen[from] {
			t.Fatalf("%s comes before the station it hangs off", n.Stations().At(at))
		}
		seen[at] = true
	}
}

func TestTheCoordinatesFollowTheTreeFromTheFix(t *testing.T) {
	n := hang(t, square)
	names := n.Stations()
	at := func(name string) int {
		got, ok := names.Index(station.Name(name))
		if !ok {
			t.Fatalf("there is no station called %s", name)
		}
		return got
	}
	// The fix is where the file says it is.
	if got := n.Coord(at("p1")); math.Abs(got.Up-100) > 1e-9 || math.Abs(got.East) > 1e-9 {
		t.Fatalf("p1 is at %s", got)
	}
	// Ten metres due east of it, then ten south, then ten west.
	if got := n.Coord(at("p2")); math.Abs(got.East-10) > 1e-9 || math.Abs(got.North) > 1e-9 {
		t.Fatalf("p2 is at %s", got)
	}
	if got := n.Coord(at("p3")); math.Abs(got.East-10) > 1e-9 || math.Abs(got.North+10) > 1e-9 {
		t.Fatalf("p3 is at %s", got)
	}
	if got := n.Coord(at("p4")); math.Abs(got.East) > 1e-9 || math.Abs(got.North+10) > 1e-9 {
		t.Fatalf("p4 is at %s", got)
	}
	// This square closes exactly, so nothing is out and the fix is not a misfit.
	if got := len(n.Misfits()); got != 0 {
		t.Fatalf("%d misfits: %v", got, n.Misfits())
	}
	// A leg read the other way about is the same leg backwards.
	for which := 0; which < n.LegCount(); which++ {
		held := n.Leg(which)
		out := n.Along(which, held.FromIndex).Add(n.Along(which, held.ToIndex))
		if !out.IsZero() {
			t.Fatalf("leg %d one way and the other came to %s", which, out)
		}
		if n.Along(which, held.FromIndex) != n.Displacement(which) {
			t.Fatalf("leg %d as read is not the way it was read", which)
		}
	}
	// What is handed out belongs to the caller.
	coords := n.Coords()
	coords[0].Up = 0
	if again := n.Coords(); math.Abs(again[at("p1")].Up-100) > 1e-9 {
		t.Fatalf("writing into the coordinates changed the network")
	}
	legs := n.Legs()
	legs[0].Tape = 0
	if again := n.Legs(); again[0].Tape != 10 {
		t.Fatalf("writing into the legs changed the network")
	}
	spare := n.Spare()
	if len(spare) > 0 {
		spare[0] = 99
		if again := n.Spare(); again[0] == 99 {
			t.Fatalf("writing into the spare legs changed the network")
		}
	}
	order := n.Order()
	order[0] = 99
	if again := n.Order(); again[0] == 99 {
		t.Fatalf("writing into the order changed the network")
	}
}

// TestAPieceWithNoFixedStationIsRefused covers a survey that has a stretch of
// passage nothing outside the cave reaches. Coordinates come off a fixed station, so
// a piece with none has a shape and no place; hanging it off the origin would put it
// on top of whatever is already there.
func TestAPieceWithNoFixedStationIsRefused(t *testing.T) {
	held, err := leg.ParseString("split.dat", `# name: Split Hole
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
f1   f2  10.00     90.0   0.0
f2   f3  10.00    180.0   0.0
`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	_, err = Build(held)
	if err == nil {
		t.Fatalf("a survey with a floating piece was hung together")
	}
	for _, want := range []string{
		"Split Hole",
		"1 piece(s) of the survey have no fixed station anywhere in them",
		"f1, f2, f3",
		"fix a station in each, or find the leg that should join them to the rest",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%v, want it to mention %q", err, want)
		}
	}
	// Fixing a station in the floating piece is enough to let it through.
	held, err = leg.ParseString("joined.dat", `# name: Split Hole
# fix: p1 0 0 100 entrance
# fix: f1 60 -20 90
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
f1   f2  10.00     90.0   0.0
f2   f3  10.00    180.0   0.0
`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	n, err := Build(held)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if n.Pieces() != 2 {
		t.Fatalf("%d pieces, want 2", n.Pieces())
	}
	if n.Loops() != 0 {
		t.Fatalf("%d loops in two pieces with no spare leg", n.Loops())
	}
	names := n.Stations()
	f1, _ := names.Index("f1")
	p1, _ := names.Index("p1")
	if n.PieceOf(f1) == n.PieceOf(p1) {
		t.Fatalf("the two pieces came out as one")
	}
	if got := n.Coord(f1); math.Abs(got.East-60) > 1e-9 || math.Abs(got.Up-90) > 1e-9 {
		t.Fatalf("f1 is at %s and is fixed at (60, -20, 90)", got)
	}
	// And joining the two pieces with a leg is the other way to mend it.
	held, err = leg.ParseString("mended.dat", `# name: Split Hole
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
p3   f1  10.00    180.0   0.0
f1   f2  10.00     90.0   0.0
f2   f3  10.00    180.0   0.0
`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	n, err = Build(held)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if n.Pieces() != 1 {
		t.Fatalf("%d pieces after joining them, want 1", n.Pieces())
	}
}

func TestASecondFixInOnePieceIsAMisfit(t *testing.T) {
	// The tree is hung from the first fix, so a second fix in the same piece is a
	// check on it rather than a second place to hang from.
	n := hang(t, `# name: Tied Hole
# fix: p1 0 0 100 entrance
# fix: p3 10 -10 99
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
`)
	misfits := n.Misfits()
	if len(misfits) != 1 {
		t.Fatalf("%d misfits, want 1: %v", len(misfits), misfits)
	}
	if misfits[0].Name != "p3" {
		t.Fatalf("the misfit is %s", misfits[0].Name)
	}
	if got := misfits[0].Off(); math.Abs(got-1) > 1e-9 {
		t.Fatalf("the misfit is %.6f m, want 1", got)
	}
	if !strings.Contains(n.Render(), "misfit    p3 is fixed at") {
		t.Fatalf("the report says nothing about the misfit:\n%s", n.Render())
	}
	// What is handed out belongs to the caller.
	misfits[0].Name = "rewritten"
	if again := n.Misfits(); again[0].Name != "p3" {
		t.Fatalf("writing into the misfits changed the network")
	}
}

func TestRender(t *testing.T) {
	n := hang(t, square)
	for _, want := range []string{
		"network   Square Hole",
		"graph     5 leg(s) over 5 station(s) in 1 piece(s)",
		"tree      4 leg(s) reach every station, 1 spare",
		"loops     1 independent loop(s)",
		"piece     1 hung from p1, 5 station(s)",
		"closing   p3-p4",
	} {
		if !strings.Contains(n.Render(), want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, n.Render())
		}
	}
}

func TestBuildRefusesWhatItCannotHang(t *testing.T) {
	if _, err := Build(nil); err == nil {
		t.Fatalf("nothing at all was hung together")
	}
	// A tape correction that leaves a leg below nothing stops the network being
	// built at all, because there is no offset to hang anything on.
	held, err := leg.ParseString("short.dat", `# tape: -5.0
# fix: ent 0 0 0 entrance
from to tape compass clino
ent  a1   4.00   90.0   0.0
`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if _, err := Build(held); err == nil || !strings.Contains(err.Error(), "which leaves") {
		t.Fatalf("Build gave %v", err)
	}
}
