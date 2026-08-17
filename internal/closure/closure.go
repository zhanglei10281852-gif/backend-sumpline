// Package closure says how good a survey is by how well its loops close.
//
// A misclosure on its own says nothing. Three centimetres left over on a loop of
// four metres is a bad survey; three centimetres left over on a loop of six hundred
// metres is a very good one. So the figure that matters is the misclosure as a
// fraction of the length of the loop it came from, written as one part in so many,
// and it is the loop's own length that the fraction is taken against: the passage
// the tape was actually run along, not that length laid flat on a map. A pitch
// measured straight down is fifty metres of survey and nothing at all across the
// plan, and taking its error against a plan length would condemn every vertical
// cave there is.
//
// The bands below are the ones a caving club would recognise. What matters more
// than where the lines fall is that a loop past the last of them is not a poor
// survey, it is a survey with a mistake in it: a tape read to the wrong station, a
// clino read the wrong way up, a bearing written down back to front. Those are not
// improved by adjustment, they are found and re-surveyed, so they are called out
// separately.
package closure

import (
	"fmt"
	"math"
	"strings"

	"sumpline/internal/geom"
	"sumpline/internal/loop"
)

// Grade is how good one loop is.
type Grade int

// The grades, best first.
const (
	Excellent Grade = iota
	Good
	Fair
	Poor
	Suspect
)

func (g Grade) String() string {
	switch g {
	case Excellent:
		return "excellent"
	case Good:
		return "good"
	case Fair:
		return "fair"
	case Poor:
		return "poor"
	default:
		return "suspect"
	}
}

// band is the largest fraction a grade allows.
type band struct {
	Grade Grade
	Limit float64
}

// bands are the fractions the grades are drawn at: one in five hundred, one in two
// hundred, one in a hundred and one in fifty.
var bands = []band{
	{Excellent, 1.0 / 500},
	{Good, 1.0 / 200},
	{Fair, 1.0 / 100},
	{Poor, 1.0 / 50},
}

// Acceptable is the worst grade a survey may carry and still be quoted from.
const Acceptable = Fair

// GradeOf puts a misclosure against a length into a band.
func GradeOf(misclosure, length float64) Grade {
	if length <= 0 || math.IsNaN(misclosure) {
		return Suspect
	}
	if misclosure == 0 {
		return Excellent
	}
	fraction := misclosure / length
	for _, held := range bands {
		if fraction <= held.Limit {
			return held.Grade
		}
	}
	return Suspect
}

// Finding is what one loop came to.
type Finding struct {
	Number int
	Legs   int
	// Length is the passage the loop runs through and Plan the same laid flat.
	Length float64
	Plan   float64
	// Misclosure is what was left over, and Error how far that reaches.
	Misclosure geom.Point
	Error      float64
	// Horizontal and Vertical are the two parts of the misclosure, which are worth
	// separating because they come from different instruments.
	Horizontal float64
	Vertical   float64
	// OneIn is the length over the error, so a bigger number is a better loop. It
	// is positive infinity for a loop that closes exactly.
	OneIn float64
	Grade Grade
	Path  string
}

// Report is what a whole survey's loops came to.
type Report struct {
	Name     string
	Findings []Finding
	// Counts is how many loops fell into each grade.
	Counts map[Grade]int
	// Worst is the worst grade any loop carries.
	Worst Grade
	// Total is the passage all the loops between them run through, counting a leg
	// once for each loop that walks it.
	Total float64
	// Shared is how many legs more than one loop walks.
	Shared int
	// Unchecked is how many legs no loop walks at all.
	Unchecked int
}

// Sound reports whether every loop is inside the acceptable grade.
func (r Report) Sound() bool { return len(r.Findings) == 0 || r.Worst <= Acceptable }

// Suspects lists the loops that look to have a mistake in them rather than merely
// a poor survey.
func (r Report) Suspects() []Finding {
	var out []Finding
	for _, held := range r.Findings {
		if held.Grade == Suspect {
			out = append(out, held)
		}
	}
	return out
}

// Assess grades every loop of a set.
func Assess(s *loop.Set) Report {
	out := Report{
		Name:   s.Network().Survey.Name,
		Counts: make(map[Grade]int),
		Worst:  Excellent,
		Shared: s.SharedLegs(),
	}
	for which := 0; which < s.Network().LegCount(); which++ {
		if s.Shared(which) == 0 {
			out.Unchecked++
		}
	}
	for _, held := range s.All() {
		over := held.Length()
		misclosure := held.Misclosure()
		found := Finding{
			Number:     held.Number,
			Legs:       held.Size(),
			Length:     held.Length(),
			Plan:       held.PlanLength(),
			Misclosure: misclosure,
			Error:      misclosure.Length(),
			Horizontal: misclosure.Plan(),
			Vertical:   math.Abs(misclosure.Up),
			OneIn:      loop.Worth(held),
			Grade:      GradeOf(misclosure.Length(), over),
			Path:       held.Path(),
		}
		out.Findings = append(out.Findings, found)
		out.Counts[found.Grade]++
		if found.Grade > out.Worst {
			out.Worst = found.Grade
		}
		out.Total += found.Length
	}
	return out
}

// Render prints the report.
func (r Report) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "closure   %s\n", r.Name)
	fmt.Fprintf(&b, "loops     %d, running through %.2f m of passage between them\n",
		len(r.Findings), r.Total)
	if len(r.Findings) == 0 {
		fmt.Fprintf(&b, "verdict   this survey has no loop in it, so nothing in it checks anything else\n")
		return b.String()
	}
	fmt.Fprintf(&b, "loop  legs     length       plan     error      horiz       vert       1 in  grade\n")
	for _, held := range r.Findings {
		fmt.Fprintf(&b, "%-4d  %4d  %9.2f  %9.2f  %8.3f  %9.3f  %9.3f  %9s  %s\n",
			held.Number, held.Legs, held.Length, held.Plan, held.Error,
			held.Horizontal, held.Vertical, oneIn(held.OneIn), held.Grade)
	}
	for _, grade := range []Grade{Excellent, Good, Fair, Poor, Suspect} {
		if r.Counts[grade] > 0 {
			fmt.Fprintf(&b, "graded    %d loop(s) %s\n", r.Counts[grade], grade)
		}
	}
	fmt.Fprintf(&b, "shared    %d leg(s) walked by more than one loop\n", r.Shared)
	fmt.Fprintf(&b, "unchecked %d leg(s) lie on no loop at all\n", r.Unchecked)
	if suspects := r.Suspects(); len(suspects) > 0 {
		for _, held := range suspects {
			fmt.Fprintf(&b, "suspect   loop %d is %.3f m out over %.2f m, of which %.3f m is vertical: %s\n",
				held.Number, held.Error, held.Length, held.Vertical, held.Path)
		}
		fmt.Fprintf(&b, "verdict   %d loop(s) look to have a mistake in them, and adjustment will not mend a mistake\n",
			len(suspects))
		return b.String()
	}
	if r.Sound() {
		fmt.Fprintf(&b, "verdict   the worst loop is %s, which is inside %s\n", r.Worst, Acceptable)
	} else {
		fmt.Fprintf(&b, "verdict   the worst loop is %s, which is outside %s\n", r.Worst, Acceptable)
	}
	return b.String()
}

func oneIn(value float64) string {
	if math.IsInf(value, 1) {
		return "exact"
	}
	return fmt.Sprintf("%.0f", value)
}
