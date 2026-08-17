package loop

import (
	"math"
	"strings"
	"testing"

	"sumpline/internal/leg"
	"sumpline/internal/network"
	"sumpline/internal/station"
)

// square is a ten metre square that does not quite close: the last leg is ten
// centimetres too long.
const square = `# name: Square Hole
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
p3   p4  10.00    270.0   0.0
p4   p1  10.10      0.0   0.0
p2   q1   5.00     45.0 +10.0
`

func find(t *testing.T, text string) *Set {
	t.Helper()
	held, err := leg.ParseString("test.dat", text)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	n, err := network.Build(held)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return Find(n)
}

func TestARingIsARouteThatComesBackOnItself(t *testing.T) {
	s := find(t, square)
	if s.Len() != 1 {
		t.Fatalf("%d loops, want 1", s.Len())
	}
	held := s.At(1)
	if held == nil {
		t.Fatalf("loop 1 is not there")
	}
	if held.Number != 1 {
		t.Fatalf("loop 1 calls itself %d", held.Number)
	}
	if held.Size() != 4 {
		t.Fatalf("%d legs in the ring, want 4", held.Size())
	}
	trace, ok, why := held.Trace()
	if !ok {
		t.Fatalf("the ring is not a route: %s", why)
	}
	if got := path(trace); got != "p3 -> p4 -> p1 -> p2 -> p3" {
		t.Fatalf("the ring reads %q", got)
	}
	if got := held.Path(); got != "p3 -> p4 -> p1 -> p2 -> p3" {
		t.Fatalf("the ring reads %q", got)
	}
	// The ring starts and finishes at the same station and goes through every one of
	// its legs once.
	if trace[0] != trace[len(trace)-1] {
		t.Fatalf("the ring starts at %s and finishes at %s", trace[0], trace[len(trace)-1])
	}
	if len(trace) != held.Size()+1 {
		t.Fatalf("%d stations for %d legs", len(trace), held.Size())
	}
	seen := make(map[int]bool)
	for _, ref := range held.Legs() {
		if seen[ref.Which] {
			t.Fatalf("leg %d appears twice in the ring", ref.Which)
		}
		seen[ref.Which] = true
	}
	// The branch leg is on no loop at all, so nothing checks it.
	if s.At(2) != nil || s.At(0) != nil {
		t.Fatalf("there is a loop 0 or a loop 2")
	}
	if got := s.SharedLegs(); got != 0 {
		t.Fatalf("%d legs walked by more than one loop", got)
	}
	unwalked := 0
	for which := 0; which < s.Network().LegCount(); which++ {
		switch s.Shared(which) {
		case 0:
			unwalked++
		case 1:
		default:
			t.Fatalf("leg %d is walked %d times", which, s.Shared(which))
		}
	}
	if unwalked != 1 {
		t.Fatalf("%d legs lie on no loop, want 1", unwalked)
	}
	if !held.Contains(s.Network().Spare()[0]) {
		t.Fatalf("the ring does not walk the leg that closed it")
	}
}

func TestTheMisclosureIsWhatIsLeftOverAfterWalkingTheRing(t *testing.T) {
	s := find(t, square)
	held := s.At(1)
	// Three sides of ten metres and one of ten point one leaves ten centimetres.
	out := held.Misclosure()
	if got := out.Length(); math.Abs(got-0.1) > 1e-9 {
		t.Fatalf("the misclosure is %.9f m, want 0.1", got)
	}
	if math.Abs(out.Up) > 1e-9 {
		t.Fatalf("a level square closed %.9f m out vertically", out.Up)
	}
	if got := held.Length(); math.Abs(got-40.1) > 1e-9 {
		t.Fatalf("the ring runs through %.9f m, want 40.1", got)
	}
	// This square is level, so its plan length is its length.
	if got := held.PlanLength(); math.Abs(got-held.Length()) > 1e-9 {
		t.Fatalf("plan=%.9f against length=%.9f on a level loop", got, held.Length())
	}
	if got := Worth(held); math.Abs(got-401) > 1e-6 {
		t.Fatalf("the loop is one in %.6f, want 401", got)
	}
	// Walking a leg the other way about is the offset the other way about.
	for _, ref := range held.Legs() {
		other := Ref{Which: ref.Which, Forward: !ref.Forward}
		if !held.Along(ref).Add(held.Along(other)).IsZero() {
			t.Fatalf("leg %d one way and the other came to %s", ref.Which,
				held.Along(ref).Add(held.Along(other)))
		}
	}
	if worst := s.Worst(); worst == nil || worst.Number != 1 {
		t.Fatalf("the worst loop is %v", worst)
	}
	if ok, _ := s.Closes(0.2); !ok {
		t.Fatalf("a loop 0.1 m out does not close to within 0.2 m")
	}
	if ok, why := s.Closes(0.05); ok {
		t.Fatalf("a loop 0.1 m out closes to within 0.05 m")
	} else if !strings.Contains(why, "loop 1 is 0.100000 m out") {
		t.Fatalf("the complaint reads %q", why)
	}
	if ok, why := s.Rings(); !ok {
		t.Fatalf("the ring is not a route: %s", why)
	}
}

// TestARingHandedOutBelongsToTheCaller covers what the order of a ring is worth.
// The legs of a loop are held in the order they are walked, which is what makes the
// ring a route: each leg starts where the one before it finished. Taken in any other
// order they are the same set of legs and no longer anything anybody could walk, and
// a vector sum does not notice the difference. So whoever is handed a ring is handed
// a list of their own to sort, filter or extend.
func TestARingHandedOutBelongsToTheCaller(t *testing.T) {
	s := find(t, square)
	held := s.At(1)
	before := held.Path()

	// Sorting the legs of a ring, which is what anything sharing a misclosure out
	// over them wants to do.
	legs := held.Legs()
	for at := 0; at < len(legs)/2; at++ {
		legs[at], legs[len(legs)-1-at] = legs[len(legs)-1-at], legs[at]
	}
	if got := held.Path(); got != before {
		t.Fatalf("the ring read %q and now reads %q", before, got)
	}
	if ok, why := s.Rings(); !ok {
		t.Fatalf("reordering a list of legs broke the ring: %s", why)
	}

	// Writing into it, and extending it, are no different.
	legs = held.Legs()
	legs[0] = Ref{Which: 99, Forward: false}
	legs = append(legs, Ref{Which: 99, Forward: true})
	_ = legs
	if got := held.Path(); got != before {
		t.Fatalf("the ring now reads %q", got)
	}
	if got := held.Size(); got != 4 {
		t.Fatalf("the ring now holds %d legs", got)
	}
	if got := held.Misclosure().Length(); math.Abs(got-0.1) > 1e-9 {
		t.Fatalf("the misclosure is now %.9f m", got)
	}

	// Two rings handed out are two lists, not the same one twice.
	a, b := held.Legs(), held.Legs()
	a[0].Which = 99
	if b[0].Which == 99 {
		t.Fatalf("the same ring handed out twice came back as one list")
	}
	// And the list of loops is the caller's own too.
	all := s.All()
	all[0] = nil
	if again := s.All(); again[0] == nil {
		t.Fatalf("writing into the list of loops changed the set")
	}
}

func TestARingWalksLegsWhicheverWayTheyWereRecorded(t *testing.T) {
	// The last three legs here were shot the other way about from the way the loop
	// goes round, so the ring has to walk them backwards.
	s := find(t, `# name: Backwards Hole
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p3   p2  10.00      0.0   0.0
p4   p3  10.00     90.0   0.0
p1   p4  10.00    180.0   0.0
`)
	if s.Len() != 1 {
		t.Fatalf("%d loops, want 1", s.Len())
	}
	held := s.At(1)
	trace, ok, why := held.Trace()
	if !ok {
		t.Fatalf("the ring is not a route: %s", why)
	}
	if got := path(trace); got != "p4 -> p3 -> p2 -> p1 -> p4" {
		t.Fatalf("the ring reads %q", got)
	}
	backwards := 0
	for _, ref := range held.Legs() {
		if !ref.Forward {
			backwards++
		}
	}
	if backwards == 0 {
		t.Fatalf("none of the 4 legs is walked backwards, and three of them were shot the other way about")
	}
	// This square closes exactly, so walking it the way the legs were shot rather
	// than the way the loop goes would be the only thing that could show up.
	if got := held.Misclosure().Length(); got > 1e-9 {
		t.Fatalf("a square that closes came out %.9f m out", got)
	}
}

func TestASurveyWithNoLoopInIt(t *testing.T) {
	s := find(t, `# name: Dead End
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
`)
	if s.Len() != 0 {
		t.Fatalf("%d loops in a survey with no loop", s.Len())
	}
	if got := s.Worst(); got != nil {
		t.Fatalf("the worst loop of none is %v", got)
	}
	if ok, _ := s.Closes(0); !ok {
		t.Fatalf("no loops at all do not close")
	}
	if ok, _ := s.Rings(); !ok {
		t.Fatalf("no loops at all are not rings")
	}
	if !strings.Contains(s.Render(), "nothing in this survey checks anything else") {
		t.Fatalf("the report reads:\n%s", s.Render())
	}
}

func TestRender(t *testing.T) {
	s := find(t, square)
	for _, want := range []string{
		"loops     Square Hole",
		"count     1 independent loop(s), 0 leg(s) walked by more than one",
		"ring 1    p3 -> p4 -> p1 -> p2 -> p3",
		"unchecked 1 leg(s) lie on no loop at all",
		"worst     loop 1, 0.100 m out over 40.10 m",
	} {
		if !strings.Contains(s.Render(), want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, s.Render())
		}
	}
}

func path(trace []station.Name) string {
	parts := make([]string, 0, len(trace))
	for _, held := range trace {
		parts = append(parts, held.String())
	}
	return strings.Join(parts, " -> ")
}
