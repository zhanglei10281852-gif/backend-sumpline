// Package leg reads the legs of a cave survey.
//
// A leg is one shot between two stations: the tape length between them, the
// compass bearing along it and the inclination read off a clinometer. That is what
// comes back from a trip on a sheet of waterproof paper, and it is all a survey is.
//
// Two corrections belong to the survey as a whole rather than to any one leg. The
// first is magnetic declination: a compass reads from magnetic north and the survey
// is drawn from true north, so the declination of the place and the year has to be
// added to every bearing. East is positive, and it is added, not taken off. The
// second is the tape correction, which is what the tape reads with nothing on it,
// and is added to every length.
//
// A leg straight up or straight down is measured with no bearing at all, because
// there is nothing to point a compass along. Those legs are written with a dash in
// the compass column and are marked plumbed.
package leg

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"sumpline/internal/geom"
	"sumpline/internal/station"
)

// MaxTape is the longest single leg this tool will believe, in metres. A tape is
// thirty metres and a long shot down a big chamber is read in stages.
const MaxTape = 200.0

// MaxDeclination is the largest declination this tool will believe, in degrees.
const MaxDeclination = 45.0

// Leg is one shot between two stations.
type Leg struct {
	From station.Name
	To   station.Name
	// FromIndex and ToIndex are the numbers of the two stations in the survey's
	// station set.
	FromIndex int
	ToIndex   int

	// Tape is the length along the leg in metres, as read.
	Tape float64
	// Compass is the bearing in degrees clockwise from magnetic north, as read. It
	// means nothing on a plumbed leg.
	Compass float64
	// Clino is the inclination in degrees, positive upwards, as read.
	Clino float64
	// Plumbed says the leg was measured straight up or straight down with no
	// bearing.
	Plumbed bool

	Line int
}

// Other answers with the station at the far end of the leg from the one given,
// and whether the leg touches that station at all.
func (l Leg) Other(index int) (int, bool) {
	switch index {
	case l.FromIndex:
		return l.ToIndex, true
	case l.ToIndex:
		return l.FromIndex, true
	default:
		return 0, false
	}
}

func (l Leg) String() string {
	compass := fmt.Sprintf("%5.1f", l.Compass)
	if l.Plumbed {
		compass = "    -"
	}
	return fmt.Sprintf("%s to %s, %6.2f m %s %+5.1f", l.From, l.To, l.Tape, compass, l.Clino)
}

// Survey is a whole set of legs with the corrections and the fixed stations that
// go with them.
type Survey struct {
	Source string
	Name   string
	About  string

	// Declination is added to every bearing to turn magnetic into true. East is
	// positive.
	Declination float64
	// TapeCorrection is added to every tape length.
	TapeCorrection float64

	legs     []Leg
	stations *station.Set
	fixes    []station.Fix
}

// Len is how many legs the survey holds.
func (s *Survey) Len() int { return len(s.legs) }

// Legs lists them in the order they were read, in the caller's own copy.
func (s *Survey) Legs() []Leg {
	out := make([]Leg, len(s.legs))
	copy(out, s.legs)
	return out
}

// At is one leg, counted from one.
func (s *Survey) At(number int) (Leg, error) {
	if number < 1 || number > len(s.legs) {
		return Leg{}, fmt.Errorf("there is no leg %d in a survey of %d", number, len(s.legs))
	}
	return s.legs[number-1], nil
}

// Stations is the set of stations the legs touch.
func (s *Survey) Stations() *station.Set { return s.stations }

// Fixes lists the fixed stations in the order the file gave them, in the caller's
// own copy.
func (s *Survey) Fixes() []station.Fix {
	out := make([]station.Fix, len(s.fixes))
	copy(out, s.fixes)
	return out
}

// Fix answers with the fixed station of that name, or nil when the station is not
// fixed.
func (s *Survey) Fix(name station.Name) *station.Fix {
	for at := range s.fixes {
		if s.fixes[at].Name == name {
			return &s.fixes[at]
		}
	}
	return nil
}

// Entrance answers with the fixed station the cave is entered at, or nil when the
// survey names none. A survey may perfectly well be fixed without naming an
// entrance: a cave surveyed upstream from a resurgence is fixed at the rising, a
// dig is fixed at the dig, and neither is a way in.
func (s *Survey) Entrance() *station.Fix {
	for at := range s.fixes {
		if s.fixes[at].Entrance {
			return &s.fixes[at]
		}
	}
	return nil
}

// HasEntrance reports whether the survey names an entrance.
func (s *Survey) HasEntrance() bool { return s.Entrance() != nil }

// Displacement turns one leg into an offset, with the survey's declination and
// tape correction applied.
func (s *Survey) Displacement(l Leg) (geom.Point, error) {
	tape := l.Tape + s.TapeCorrection
	if tape < 0 {
		return geom.Point{}, fmt.Errorf("%s line %d: %s to %s reads %.2f m and the tape correction is %+.2f m, which leaves %.2f m",
			s.Source, l.Line, l.From, l.To, l.Tape, s.TapeCorrection, tape)
	}
	if l.Plumbed {
		return geom.Plumb(tape, l.Clino > 0), nil
	}
	return geom.Polar(tape, geom.Normalise(l.Compass+s.Declination), l.Clino), nil
}

// TotalTape is the sum of the corrected tape lengths, which is what a cave is said
// to be long.
func (s *Survey) TotalTape() float64 {
	total := 0.0
	for _, held := range s.legs {
		total += held.Tape + s.TapeCorrection
	}
	return total
}

// Summary prints what the survey holds.
func (s *Survey) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "survey    %s\n", s.Name)
	if s.About != "" {
		fmt.Fprintf(&b, "about     %s\n", s.About)
	}
	fmt.Fprintf(&b, "source    %s\n", s.Source)
	fmt.Fprintf(&b, "legs      %d over %d station(s)\n", s.Len(), s.stations.Len())
	fmt.Fprintf(&b, "surveys   %s\n", strings.Join(s.stations.Surveys(), ", "))
	fmt.Fprintf(&b, "tape      %.2f m of passage, tape correction %+.3f m\n",
		s.TotalTape(), s.TapeCorrection)
	fmt.Fprintf(&b, "magnetic  declination %+.2f degrees, added to every bearing\n", s.Declination)
	fmt.Fprintf(&b, "plumbed   %d leg(s) measured with no bearing\n", s.Plumbed())
	fmt.Fprintf(&b, "fixed     %d station(s)\n", len(s.fixes))
	for _, held := range s.fixes {
		fmt.Fprintf(&b, "          %s\n", held)
	}
	if !s.HasEntrance() {
		fmt.Fprintf(&b, "entrance  none named, so there is nothing to measure a depth down from\n")
	}
	return b.String()
}

// Plumbed is how many legs were measured with no bearing.
func (s *Survey) Plumbed() int {
	n := 0
	for _, held := range s.legs {
		if held.Plumbed {
			n++
		}
	}
	return n
}

// Parse reads a survey. Lines beginning with a hash carry the corrections and the
// fixed stations; the first line that does not is the column heading.
func Parse(source string, r io.Reader) (*Survey, error) {
	s := &Survey{Source: source, stations: station.NewSet()}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	line := 0
	var columns []string
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		if strings.HasPrefix(text, "#") {
			if err := s.header(line, strings.TrimSpace(strings.TrimPrefix(text, "#"))); err != nil {
				return nil, err
			}
			continue
		}
		fields := strings.Fields(text)
		if columns == nil {
			var err error
			if columns, err = s.heading(line, fields); err != nil {
				return nil, err
			}
			continue
		}
		if err := s.row(line, columns, fields); err != nil {
			return nil, err
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %v", source, err)
	}
	if columns == nil {
		return nil, fmt.Errorf("%s: the file has no column heading", source)
	}
	if s.Name == "" {
		s.Name = source
	}
	if len(s.legs) == 0 {
		return nil, fmt.Errorf("%s: the file holds no legs", source)
	}
	if math.Abs(s.Declination) > MaxDeclination {
		return nil, fmt.Errorf("%s: a declination of %g degrees is not one this tool believes",
			source, s.Declination)
	}
	for _, held := range s.fixes {
		if _, ok := s.stations.Index(held.Name); !ok {
			return nil, fmt.Errorf("%s line %d: %s is fixed and no leg touches it",
				source, held.Line, held.Name)
		}
	}
	return s, nil
}

// ParseString reads a survey held in a string.
func ParseString(source, text string) (*Survey, error) {
	return Parse(source, strings.NewReader(text))
}

func (s *Survey) header(line int, text string) error {
	cut := strings.Index(text, ":")
	if cut < 0 {
		return nil
	}
	key := strings.ToLower(strings.TrimSpace(text[:cut]))
	value := strings.TrimSpace(text[cut+1:])
	switch key {
	case "name":
		s.Name = value
	case "about":
		s.About = value
	case "declination":
		return s.readFloat(line, key, value, &s.Declination)
	case "tape":
		return s.readFloat(line, key, value, &s.TapeCorrection)
	case "fix":
		return s.readFix(line, value)
	}
	return nil
}

func (s *Survey) readFloat(line int, key, value string, into *float64) error {
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fmt.Errorf("%s line %d: %s reads %q, which is not a number", s.Source, line, key, value)
	}
	if math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return fmt.Errorf("%s line %d: %s reads %q", s.Source, line, key, value)
	}
	*into = parsed
	return nil
}

func (s *Survey) readFix(line int, value string) error {
	fields := strings.Fields(value)
	if len(fields) != 4 && len(fields) != 5 {
		return fmt.Errorf("%s line %d: a fix reads %q; it wants a station, an easting, a northing and a height, and may then say entrance",
			s.Source, line, value)
	}
	name, err := station.Clean(fields[0])
	if err != nil {
		return fmt.Errorf("%s line %d: %v", s.Source, line, err)
	}
	numbers := make([]float64, 3)
	for at := range numbers {
		parsed, err := strconv.ParseFloat(fields[at+1], 64)
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			return fmt.Errorf("%s line %d: the fix on %s reads %q where it wants a number",
				s.Source, line, name, fields[at+1])
		}
		numbers[at] = parsed
	}
	entrance := false
	if len(fields) == 5 {
		if strings.ToLower(fields[4]) != "entrance" {
			return fmt.Errorf("%s line %d: the fix on %s ends with %q, and the only word it may end with is entrance",
				s.Source, line, name, fields[4])
		}
		entrance = true
	}
	for _, other := range s.fixes {
		if other.Name == name {
			return fmt.Errorf("%s line %d: %s is already fixed on line %d",
				s.Source, line, name, other.Line)
		}
	}
	s.fixes = append(s.fixes, station.Fix{
		Name:     name,
		At:       geom.Point{East: numbers[0], North: numbers[1], Up: numbers[2]},
		Entrance: entrance,
		Line:     line,
	})
	return nil
}

func (s *Survey) heading(line int, columns []string) ([]string, error) {
	want := []string{"from", "to", "tape", "compass", "clino"}
	seen := make(map[string]bool, len(columns))
	out := make([]string, 0, len(columns))
	for _, name := range columns {
		lowered := strings.ToLower(name)
		if seen[lowered] {
			return nil, fmt.Errorf("%s line %d: column %s appears twice", s.Source, line, name)
		}
		seen[lowered] = true
		out = append(out, lowered)
	}
	for _, name := range want {
		if !seen[name] {
			return nil, fmt.Errorf("%s line %d: the heading has no %s column; it needs %s",
				s.Source, line, name, strings.Join(want, ", "))
		}
	}
	return out, nil
}

// Absent is what stands in the compass column of a plumbed leg.
const Absent = "-"

func (s *Survey) row(line int, columns, fields []string) error {
	if len(fields) != len(columns) {
		return fmt.Errorf("%s line %d: %d fields for %d columns", s.Source, line, len(fields), len(columns))
	}
	values := make(map[string]string, len(columns))
	for at, name := range columns {
		values[name] = fields[at]
	}
	from, err := station.Clean(values["from"])
	if err != nil {
		return fmt.Errorf("%s line %d: %v", s.Source, line, err)
	}
	to, err := station.Clean(values["to"])
	if err != nil {
		return fmt.Errorf("%s line %d: %v", s.Source, line, err)
	}
	if from == to {
		return fmt.Errorf("%s line %d: a leg runs from %s to %s, and a leg between one station and itself measures nothing",
			s.Source, line, from, to)
	}
	held := Leg{From: from, To: to, Line: line}

	tape, err := strconv.ParseFloat(values["tape"], 64)
	if err != nil || math.IsNaN(tape) || math.IsInf(tape, 0) {
		return fmt.Errorf("%s line %d: the tape reads %q, which is not a number",
			s.Source, line, values["tape"])
	}
	switch {
	case tape < 0:
		return fmt.Errorf("%s line %d: the tape reads %g m; a leg has no negative length",
			s.Source, line, tape)
	case tape > MaxTape:
		return fmt.Errorf("%s line %d: the tape reads %g m, past the %g m this tool believes in one leg",
			s.Source, line, tape, MaxTape)
	}
	held.Tape = tape

	clino, err := strconv.ParseFloat(values["clino"], 64)
	if err != nil || math.IsNaN(clino) || math.IsInf(clino, 0) {
		return fmt.Errorf("%s line %d: the clino reads %q, which is not a number",
			s.Source, line, values["clino"])
	}
	if clino < -90 || clino > 90 {
		return fmt.Errorf("%s line %d: the clino reads %g degrees, and it runs from -90 to +90",
			s.Source, line, clino)
	}
	held.Clino = clino

	if values["compass"] == Absent {
		if math.Abs(clino) != 90 {
			return fmt.Errorf("%s line %d: the compass column is %s and the clino reads %g degrees; a leg is measured without a bearing only when it is plumbed straight up or straight down",
				s.Source, line, Absent, clino)
		}
		held.Plumbed = true
	} else {
		compass, err := strconv.ParseFloat(values["compass"], 64)
		if err != nil || math.IsNaN(compass) || math.IsInf(compass, 0) {
			return fmt.Errorf("%s line %d: the compass reads %q, which is not a number",
				s.Source, line, values["compass"])
		}
		if compass < 0 || compass > 360 {
			return fmt.Errorf("%s line %d: the compass reads %g degrees, and a bearing runs from 0 to 360",
				s.Source, line, compass)
		}
		held.Compass = geom.Normalise(compass)
		held.Plumbed = math.Abs(clino) == 90
	}

	for _, other := range s.legs {
		if (other.From == from && other.To == to) || (other.From == to && other.To == from) {
			return fmt.Errorf("%s line %d: %s to %s is already given on line %d",
				s.Source, line, from, to, other.Line)
		}
	}
	held.FromIndex = s.stations.Add(from)
	held.ToIndex = s.stations.Add(to)
	s.legs = append(s.legs, held)
	return nil
}
