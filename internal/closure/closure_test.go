package closure

import (
	"math"
	"strings"
	"testing"

	"sumpline/internal/dataset"
	"sumpline/internal/leg"
	"sumpline/internal/loop"
	"sumpline/internal/network"
)

func grade(t *testing.T, name string) Report {
	t.Helper()
	held := dataset.Of(name)
	if held == nil {
		t.Fatalf("there is no survey called %s", name)
	}
	s, err := leg.ParseString(held.Name, held.Data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	n, err := network.Build(s)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return Assess(loop.Find(n))
}

func TestTheGradesAreDrawnWhereTheySayTheyAre(t *testing.T) {
	// One in five hundred, one in two hundred, one in a hundred, one in fifty.
	for _, c := range []struct {
		misclosure, length float64
		want               Grade
	}{
		{0, 100, Excellent},
		{0.2, 100, Excellent},
		{0.2000001, 100, Good},
		{0.5, 100, Good},
		{0.5000001, 100, Fair},
		{1.0, 100, Fair},
		{1.0000001, 100, Poor},
		{2.0, 100, Poor},
		{2.0000001, 100, Suspect},
		{50, 100, Suspect},
		{0.02, 10, Excellent},
		{0.03, 10, Good},
		{2, 1000, Excellent},
	} {
		if got := GradeOf(c.misclosure, c.length); got != c.want {
			t.Errorf("%g m out over %g m is %s, want %s", c.misclosure, c.length, got, c.want)
		}
	}
	// A loop with no length to it cannot be graded at all.
	if got := GradeOf(0.1, 0); got != Suspect {
		t.Fatalf("a loop of no length is %s", got)
	}
	if got := GradeOf(math.NaN(), 100); got != Suspect {
		t.Fatalf("a misclosure that is not a number is %s", got)
	}
	// The grades read the way a report reads them, and they run best to worst.
	for _, c := range []struct {
		grade Grade
		want  string
	}{
		{Excellent, "excellent"}, {Good, "good"}, {Fair, "fair"},
		{Poor, "poor"}, {Suspect, "suspect"},
	} {
		if got := c.grade.String(); got != c.want {
			t.Errorf("grade %d reads %q, want %q", c.grade, got, c.want)
		}
	}
	if !(Excellent < Good && Good < Fair && Fair < Poor && Poor < Suspect) {
		t.Fatalf("the grades are not in order")
	}
	if Acceptable != Fair {
		t.Fatalf("the acceptable grade is %s", Acceptable)
	}
}

// TestTheErrorIsTakenAgainstTheLengthOfThePassage covers what a misclosure is
// measured against. A loop with a thirty-five metre shaft in it runs through
// ninety-four metres of passage and only thirty-four metres of plan, because a pitch
// is all height and no ground. The error belongs against the passage: that is the
// tape the surveyor ran out and the readings that could go wrong.
func TestTheErrorIsTakenAgainstTheLengthOfThePassage(t *testing.T) {
	r := grade(t, "swallet")
	if len(r.Findings) != 2 {
		t.Fatalf("%d loops, want 2", len(r.Findings))
	}
	// The oxbow loop, which is ordinary passage.
	first := r.Findings[0]
	if first.Number != 1 || first.Legs != 5 {
		t.Fatalf("loop 1 is %+v", first)
	}
	if math.Abs(first.Length-68.63) > 0.01 || math.Abs(first.Plan-49.85) > 0.01 {
		t.Fatalf("loop 1 runs through %.2f m of passage and %.2f m of plan", first.Length, first.Plan)
	}
	if math.Abs(first.Error-0.287) > 0.001 {
		t.Fatalf("loop 1 is %.3f m out", first.Error)
	}
	if math.Abs(first.OneIn-239) > 1 {
		t.Fatalf("loop 1 is one in %.0f, want 239", first.OneIn)
	}
	if first.Grade != Good {
		t.Fatalf("loop 1 is %s", first.Grade)
	}

	// The shaft loop, which is two thirds pitch. It is as good a loop as the first
	// one, and it is only good against the passage it runs through: against its plan
	// length the same error would read one in 87 and put it two bands lower.
	second := r.Findings[1]
	if math.Abs(second.Length-94.53) > 0.01 || math.Abs(second.Plan-33.98) > 0.01 {
		t.Fatalf("loop 2 runs through %.2f m of passage and %.2f m of plan", second.Length, second.Plan)
	}
	if second.Length < 2.5*second.Plan {
		t.Fatalf("loop 2 is %.2f m of passage over %.2f m of plan, which is not the shaft loop",
			second.Length, second.Plan)
	}
	if math.Abs(second.Error-0.389) > 0.001 {
		t.Fatalf("loop 2 is %.3f m out", second.Error)
	}
	if math.Abs(second.OneIn-243) > 1 {
		t.Fatalf("loop 2 is one in %.0f, want 243", second.OneIn)
	}
	if second.Grade != Good {
		t.Fatalf("loop 2 is %s, and it is a good loop with a big pitch in it", second.Grade)
	}
	// Which is to say: the two loops are as good as each other, and they would not
	// be if the error were taken against the plan.
	if second.Grade != first.Grade {
		t.Fatalf("loop 1 is %s and loop 2 is %s", first.Grade, second.Grade)
	}
	if GradeOf(second.Error, second.Plan) == second.Grade {
		t.Fatalf("this loop is not steep enough for the test to mean anything")
	}

	if math.Abs(r.Total-163.16) > 0.01 {
		t.Fatalf("the loops run through %.2f m between them", r.Total)
	}
	if r.Worst != Good || !r.Sound() {
		t.Fatalf("the worst loop is %s, sound=%v", r.Worst, r.Sound())
	}
	if r.Counts[Good] != 2 {
		t.Fatalf("the grades came out %v", r.Counts)
	}
	if r.Shared != 0 {
		t.Fatalf("%d legs walked by more than one loop", r.Shared)
	}
	if r.Unchecked != 5 {
		t.Fatalf("%d legs lie on no loop, want 5", r.Unchecked)
	}
	if len(r.Suspects()) != 0 {
		t.Fatalf("%d suspect loops", len(r.Suspects()))
	}
	for _, want := range []string{
		"closure   Great Swallet",
		"loops     2, running through 163.16 m of passage between them",
		"graded    2 loop(s) good",
		"shared    0 leg(s) walked by more than one loop",
		"unchecked 5 leg(s) lie on no loop at all",
		"verdict   the worst loop is good, which is inside fair",
	} {
		if !strings.Contains(r.Render(), want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, r.Render())
		}
	}
}

func TestALoopWithAMistakeInItIsCalledOut(t *testing.T) {
	r := grade(t, "swallet-blunder")
	suspects := r.Suspects()
	if len(suspects) != 1 {
		t.Fatalf("%d suspect loops, want 1", len(suspects))
	}
	held := suspects[0]
	if held.Number != 1 {
		t.Fatalf("the suspect loop is %d", held.Number)
	}
	if math.Abs(held.Error-18.038) > 0.001 {
		t.Fatalf("the suspect loop is %.3f m out", held.Error)
	}
	// Almost all of it is vertical, which is what one clinometer reading written down
	// the wrong way up looks like from outside.
	if held.Vertical < 0.99*held.Error {
		t.Fatalf("%.3f m of the %.3f m is vertical", held.Vertical, held.Error)
	}
	if held.Horizontal > 0.3 {
		t.Fatalf("%.3f m of it is horizontal", held.Horizontal)
	}
	if held.Grade != Suspect {
		t.Fatalf("a loop one in %.0f is %s", held.OneIn, held.Grade)
	}
	if r.Sound() {
		t.Fatalf("a survey with a mistake in it was called sound")
	}
	for _, want := range []string{
		"suspect   loop 1 is 18.038 m out over 68.63 m, of which 18.036 m is vertical",
		"verdict   1 loop(s) look to have a mistake in them, and adjustment will not mend a mistake",
	} {
		if !strings.Contains(r.Render(), want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, r.Render())
		}
	}
	// The other loop of the same survey is untouched by it.
	if r.Findings[1].Grade != Excellent && r.Findings[1].Grade != Good {
		t.Fatalf("the second loop is %s", r.Findings[1].Grade)
	}
}

func TestASurveyWithNoLoopInIt(t *testing.T) {
	s, err := leg.ParseString("dead.dat", `# name: Dead End
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	n, err := network.Build(s)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	r := Assess(loop.Find(n))
	if len(r.Findings) != 0 {
		t.Fatalf("%d loops", len(r.Findings))
	}
	// Nothing checks anything, so there is nothing to be outside a grade.
	if !r.Sound() {
		t.Fatalf("a survey with no loops was called unsound")
	}
	if r.Unchecked != 2 {
		t.Fatalf("%d legs lie on no loop, want 2", r.Unchecked)
	}
	if !strings.Contains(r.Render(), "this survey has no loop in it, so nothing in it checks anything else") {
		t.Fatalf("the report reads:\n%s", r.Render())
	}
}

func TestALoopThatClosesExactlyReadsAsExact(t *testing.T) {
	s, err := leg.ParseString("shut.dat", `# name: Shut Square
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
p3   p4  10.00    270.0   0.0
p4   p1  10.00      0.0   0.0
`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	n, err := network.Build(s)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	r := Assess(loop.Find(n))
	if len(r.Findings) != 1 {
		t.Fatalf("%d loops", len(r.Findings))
	}
	if r.Findings[0].Error > 1e-9 {
		t.Fatalf("a square that closes is %g m out", r.Findings[0].Error)
	}
	if !math.IsInf(r.Findings[0].OneIn, 1) {
		t.Fatalf("a loop that closes exactly is one in %g", r.Findings[0].OneIn)
	}
	if r.Findings[0].Grade != Excellent {
		t.Fatalf("a loop that closes exactly is %s", r.Findings[0].Grade)
	}
	if !strings.Contains(r.Render(), "exact") {
		t.Fatalf("the report reads:\n%s", r.Render())
	}
}
