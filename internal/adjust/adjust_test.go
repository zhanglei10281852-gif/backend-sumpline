package adjust

import (
	"math"
	"strings"
	"testing"

	"sumpline/internal/dataset"
	"sumpline/internal/leg"
	"sumpline/internal/loop"
	"sumpline/internal/network"
)

// square is a ten metre square whose last leg is ten centimetres too long, with a
// branch hanging off it that lies on no loop.
const square = `# name: Square Hole
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
p3   p4  10.00    270.0   0.0
p4   p1  10.10      0.0   0.0
p2   q1   5.00     45.0 +10.0
`

func settle(t *testing.T, text string) (*network.Network, *loop.Set, *Adjustment) {
	t.Helper()
	held, err := leg.ParseString("test.dat", text)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	n, err := network.Build(held)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	set := loop.Find(n)
	got, err := Distribute(set)
	if err != nil {
		t.Fatalf("Distribute: %v", err)
	}
	return n, set, got
}

func shelf(t *testing.T, name string) (*network.Network, *loop.Set, *Adjustment) {
	t.Helper()
	held := dataset.Of(name)
	if held == nil {
		t.Fatalf("there is no survey called %s", name)
	}
	return settle(t, held.Data)
}

func TestTheMisclosureIsSharedOutInProportionToLength(t *testing.T) {
	n, set, a := settle(t, square)
	if set.Len() != 1 {
		t.Fatalf("%d loops, want 1", set.Len())
	}
	if !a.Settled {
		t.Fatalf("one loop on its own did not settle: %.9f m left", a.Worst)
	}
	if a.Worst > Tolerance {
		t.Fatalf("%.12f m left on the worst loop", a.Worst)
	}
	if ok, why := a.Closes(Tolerance); !ok {
		t.Fatalf("the loop does not close: %s", why)
	}
	// Each of the four legs of the loop takes its own length's share of the ten
	// centimetres, and the four legs are all but the same length, so the four shares
	// are all but the same: a hair under two and a half centimetres each.
	held := set.At(1)
	total := held.Length()
	for _, ref := range held.Legs() {
		want := 0.1 * n.Displacement(ref.Which).Length() / total
		if got := a.Correction(ref.Which).Length(); math.Abs(got-want) > 1e-9 {
			t.Fatalf("leg %d took a correction of %.9f m, want %.9f", ref.Which, got, want)
		}
		if got := a.Correction(ref.Which).Length(); got < 0.024 || got > 0.026 {
			t.Fatalf("leg %d took a correction of %.9f m", ref.Which, got)
		}
	}
	// The leg that lies on no loop takes nothing at all, because nothing checks it.
	branch := -1
	for which := 0; which < n.LegCount(); which++ {
		if set.Shared(which) == 0 {
			branch = which
		}
	}
	if branch < 0 {
		t.Fatalf("every leg lies on a loop")
	}
	if got := a.Correction(branch); !got.IsZero() {
		t.Fatalf("the branch leg took a correction of %s", got)
	}
	if a.Adjusted(branch) != n.Displacement(branch) {
		t.Fatalf("the branch leg was moved")
	}
	// The corrections add up to the misclosure and no more.
	sum := a.Correction(0)
	for which := 1; which < n.LegCount(); which++ {
		sum = sum.Add(a.Correction(which))
	}
	if got := sum.Length(); math.Abs(got-0.1) > 1e-9 {
		t.Fatalf("the corrections add up to %.9f m against a misclosure of 0.1", got)
	}
	// The corrections point against the misclosure, not with it.
	before := held.Misclosure()
	if got := sum.Add(before).Length(); got > 1e-9 {
		t.Fatalf("the corrections and the misclosure came to %.9f m", got)
	}
}

func TestTheFixStaysWhereItIsAndTheRestMoves(t *testing.T) {
	n, _, a := settle(t, square)
	names := n.Stations()
	root := n.Root(0)
	if names.At(root) != "p1" {
		t.Fatalf("the piece is hung from %s", names.At(root))
	}
	if a.Coord(root) != n.Coord(root) {
		t.Fatalf("the fixed station moved from %s to %s", n.Coord(root), a.Coord(root))
	}
	moved := 0
	for at := 0; at < n.Count(); at++ {
		if a.Coord(at).Sub(n.Coord(at)).Length() > 1e-12 {
			moved++
		}
	}
	if moved == 0 {
		t.Fatalf("nothing moved at all")
	}
	if a.Moved <= 0 || a.MovedName == "" {
		t.Fatalf("the furthest anything moved is %g m by %q", a.Moved, a.MovedName)
	}
	// Nothing moves further than the misclosure it came from.
	if a.Moved > 0.1+1e-9 {
		t.Fatalf("something moved %.9f m to settle a misclosure of 0.1 m", a.Moved)
	}
	// The settled coordinates are the caller's own.
	coords := a.Coords()
	coords[0].Up = 0
	if again := a.Coords(); again[0] != a.Coord(0) {
		t.Fatalf("writing into the coordinates changed the adjustment")
	}
	// Sharing a tenth of a metre out over forty metres of survey does not do violence
	// to the measurements.
	worst, name := a.Stretched()
	if worst > 0.01 {
		t.Fatalf("%s changed length by %.4f%%", name, 100*worst)
	}
	if name == "" {
		t.Fatalf("nothing changed length at all")
	}
}

func TestLoopsWithNoLegInCommonSettleInOneSweep(t *testing.T) {
	// The two loops of Great Swallet have no leg between them, so putting one right
	// cannot disturb the other.
	_, set, a := shelf(t, "swallet")
	if set.Len() != 2 {
		t.Fatalf("%d loops, want 2", set.Len())
	}
	if set.SharedLegs() != 0 {
		t.Fatalf("%d legs walked by more than one loop", set.SharedLegs())
	}
	if a.Sweeps != 1 {
		t.Fatalf("%d sweeps for two loops with no leg in common", a.Sweeps)
	}
	if !a.Settled || a.Worst > Tolerance {
		t.Fatalf("settled=%v with %.12f m left", a.Settled, a.Worst)
	}
	if ok, why := a.Closes(Tolerance); !ok {
		t.Fatalf("the loops do not close: %s", why)
	}
	if math.Abs(a.Moved-0.276) > 0.001 {
		t.Fatalf("the furthest anything moved is %.3f m, want 0.276", a.Moved)
	}
	if a.MovedName != "d2" {
		t.Fatalf("the station that moved furthest is %s", a.MovedName)
	}
	for _, want := range []string{
		"adjust    Great Swallet",
		"loops     2 shared out over 1 sweep(s)",
		"shared    0 leg(s) walked by more than one loop",
		"settled   every loop closes to within 1e-09 m",
		"moved     d2 moved furthest, by 0.276 m",
		"stretched c1-d1 changed length most, by 0.4113%",
	} {
		if !strings.Contains(a.Render(), want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, a.Render())
		}
	}
}

func TestASurveyWithNoLoopInItIsAlreadySettled(t *testing.T) {
	n, set, a := settle(t, `# name: Dead End
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
`)
	if set.Len() != 0 {
		t.Fatalf("%d loops", set.Len())
	}
	if !a.Settled || a.Worst != 0 {
		t.Fatalf("settled=%v worst=%g", a.Settled, a.Worst)
	}
	for which := 0; which < n.LegCount(); which++ {
		if !a.Correction(which).IsZero() {
			t.Fatalf("leg %d was corrected with nothing to correct it against", which)
		}
	}
	for at := 0; at < n.Count(); at++ {
		if a.Coord(at) != n.Coord(at) {
			t.Fatalf("%s moved with no loop to move it", n.Stations().At(at))
		}
	}
}

func TestDistributeRefusesNothingAtAll(t *testing.T) {
	if _, err := Distribute(nil); err == nil {
		t.Fatalf("nothing at all was settled")
	}
}

func TestASteepLoopIsSettledLikeAnyOther(t *testing.T) {
	// The correction goes on in three dimensions, so a loop whose misclosure is
	// nearly all vertical is closed the same as one whose misclosure is flat.
	_, set, a := settle(t, `# name: Shaft Loop
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  20.00     90.0   0.0
p2   p3  20.00        - -90.0
p3   p4  20.00    270.0   0.0
p4   p1  19.50        - +90.0
`)
	if set.Len() != 1 {
		t.Fatalf("%d loops, want 1", set.Len())
	}
	before := set.At(1).Misclosure()
	if math.Abs(before.Up-(-0.5)) > 1e-9 || before.Plan() > 1e-9 {
		t.Fatalf("the misclosure is %s, want half a metre of it vertical and none flat", before)
	}
	if !a.Settled {
		t.Fatalf("a shaft loop did not settle: %.9f m left", a.Worst)
	}
	if ok, why := a.Closes(Tolerance); !ok {
		t.Fatalf("the shaft loop does not close: %s", why)
	}
	// The two plumbed legs carry a quarter of a metre between them and stay plumbed
	// only in so far as the correction lets them; what matters is that the ring shuts.
	total := a.Correction(0)
	for which := 1; which < 4; which++ {
		total = total.Add(a.Correction(which))
	}
	if got := total.Add(before).Length(); got > 1e-9 {
		t.Fatalf("the corrections and the misclosure came to %.9f m", got)
	}
}
