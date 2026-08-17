package report

import (
	"strings"
	"testing"

	"sumpline/internal/leg"
	"sumpline/internal/network"
)

const hole = `# name: Test Hole
# fix: ent 0 0 300 entrance
from  to    tape  compass  clino
ent   a1    10.00     90.0    0.0
a1    a2    15.00    180.0  -30.0
a2    b1    20.00        -  -90.0
b1    ent   25.00    300.0  +10.0
a1    q1     5.00     45.0   +5.0
`

func read(t *testing.T) *leg.Survey {
	t.Helper()
	held, err := leg.ParseString("hole.dat", hole)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return held
}

func hang(t *testing.T) *network.Network {
	t.Helper()
	n, err := network.Build(read(t))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return n
}

func TestLegsPrintsAWindow(t *testing.T) {
	s := read(t)
	got := Legs(s, 2, 2)
	for _, want := range []string{
		"leg   from       to           tape  compass   clino",
		"2     a1         a2          15.00    180.0   -30.0",
		"3     a2         b1          20.00        -   -90.0",
		"more  2 further leg(s) not printed",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("the table says nothing about %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\n1     ent") {
		t.Fatalf("the window ran back before where it was asked to:\n%s", got)
	}
	if strings.Contains(got, "\n4     b1") {
		t.Fatalf("the window ran past its count:\n%s", got)
	}
	// A plumbed leg has a dash where its bearing would be and no horizontal part.
	if !strings.Contains(got, "-90.0      0.000      0.000    -20.000") {
		t.Fatalf("the plumbed leg reads:\n%s", got)
	}
	// A window from before the beginning starts at the beginning, and one that runs
	// past the end stops at the end without saying there is more.
	whole := Legs(s, 0, 99)
	if !strings.Contains(whole, "\n1     ent") || !strings.Contains(whole, "\n5     a1") {
		t.Fatalf("the whole table reads:\n%s", whole)
	}
	if strings.Contains(whole, "not printed") {
		t.Fatalf("the whole table says there is more:\n%s", whole)
	}
	// A window that starts past the end says so rather than printing an empty table.
	if got := Legs(s, 99, 5); !strings.Contains(got, "there are only 5 leg(s) in this survey") {
		t.Fatalf("a window past the end reads:\n%s", got)
	}
}

func TestLegsSaysSoWhenALegCannotBeReduced(t *testing.T) {
	held, err := leg.ParseString("short.dat", `# tape: -5.0
# fix: ent 0 0 0 entrance
from to tape compass clino
ent  a1   4.00   90.0   0.0
`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	got := Legs(held, 1, 5)
	if !strings.Contains(got, "which leaves") {
		t.Fatalf("the table says nothing about the leg it could not reduce:\n%s", got)
	}
}

func TestStationsPrintsEveryStationInNameOrder(t *testing.T) {
	n := hang(t)
	got := Stations(n, n.Coords())
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 6 {
		t.Fatalf("%d lines for a heading and 5 stations:\n%s", len(lines), got)
	}
	if !strings.HasPrefix(lines[0], "station      piece  legs  depth") {
		t.Fatalf("the heading reads %q", lines[0])
	}
	order := make([]string, 0, len(lines)-1)
	for _, line := range lines[1:] {
		order = append(order, strings.Fields(line)[0])
	}
	if got := strings.Join(order, ","); got != "a1,a2,b1,ent,q1" {
		t.Fatalf("the stations came out %q", got)
	}
	// The fixed station says so, and it is the one at depth nought.
	for _, want := range []string{"entrance", "300.000"} {
		if !strings.Contains(got, want) {
			t.Fatalf("the table says nothing about %q:\n%s", want, got)
		}
	}
	// a1 has three legs on it and q1 has one.
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		switch fields[0] {
		case "a1":
			if fields[2] != "3" {
				t.Fatalf("a1 has %s legs on it, want 3", fields[2])
			}
		case "q1":
			if fields[2] != "1" {
				t.Fatalf("q1 has %s legs on it, want 1", fields[2])
			}
		}
	}
}

func TestEndsFindsTheDeadEnds(t *testing.T) {
	n := hang(t)
	got := Ends(n)
	// Four of the five stations of this cave have passage on both sides of them,
	// because four of the legs make a ring; only the branch ends in nothing.
	if !strings.Contains(got, "ends      1 dead end(s): q1") {
		t.Fatalf("the dead ends read %q", got)
	}
	// And the same thing read off the graph rather than by eye.
	names := n.Stations()
	touching := make([]int, names.Len())
	for which := 0; which < n.LegCount(); which++ {
		held := n.Leg(which)
		touching[held.FromIndex]++
		touching[held.ToIndex]++
	}
	for at := range touching {
		named := strings.Contains(got, names.At(at).String())
		if (touching[at] == 1) != named {
			t.Fatalf("%s has %d leg(s) on it and the dead ends read %q",
				names.At(at), touching[at], got)
		}
	}
	// A cave that is all loop has no dead end at all.
	shut, err := leg.ParseString("shut.dat", `# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
p3   p1  14.14    315.0   0.0
`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	m, err := network.Build(shut)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got := Ends(m); !strings.Contains(got, "every station has passage on both sides of it") {
		t.Fatalf("the dead ends of a closed loop read %q", got)
	}
}
