package leg

import (
	"math"
	"strings"
	"testing"

	"sumpline/internal/geom"
)

const hole = `# name: Test Hole
# about: a made-up cave for the tests
# declination: -2.00
# tape: 0.030
# fix: ent 100.00 200.00 300.00 entrance
from  to    tape  compass  clino
ent   a1     9.97     90.0    0.0
a1    a2    14.97    180.0  -30.0
a2    b1    19.97        -  -90.0
b1    ent   19.97    300.0  +10.0
`

func read(t *testing.T, text string) *Survey {
	t.Helper()
	held, err := ParseString("hole.dat", text)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return held
}

func TestParseReadsTheLegsAndTheCorrections(t *testing.T) {
	s := read(t, hole)
	if s.Name != "Test Hole" || s.About != "a made-up cave for the tests" {
		t.Fatalf("name=%q about=%q", s.Name, s.About)
	}
	if s.Source != "hole.dat" {
		t.Fatalf("source=%q", s.Source)
	}
	if s.Declination != -2 || s.TapeCorrection != 0.03 {
		t.Fatalf("declination=%g tape=%g", s.Declination, s.TapeCorrection)
	}
	if s.Len() != 4 {
		t.Fatalf("%d legs, want 4", s.Len())
	}
	if got := s.Stations().Len(); got != 4 {
		t.Fatalf("%d stations, want 4", got)
	}
	if got := strings.Join(names(s), ","); got != "ent,a1,a2,b1" {
		t.Fatalf("stations in the order met=%q", got)
	}
	first := s.Legs()[0]
	if first.From != "ent" || first.To != "a1" || first.Tape != 9.97 ||
		first.Compass != 90 || first.Clino != 0 || first.Plumbed || first.Line != 7 {
		t.Fatalf("the first leg is %+v", first)
	}
	if first.FromIndex != 0 || first.ToIndex != 1 {
		t.Fatalf("the first leg runs from station %d to station %d", first.FromIndex, first.ToIndex)
	}
	if got, ok := first.Other(0); !ok || got != 1 {
		t.Fatalf("the far end of the first leg from ent is %d (%v)", got, ok)
	}
	if got, ok := first.Other(1); !ok || got != 0 {
		t.Fatalf("the far end of the first leg from a1 is %d (%v)", got, ok)
	}
	if _, ok := first.Other(3); ok {
		t.Fatalf("the first leg claims to touch b1")
	}
	if got := first.String(); got != "ent to a1,   9.97 m  90.0  +0.0" {
		t.Fatalf("the first leg reads %q", got)
	}
	// A leg counted from one, and nothing outside the run.
	if got, err := s.At(4); err != nil || got.From != "b1" {
		t.Fatalf("leg 4 is %+v (%v)", got, err)
	}
	for _, number := range []int{0, -1, 5} {
		if _, err := s.At(number); err == nil {
			t.Errorf("leg %d came back as something", number)
		}
	}
	// What is handed out belongs to the caller.
	legs := s.Legs()
	legs[0].Tape = 0
	if again := s.Legs(); again[0].Tape != 9.97 {
		t.Fatalf("writing into the legs changed the survey")
	}
	fixes := s.Fixes()
	fixes[0].Name = "rewritten"
	if again := s.Fixes(); again[0].Name != "ent" {
		t.Fatalf("writing into the fixes changed the survey")
	}
}

func TestTheCorrectionsAreAppliedToEveryLeg(t *testing.T) {
	s := read(t, hole)
	// The tape correction goes on every length, so the corrected lengths are round
	// numbers even though the readings are not.
	if got := s.TotalTape(); math.Abs(got-65.0) > 1e-9 {
		t.Fatalf("total tape=%.6f m, want 65", got)
	}
	// The declination goes on every bearing. Ninety degrees magnetic with two
	// degrees west of declination is eighty-eight degrees true.
	first, err := s.Displacement(s.Legs()[0])
	if err != nil {
		t.Fatalf("Displacement: %v", err)
	}
	if got := first.Length(); math.Abs(got-10) > 1e-9 {
		t.Fatalf("the first leg is %.9f m long, want 10", got)
	}
	if got := first.Bearing(); math.Abs(got-88) > 1e-9 {
		t.Fatalf("the first leg bears %.9f, want 88", got)
	}
	if got := first.Clino(); math.Abs(got) > 1e-9 {
		t.Fatalf("the first leg rises %.9f degrees", got)
	}
	// A leg at thirty degrees down loses half its length in height.
	second, err := s.Displacement(s.Legs()[1])
	if err != nil {
		t.Fatalf("Displacement: %v", err)
	}
	if got := second.Up; math.Abs(got+7.5) > 1e-9 {
		t.Fatalf("the second leg drops %.9f m, want 7.5", -got)
	}
	if got := second.Bearing(); math.Abs(got-178) > 1e-9 {
		t.Fatalf("the second leg bears %.9f, want 178", got)
	}
	// A plumbed leg goes straight down and nowhere else, and the declination has
	// nothing to work on.
	third, err := s.Displacement(s.Legs()[2])
	if err != nil {
		t.Fatalf("Displacement: %v", err)
	}
	if third.East != 0 || third.North != 0 || third.Up != -20 {
		t.Fatalf("the plumbed leg came to %s", third)
	}
	if s.Plumbed() != 1 {
		t.Fatalf("%d plumbed legs, want 1", s.Plumbed())
	}
	// A tape correction that takes a leg below nothing is refused when it is used.
	short := read(t, `# tape: -5.0
# fix: ent 0 0 0 entrance
from to tape compass clino
ent  a1   4.0   90.0   0.0
`)
	if _, err := short.Displacement(short.Legs()[0]); err == nil ||
		!strings.Contains(err.Error(), "which leaves") {
		t.Fatalf("a leg shorter than the tape correction gave %v", err)
	}
}

func TestTheFixesAndTheEntrance(t *testing.T) {
	s := read(t, hole)
	if got := len(s.Fixes()); got != 1 {
		t.Fatalf("%d fixes", got)
	}
	held := s.Fix("ent")
	if held == nil {
		t.Fatalf("ent is not fixed")
	}
	if held.At != (geom.Point{East: 100, North: 200, Up: 300}) || !held.Entrance {
		t.Fatalf("the fix is %+v", held)
	}
	if s.Fix("a1") != nil {
		t.Fatalf("a1 is fixed")
	}
	if !s.HasEntrance() {
		t.Fatalf("this survey names an entrance")
	}
	if got := s.Entrance(); got == nil || got.Name != "ent" {
		t.Fatalf("the entrance is %v", got)
	}
	// A survey fixed at a station that is no way in names no entrance, and says so.
	rise := read(t, `# name: Wet Rising
# fix: rise 0 0 148
from to tape compass clino
rise r1  10.00   300.0  +5.0
r1   r2  10.00   310.0  +5.0
`)
	if rise.HasEntrance() {
		t.Fatalf("this survey names no entrance")
	}
	if rise.Entrance() != nil {
		t.Fatalf("the entrance of a survey with none is %v", rise.Entrance())
	}
	if rise.Fix("rise") == nil {
		t.Fatalf("rise is fixed all the same")
	}
	if !strings.Contains(rise.Summary(), "entrance  none named, so there is nothing to measure a depth down from") {
		t.Fatalf("the summary reads:\n%s", rise.Summary())
	}
}

func TestSummary(t *testing.T) {
	s := read(t, hole)
	for _, want := range []string{
		"survey    Test Hole",
		"about     a made-up cave for the tests",
		"legs      4 over 4 station(s)",
		"surveys   (unnamed)",
		"tape      65.00 m of passage, tape correction +0.030 m",
		"magnetic  declination -2.00 degrees, added to every bearing",
		"plumbed   1 leg(s) measured with no bearing",
		"fixed     1 station(s)",
		"ent at (100.000, 200.000, 300.000), the entrance",
	} {
		if !strings.Contains(s.Summary(), want) {
			t.Fatalf("the summary says nothing about %q:\n%s", want, s.Summary())
		}
	}
	if strings.Contains(s.Summary(), "none named") {
		t.Fatalf("this survey names an entrance:\n%s", s.Summary())
	}
}

func TestParseRefusesWhatItCannotUse(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{"no heading", "# name: nothing\n", "no column heading"},
		{"no legs", "from to tape compass clino\n", "holds no legs"},
		{"a column missing", "from to tape compass\nent a1 10 90\n", "has no clino column"},
		{"a column twice", "from to to tape compass clino\na b c 10 90 0\n", "appears twice"},
		{"a short row", "from to tape compass clino\nent a1 10 90\n", "4 fields for 5 columns"},
		{"a leg to itself", "from to tape compass clino\nent ENT 10 90 0\n",
			"a leg between one station and itself measures nothing"},
		{"a tape that is not a number", "from to tape compass clino\nent a1 long 90 0\n",
			"the tape reads"},
		{"a negative tape", "from to tape compass clino\nent a1 -10 90 0\n",
			"a leg has no negative length"},
		{"a tape past belief", "from to tape compass clino\nent a1 500 90 0\n",
			"past the 200 m this tool believes"},
		{"a clino past vertical", "from to tape compass clino\nent a1 10 90 95\n",
			"it runs from -90 to +90"},
		{"a bearing off the compass", "from to tape compass clino\nent a1 10 400 0\n",
			"a bearing runs from 0 to 360"},
		{"no bearing on a leg that is not plumbed", "from to tape compass clino\nent a1 10 - -45\n",
			"only when it is plumbed straight up or straight down"},
		{"a leg twice", "from to tape compass clino\nent a1 10 90 0\na1 ent 10 270 0\n",
			"is already given on line"},
		{"a station with no name", "from to tape compass clino\nent . 10 90 0\n",
			"empty part between its dots"},
		{"a declination past belief", "# declination: 90\nfrom to tape compass clino\nent a1 10 90 0\n",
			"not one this tool believes"},
		{"a declination that is not a number", "# declination: east\nfrom to tape compass clino\nent a1 10 90 0\n",
			"which is not a number"},
		{"a fix with too few numbers", "# fix: ent 0 0\nfrom to tape compass clino\nent a1 10 90 0\n",
			"it wants a station, an easting, a northing and a height"},
		{"a fix with a word that is not entrance", "# fix: ent 0 0 0 exit\nfrom to tape compass clino\nent a1 10 90 0\n",
			"the only word it may end with is entrance"},
		{"a fix on nothing", "# fix: ent 0 0 high\nfrom to tape compass clino\nent a1 10 90 0\n",
			"where it wants a number"},
		{"a station fixed twice", "# fix: ent 0 0 0\n# fix: ENT 1 1 1\nfrom to tape compass clino\nent a1 10 90 0\n",
			"is already fixed on line"},
		{"a fix on a station no leg touches", "# fix: nosuch 0 0 0\nfrom to tape compass clino\nent a1 10 90 0\n",
			"is fixed and no leg touches it"},
	}
	for _, c := range cases {
		_, err := ParseString("broken.dat", c.text)
		if err == nil {
			t.Errorf("%s: no error", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want it to mention %q", c.name, err, c.want)
		}
	}
}

func TestABearingOfThreeHundredAndSixtyIsNorth(t *testing.T) {
	s := read(t, `# fix: ent 0 0 0 entrance
from to tape compass clino
ent  a1  10.00   360.0   0.0
`)
	if got := s.Legs()[0].Compass; got != 0 {
		t.Fatalf("a bearing of 360 reads %g", got)
	}
	// And a leg at ninety degrees of inclination is plumbed whether or not a bearing
	// was written down beside it.
	plumb := read(t, `# fix: ent 0 0 0 entrance
from to tape compass clino
ent  a1  10.00   123.0 -90.0
`)
	if !plumb.Legs()[0].Plumbed {
		t.Fatalf("a leg straight down is not plumbed")
	}
	point, err := plumb.Displacement(plumb.Legs()[0])
	if err != nil {
		t.Fatalf("Displacement: %v", err)
	}
	if point.Plan() != 0 {
		t.Fatalf("a leg straight down covers %g m of ground", point.Plan())
	}
}

func names(s *Survey) []string {
	out := make([]string, 0, s.Stations().Len())
	for _, held := range s.Stations().Names() {
		out = append(out, held.String())
	}
	return out
}
