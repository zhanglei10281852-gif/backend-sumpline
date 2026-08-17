// Package geom holds the small amount of geometry a cave survey needs.
//
// A survey leg is measured in polar form: a tape length along the passage, a
// compass bearing, and an inclination read off a clinometer. What the rest of the
// tool works in is cartesian: an offset east, an offset north, and an offset up.
// Everything in this package is that conversion and the arithmetic on the offsets
// it produces.
//
// The axes are east, north and up, in metres, and they are right handed. Bearings
// are degrees clockwise from north, so a bearing of ninety points east; that is the
// opposite sense to the usual mathematical convention and it is why the sine goes
// with the eastings and the cosine with the northings. Inclinations are degrees,
// positive upwards.
package geom

import (
	"fmt"
	"math"
)

// Point is an offset or a position in metres.
type Point struct {
	East  float64
	North float64
	Up    float64
}

// Add answers with the sum of two offsets.
func (p Point) Add(q Point) Point {
	return Point{East: p.East + q.East, North: p.North + q.North, Up: p.Up + q.Up}
}

// Sub answers with the offset from q to p.
func (p Point) Sub(q Point) Point {
	return Point{East: p.East - q.East, North: p.North - q.North, Up: p.Up - q.Up}
}

// Scale answers with the offset multiplied by a factor.
func (p Point) Scale(by float64) Point {
	return Point{East: p.East * by, North: p.North * by, Up: p.Up * by}
}

// Negate answers with the offset the other way about.
func (p Point) Negate() Point { return p.Scale(-1) }

// Length is how far the offset reaches, in three dimensions. For a leg this is
// the slope length, which is what the tape read.
func (p Point) Length() float64 {
	return math.Sqrt(p.East*p.East + p.North*p.North + p.Up*p.Up)
}

// Plan is how far the offset reaches on a plan, which is the slope length laid
// flat. A plumbed leg has a plan length of nothing however long the tape was.
func (p Point) Plan() float64 {
	return math.Hypot(p.East, p.North)
}

// Bearing is the direction of the offset in degrees clockwise from north. It is
// meaningless for an offset with no horizontal part and answers with nought there.
func (p Point) Bearing() float64 {
	if p.East == 0 && p.North == 0 {
		return 0
	}
	return Normalise(Degrees(math.Atan2(p.East, p.North)))
}

// Clino is the inclination of the offset in degrees, positive upwards.
func (p Point) Clino() float64 {
	if plan := p.Plan(); plan != 0 {
		return Degrees(math.Atan2(p.Up, plan))
	}
	switch {
	case p.Up > 0:
		return 90
	case p.Up < 0:
		return -90
	default:
		return 0
	}
}

// IsZero reports whether the offset goes nowhere at all.
func (p Point) IsZero() bool { return p.East == 0 && p.North == 0 && p.Up == 0 }

// String writes the offset out to the millimetre, which is finer than any cave
// survey is measured to and coarse enough to read.
func (p Point) String() string {
	return fmt.Sprintf("(%.3f, %.3f, %.3f)", p.East, p.North, p.Up)
}

// Radians turns degrees into radians.
func Radians(degrees float64) float64 { return degrees * math.Pi / 180 }

// Degrees turns radians into degrees.
func Degrees(radians float64) float64 { return radians * 180 / math.Pi }

// Normalise brings a bearing into the half-open range from nought to three
// hundred and sixty.
func Normalise(bearing float64) float64 {
	bearing = math.Mod(bearing, 360)
	if bearing < 0 {
		bearing += 360
	}
	return bearing
}

// Separation is the smaller of the two ways round between two bearings, which is
// never more than a hundred and eighty degrees.
func Separation(a, b float64) float64 {
	difference := math.Abs(Normalise(a) - Normalise(b))
	if difference > 180 {
		difference = 360 - difference
	}
	return difference
}

// Polar turns a tape length, a bearing and an inclination into an offset.
//
// The horizontal part of the leg is the tape laid flat, which is the tape times
// the cosine of the inclination; the vertical part is the tape times its sine.
// The horizontal part is then split between east and north by the bearing.
func Polar(tape, bearing, clino float64) Point {
	horizontal := tape * math.Cos(Radians(clino))
	return Point{
		East:  horizontal * math.Sin(Radians(bearing)),
		North: horizontal * math.Cos(Radians(bearing)),
		Up:    tape * math.Sin(Radians(clino)),
	}
}

// Plumb turns a tape length straight up or straight down into an offset. A
// plumbed leg is measured without a bearing, and going through Polar for it would
// leave a horizontal part of a few parts in ten thousand million from the cosine
// of a right angle in floating point, which is not nothing and has no business
// being in a set of coordinates.
func Plumb(tape float64, up bool) Point {
	if up {
		return Point{Up: tape}
	}
	return Point{Up: -tape}
}
