// Package station names the points a cave survey is hung on.
//
// A station is a spot in the cave that two legs meet at: a scratch on a rock, a
// blob of paint, a bolt. Its name carries the survey it was set out by, written
// with dots, so that two teams working two passages can both number their stations
// from one without colliding: entrance.1 and sump.1 are different stations, and
// entrance.1 in one file is the same station as ENTRANCE.1 in another.
//
// A few stations are fixed: their coordinates are known from outside the cave, by
// a theodolite traverse from a trig point or a GPS fix at the entrance. Everything
// else in the survey hangs off those, so a stretch of passage with no fixed station
// anywhere in it has no coordinates at all, only shape.
package station

import (
	"fmt"
	"sort"
	"strings"

	"sumpline/internal/geom"
)

// Name is what a station is called.
type Name string

// Clean puts a name into the form the tool compares names in: no surrounding
// space, no difference of case, and no empty parts between the dots.
func Clean(text string) (Name, error) {
	trimmed := strings.ToLower(strings.TrimSpace(text))
	if trimmed == "" {
		return "", fmt.Errorf("a station has no name")
	}
	parts := strings.Split(trimmed, ".")
	for _, part := range parts {
		if strings.TrimSpace(part) == "" {
			return "", fmt.Errorf("%s has an empty part between its dots", text)
		}
		if part != strings.TrimSpace(part) {
			return "", fmt.Errorf("%s has space around one of its parts", text)
		}
	}
	return Name(strings.Join(parts, ".")), nil
}

// Survey is the part of the name before the last dot, which is the survey the
// station was set out by. It is empty for a name with no dots in it.
func (n Name) Survey() string {
	at := strings.LastIndex(string(n), ".")
	if at < 0 {
		return ""
	}
	return string(n)[:at]
}

// Local is the part of the name after the last dot.
func (n Name) Local() string {
	at := strings.LastIndex(string(n), ".")
	if at < 0 {
		return string(n)
	}
	return string(n)[at+1:]
}

func (n Name) String() string { return string(n) }

// Fix is a station whose coordinates are known from outside the cave.
type Fix struct {
	Name Name
	At   geom.Point
	// Entrance says that this is where the cave is entered, which is what depths
	// are measured down from. A cave may be fixed at a station that is not an
	// entrance at all: a dig at the far end, a shaft head found on the surface.
	Entrance bool
	Line     int
}

func (f Fix) String() string {
	if f.Entrance {
		return fmt.Sprintf("%s at %s, the entrance", f.Name, f.At)
	}
	return fmt.Sprintf("%s at %s", f.Name, f.At)
}

// Set is the stations of a survey, in the order they were first met.
type Set struct {
	names []Name
	index map[Name]int
}

// NewSet makes an empty set.
func NewSet() *Set { return &Set{index: make(map[Name]int)} }

// Add puts a station in the set if it is not there already and answers with its
// number, counted from nought.
func (s *Set) Add(name Name) int {
	if at, ok := s.index[name]; ok {
		return at
	}
	at := len(s.names)
	s.names = append(s.names, name)
	s.index[name] = at
	return at
}

// Index answers with the number of a station and whether it is in the set at all.
func (s *Set) Index(name Name) (int, bool) {
	at, ok := s.index[name]
	return at, ok
}

// Len is how many stations the set holds.
func (s *Set) Len() int { return len(s.names) }

// At is the name of one station, counted from nought.
func (s *Set) At(index int) Name {
	if index < 0 || index >= len(s.names) {
		return ""
	}
	return s.names[index]
}

// Names lists the stations in the order they were met, in the caller's own copy.
func (s *Set) Names() []Name {
	out := make([]Name, len(s.names))
	copy(out, s.names)
	return out
}

// Sorted lists the stations in name order, in the caller's own copy.
func (s *Set) Sorted() []Name {
	out := s.Names()
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Surveys lists the surveys the stations were set out by, in name order. The
// stations with no dots in their names are gathered under the empty survey and it
// is listed as (unnamed).
func (s *Set) Surveys() []string {
	seen := make(map[string]bool)
	var out []string
	for _, name := range s.names {
		survey := name.Survey()
		if survey == "" {
			survey = Unnamed
		}
		if !seen[survey] {
			seen[survey] = true
			out = append(out, survey)
		}
	}
	sort.Strings(out)
	return out
}

// Unnamed is the survey a station with no dots in its name is put under.
const Unnamed = "(unnamed)"
