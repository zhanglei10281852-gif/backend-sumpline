package extent

import (
	"math"
	"strings"
	"testing"

	"sumpline/internal/dataset"
	"sumpline/internal/leg"
	"sumpline/internal/network"
)

func measure(t *testing.T, text string) (*network.Network, *Extent) {
	t.Helper()
	held, err := leg.ParseString("test.dat", text)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	n, err := network.Build(held)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	got, err := Of(n, n.Coords())
	if err != nil {
		t.Fatalf("Of: %v", err)
	}
	return n, got
}

func TestTheFiguresOfAWholeCave(t *testing.T) {
	held := dataset.Of("swallet")
	if held == nil {
		t.Fatalf("there is no survey called swallet")
	}
	_, e := measure(t, held.Data)
	if e.Legs != 15 || e.Stations != 14 {
		t.Fatalf("%d legs over %d stations", e.Legs, e.Stations)
	}
	if math.Abs(e.Tape-220.38) > 0.01 {
		t.Fatalf("the cave is %.2f m long", e.Tape)
	}
	if math.Abs(e.Plan-118.11) > 0.01 {
		t.Fatalf("the plan length is %.2f m", e.Plan)
	}
	// The plan length is what is left of the passage once the height is taken out of
	// it, so it is always the shorter of the two.
	if e.Plan >= e.Tape {
		t.Fatalf("the plan length is %.2f m over %.2f m of passage", e.Plan, e.Tape)
	}
	if math.Abs(e.Range-78.49) > 0.01 {
		t.Fatalf("the vertical range is %.2f m", e.Range)
	}
	if e.Highest != "e2" || e.Lowest != "d2" {
		t.Fatalf("the top is %s and the bottom is %s", e.Highest, e.Lowest)
	}
	if math.Abs(e.MinUp-229.62) > 0.01 || math.Abs(e.MaxUp-308.10) > 0.01 {
		t.Fatalf("the survey runs from %.2f m to %.2f m", e.MinUp, e.MaxUp)
	}
	if math.Abs(e.Width()-52.16) > 0.01 || math.Abs(e.Breadth()-46.85) > 0.01 {
		t.Fatalf("the box is %.2f m by %.2f m", e.Width(), e.Breadth())
	}
	// The entrance is fixed at 305 m, and the aven comes out three metres above it,
	// so the depth is not the same as the range.
	if !e.HasEntrance || e.Entrance != "ent" {
		t.Fatalf("the entrance is %q (%v)", e.Entrance, e.HasEntrance)
	}
	if math.Abs(e.Depth-75.38) > 0.01 {
		t.Fatalf("the cave is %.2f m deep", e.Depth)
	}
	if math.Abs(e.Rise-3.10) > 0.01 {
		t.Fatalf("%.2f m lies above the entrance", e.Rise)
	}
	if e.Depth >= e.Range {
		t.Fatalf("the depth is %.2f m and the range is %.2f m", e.Depth, e.Range)
	}
	if math.Abs(e.Depth+e.Rise-e.Range) > 1e-9 {
		t.Fatalf("%.3f m down and %.3f m up do not add to a range of %.3f m", e.Depth, e.Rise, e.Range)
	}
	if ok, why := e.Sound(); !ok {
		t.Fatalf("the figures do not hang together: %s", why)
	}
	for _, want := range []string{
		"extent    Great Swallet",
		"size      15 leg(s) over 14 station(s)",
		"length    220.38 m of passage, 118.11 m of it on the plan",
		"range     78.49 m from e2 at the top to d2 at the bottom",
		"entrance  ent",
		"depth     75.38 m below the entrance",
		"rise      3.10 m above the entrance",
		"check     the figures hang together",
	} {
		if !strings.Contains(e.Render(), want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, e.Render())
		}
	}
}

func TestTheBoxIsTheCornersTheStationsReach(t *testing.T) {
	_, e := measure(t, `# name: Square Hole
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
p3   p4  10.00    270.0   0.0
p4   p1  10.00      0.0   0.0
`)
	if math.Abs(e.MinEast) > 1e-9 || math.Abs(e.MaxEast-10) > 1e-9 {
		t.Fatalf("east runs %.9f to %.9f", e.MinEast, e.MaxEast)
	}
	if math.Abs(e.MinNorth+10) > 1e-9 || math.Abs(e.MaxNorth) > 1e-9 {
		t.Fatalf("north runs %.9f to %.9f", e.MinNorth, e.MaxNorth)
	}
	if math.Abs(e.Width()-10) > 1e-9 || math.Abs(e.Breadth()-10) > 1e-9 {
		t.Fatalf("the box is %.9f by %.9f", e.Width(), e.Breadth())
	}
	// A level cave has no range, no depth and no rise, and its plan length is the
	// whole of it.
	if e.Range > 1e-9 || e.Depth > 1e-9 || e.Rise > 1e-9 {
		t.Fatalf("a level cave has a range of %.9f, a depth of %.9f and a rise of %.9f",
			e.Range, e.Depth, e.Rise)
	}
	if math.Abs(e.Plan-e.Tape) > 1e-9 {
		t.Fatalf("a level cave is %.9f m of passage and %.9f m of plan", e.Tape, e.Plan)
	}
	if ok, why := e.Sound(); !ok {
		t.Fatalf("the figures do not hang together: %s", why)
	}
	if !strings.Contains(e.Render(), "rise      nothing lies above the entrance") {
		t.Fatalf("the report reads:\n%s", e.Render())
	}
}

func TestAShaftIsAllDepthAndNoPlan(t *testing.T) {
	_, e := measure(t, `# name: Deep Shaft
# fix: top 0 0 500 entrance
from to  tape compass clino
top  bot 60.00       - -90.0
`)
	if math.Abs(e.Plan) > 1e-9 {
		t.Fatalf("a shaft covers %.9f m of ground", e.Plan)
	}
	if math.Abs(e.Tape-60) > 1e-9 {
		t.Fatalf("a sixty metre shaft is %.9f m of passage", e.Tape)
	}
	if math.Abs(e.Depth-60) > 1e-9 || math.Abs(e.Range-60) > 1e-9 {
		t.Fatalf("depth=%.9f range=%.9f", e.Depth, e.Range)
	}
	if e.Lowest != "bot" || e.Highest != "top" {
		t.Fatalf("the top is %s and the bottom is %s", e.Highest, e.Lowest)
	}
	if ok, why := e.Sound(); !ok {
		t.Fatalf("the figures do not hang together: %s", why)
	}
}

func TestAnAvenAboveTheEntranceCountsAsRiseAndNotAsDepth(t *testing.T) {
	_, e := measure(t, `# name: Rising Hole
# fix: ent 0 0 200 entrance
from to tape compass clino
ent  a1  10.00        - +90.0
ent  b1  20.00        - -90.0
`)
	if math.Abs(e.Rise-10) > 1e-9 {
		t.Fatalf("the rise is %.9f m, want 10", e.Rise)
	}
	if math.Abs(e.Depth-20) > 1e-9 {
		t.Fatalf("the depth is %.9f m, want 20", e.Depth)
	}
	if math.Abs(e.Range-30) > 1e-9 {
		t.Fatalf("the range is %.9f m, want 30", e.Range)
	}
	if ok, why := e.Sound(); !ok {
		t.Fatalf("the figures do not hang together: %s", why)
	}
}

func TestOfRefusesWhatItCannotMeasure(t *testing.T) {
	if _, err := Of(nil, nil); err == nil {
		t.Fatalf("nothing at all was measured")
	}
	n, _ := measure(t, `# name: Square Hole
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
`)
	if _, err := Of(n, nil); err == nil ||
		!strings.Contains(err.Error(), "set(s) of coordinates") {
		t.Fatalf("Of with no coordinates gave %v", err)
	}
	if _, err := Of(n, n.Coords()[:1]); err == nil {
		t.Fatalf("Of with too few coordinates was accepted")
	}
}
