package station

import (
	"strings"
	"testing"

	"sumpline/internal/geom"
)

func TestCleanPutsANameIntoTheFormNamesAreComparedIn(t *testing.T) {
	for _, c := range []struct{ from, want string }{
		{"ent", "ent"},
		{"  ENT  ", "ent"},
		{"Entrance.1", "entrance.1"},
		{"SUMP.Far.12", "sump.far.12"},
		{"1", "1"},
	} {
		got, err := Clean(c.from)
		if err != nil {
			t.Errorf("Clean(%q): %v", c.from, err)
			continue
		}
		if string(got) != c.want {
			t.Errorf("Clean(%q)=%q, want %q", c.from, got, c.want)
		}
	}
	for _, c := range []struct{ from, want string }{
		{"", "has no name"},
		{"   ", "has no name"},
		{"a..b", "empty part between its dots"},
		{".b", "empty part between its dots"},
		{"a.", "empty part between its dots"},
		{"a. b", "space around one of its parts"},
	} {
		_, err := Clean(c.from)
		if err == nil {
			t.Errorf("Clean(%q) was accepted", c.from)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("Clean(%q): %v, want it to mention %q", c.from, err, c.want)
		}
	}
}

func TestASurveyIsThePartBeforeTheLastDot(t *testing.T) {
	for _, c := range []struct{ name, survey, local string }{
		{"ent", "", "ent"},
		{"entrance.1", "entrance", "1"},
		{"sump.far.12", "sump.far", "12"},
	} {
		held := Name(c.name)
		if got := held.Survey(); got != c.survey {
			t.Errorf("%s is from survey %q, want %q", held, got, c.survey)
		}
		if got := held.Local(); got != c.local {
			t.Errorf("%s is locally %q, want %q", held, got, c.local)
		}
		if got := held.String(); got != c.name {
			t.Errorf("%s reads %q", held, got)
		}
	}
}

func TestTheSetKeepsTheOrderNamesWereMetIn(t *testing.T) {
	s := NewSet()
	for _, name := range []string{"ent", "sump.2", "a1", "sump.2", "ent", "b1"} {
		s.Add(Name(name))
	}
	if s.Len() != 4 {
		t.Fatalf("%d stations, want 4", s.Len())
	}
	if got := join(s.Names()); got != "ent,sump.2,a1,b1" {
		t.Fatalf("in the order met=%q", got)
	}
	if got := join(s.Sorted()); got != "a1,b1,ent,sump.2" {
		t.Fatalf("sorted=%q", got)
	}
	for at, name := range s.Names() {
		if got, ok := s.Index(name); !ok || got != at {
			t.Fatalf("%s is at %d and says %d (%v)", name, at, got, ok)
		}
		if got := s.At(at); got != name {
			t.Fatalf("station %d is %s and says %s", at, name, got)
		}
	}
	if _, ok := s.Index("nosuch"); ok {
		t.Fatalf("a station that was never met is in the set")
	}
	if got := s.At(-1); got != "" {
		t.Fatalf("station -1 is %q", got)
	}
	if got := s.At(99); got != "" {
		t.Fatalf("station 99 is %q", got)
	}
	// Adding a station that is there already gives back where it already is.
	if got := s.Add("ent"); got != 0 {
		t.Fatalf("adding ent again put it at %d", got)
	}
	// What is handed out belongs to the caller.
	names := s.Names()
	names[0] = "rewritten"
	if again := s.Names(); again[0] != "ent" {
		t.Fatalf("writing into the names changed the set")
	}
	sorted := s.Sorted()
	sorted[0] = "rewritten"
	if again := s.Sorted(); again[0] != "a1" {
		t.Fatalf("writing into the sorted names changed the set")
	}
}

func TestSurveysGathersTheStationsByPrefix(t *testing.T) {
	s := NewSet()
	for _, name := range []string{"ent", "entrance.1", "entrance.2", "sump.far.1", "sump.near.1", "a1"} {
		s.Add(Name(name))
	}
	if got := strings.Join(s.Surveys(), ","); got != "(unnamed),entrance,sump.far,sump.near" {
		t.Fatalf("surveys=%q", got)
	}
	if Unnamed != "(unnamed)" {
		t.Fatalf("the unnamed survey reads %q", Unnamed)
	}
}

func TestAFixSaysWhereItIsAndWhetherItIsAWayIn(t *testing.T) {
	held := Fix{Name: "ent", At: geom.Point{East: 1.5, North: -2.25, Up: 305}, Entrance: true}
	if got := held.String(); got != "ent at (1.500, -2.250, 305.000), the entrance" {
		t.Fatalf("the fix reads %q", got)
	}
	// A cave may be fixed at a station that is no way in at all.
	rise := Fix{Name: "rise", At: geom.Point{Up: 148}}
	if got := rise.String(); got != "rise at (0.000, 0.000, 148.000)" {
		t.Fatalf("the fix reads %q", got)
	}
	if rise.Entrance {
		t.Fatalf("a fix is not an entrance unless it says so")
	}
}

func join(names []Name) string {
	parts := make([]string, 0, len(names))
	for _, held := range names {
		parts = append(parts, held.String())
	}
	return strings.Join(parts, ",")
}
