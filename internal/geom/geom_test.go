package geom

import (
	"math"
	"testing"
)

const tiny = 1e-9

func close(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > tiny {
		t.Errorf("%s=%.12f, want %.12f", what, got, want)
	}
}

func TestPolarPutsTheBearingRoundTheRightWay(t *testing.T) {
	// A bearing is degrees clockwise from north, so north is nothing, east is a
	// quarter turn, and the sine of the bearing goes with the eastings.
	cases := []struct {
		bearing            float64
		east, north        float64
		name               string
		tape, clino        float64
		up, plan, slopeLen float64
	}{
		{0, 0, 10, "due north", 10, 0, 0, 10, 10},
		{90, 10, 0, "due east", 10, 0, 0, 10, 10},
		{180, 0, -10, "due south", 10, 0, 0, 10, 10},
		{270, -10, 0, "due west", 10, 0, 0, 10, 10},
		{360, 0, 10, "due north the other way round", 10, 0, 0, 10, 10},
	}
	for _, c := range cases {
		got := Polar(c.tape, c.bearing, c.clino)
		close(t, c.name+" east", got.East, c.east)
		close(t, c.name+" north", got.North, c.north)
		close(t, c.name+" up", got.Up, c.up)
		close(t, c.name+" plan", got.Plan(), c.plan)
		close(t, c.name+" length", got.Length(), c.slopeLen)
	}
	// Halfway between north and east is the same both ways.
	got := Polar(10, 45, 0)
	close(t, "north-east east", got.East, 10/math.Sqrt2)
	close(t, "north-east north", got.North, 10/math.Sqrt2)
}

func TestPolarSplitsTheTapeByTheInclination(t *testing.T) {
	// The tape is the slope length: the plan is the tape laid flat and the height
	// gained is the rest of it, and the two together come back to the tape.
	for _, clino := range []float64{-90, -75, -45, -30, -10, 0, 10, 30, 45, 75, 90} {
		got := Polar(20, 130, clino)
		close(t, "length", got.Length(), 20)
		close(t, "plan", got.Plan(), 20*math.Cos(Radians(clino)))
		close(t, "up", got.Up, 20*math.Sin(Radians(clino)))
		close(t, "clino", got.Clino(), clino)
		if clino != 90 && clino != -90 {
			close(t, "bearing", got.Bearing(), 130)
		}
	}
	// A leg at forty-five degrees gains as much height as it covers ground.
	got := Polar(10, 200, 45)
	close(t, "plan against up", got.Plan(), got.Up)
}

func TestPlumbHasNoHorizontalPartAtAll(t *testing.T) {
	// Going through Polar for a right angle leaves a horizontal part of a few parts
	// in ten thousand million, which is not nothing.
	through := Polar(35, 0, -90)
	if through.Plan() == 0 {
		t.Fatalf("the cosine of a right angle came out as exactly nothing")
	}
	down := Plumb(35, false)
	if down.Plan() != 0 || down.East != 0 || down.North != 0 {
		t.Fatalf("a plumbed leg came out as %s", down)
	}
	if down.Up != -35 {
		t.Fatalf("thirty-five metres straight down came out as %g", down.Up)
	}
	if got := down.Clino(); got != -90 {
		t.Fatalf("the inclination of a leg straight down is %g", got)
	}
	up := Plumb(35, true)
	if up.Up != 35 || up.Plan() != 0 {
		t.Fatalf("thirty-five metres straight up came out as %s", up)
	}
	if got := up.Clino(); got != 90 {
		t.Fatalf("the inclination of a leg straight up is %g", got)
	}
	if got := up.Length(); got != 35 {
		t.Fatalf("the length of a plumbed leg is %g", got)
	}
	// It is still the offset the other way about from the one going down.
	if !up.Add(down).IsZero() {
		t.Fatalf("up and down together came to %s", up.Add(down))
	}
	// A plumbed leg has no bearing to speak of and does not pretend to one.
	if got := up.Bearing(); got != 0 {
		t.Fatalf("a plumbed leg has a bearing of %g", got)
	}
}

func TestArithmetic(t *testing.T) {
	a := Point{East: 3, North: -4, Up: 12}
	b := Point{East: -1, North: 2, Up: -2}
	if got := a.Add(b); got != (Point{East: 2, North: -2, Up: 10}) {
		t.Fatalf("a+b=%s", got)
	}
	if got := a.Sub(b); got != (Point{East: 4, North: -6, Up: 14}) {
		t.Fatalf("a-b=%s", got)
	}
	if got := a.Scale(2); got != (Point{East: 6, North: -8, Up: 24}) {
		t.Fatalf("2a=%s", got)
	}
	if got := a.Add(a.Negate()); !got.IsZero() {
		t.Fatalf("a-a=%s", got)
	}
	close(t, "length", a.Length(), 13)
	close(t, "plan", a.Plan(), 5)
	if (Point{}).IsZero() != true {
		t.Fatalf("the offset that goes nowhere is not zero")
	}
	if got := a.String(); got != "(3.000, -4.000, 12.000)" {
		t.Fatalf("a reads %q", got)
	}
	if got := (Point{}).Clino(); got != 0 {
		t.Fatalf("the inclination of nothing is %g", got)
	}
	if got := (Point{}).Bearing(); got != 0 {
		t.Fatalf("the bearing of nothing is %g", got)
	}
}

func TestNormaliseAndSeparation(t *testing.T) {
	for _, c := range []struct{ from, want float64 }{
		{0, 0}, {359.5, 359.5}, {360, 0}, {361, 1}, {-1, 359}, {-360, 0}, {720.5, 0.5},
	} {
		close(t, "normalise", Normalise(c.from), c.want)
	}
	for _, c := range []struct{ a, b, want float64 }{
		{0, 0, 0}, {10, 20, 10}, {350, 10, 20}, {10, 350, 20}, {0, 180, 180}, {0, 181, 179},
		{90, 271, 179},
	} {
		close(t, "separation", Separation(c.a, c.b), c.want)
	}
}

func TestDegreesAndRadians(t *testing.T) {
	close(t, "radians", Radians(180), math.Pi)
	close(t, "degrees", Degrees(math.Pi), 180)
	for _, held := range []float64{-90, -33.5, 0, 12.25, 180, 359.5} {
		close(t, "round trip", Degrees(Radians(held)), held)
	}
}
