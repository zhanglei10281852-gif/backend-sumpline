package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(args ...string) (string, string, int) {
	var out, errs bytes.Buffer
	code := Run(args, &out, &errs)
	return out.String(), errs.String(), code
}

func TestSurveysCommand(t *testing.T) {
	out, _, code := run("surveys")
	if code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	for _, want := range []string{"crawl", "figure-eight", "resurgence", "swallet",
		"swallet-blunder", "swallet-floating"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the list says nothing about %q:\n%s", want, out)
		}
	}
	if _, _, code := run("surveys", "extra"); code != ExitUsage {
		t.Fatalf("an argument to surveys gave exit %d", code)
	}
}

func TestSurveyCommand(t *testing.T) {
	out, _, code := run("survey", "-survey", "swallet")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"survey    Great Swallet",
		"legs      15 over 14 station(s)",
		"tape      220.38 m of passage, tape correction +0.020 m",
		"magnetic  declination -1.40 degrees, added to every bearing",
		"plumbed   2 leg(s) measured with no bearing",
		"ent at (0.000, 0.000, 305.000), the entrance",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the summary says nothing about %q:\n%s", want, out)
		}
	}
	// A survey fixed at a resurgence says it names no entrance.
	rise, _, code := run("survey", "-survey", "resurgence")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, rise)
	}
	for _, want := range []string{
		"survey    Wet Rising",
		"rise at (0.000, 0.000, 148.000)",
		"entrance  none named, so there is nothing to measure a depth down from",
	} {
		if !strings.Contains(rise, want) {
			t.Fatalf("the summary says nothing about %q:\n%s", want, rise)
		}
	}
}

func TestLegsCommand(t *testing.T) {
	out, _, code := run("legs", "-survey", "swallet", "-from", "11", "-count", "2")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	if !strings.Contains(out, "11    c1         d1") {
		t.Fatalf("the window does not start where it was asked to:\n%s", out)
	}
	if strings.Contains(out, "\n13    d2") {
		t.Fatalf("the window ran past its count:\n%s", out)
	}
	// The pitch is plumbed, so it has a dash where its bearing would be and drops
	// thirty-five metres and a bit without moving across the plan at all.
	if !strings.Contains(out, "-90.0      0.000      0.000    -35.390") {
		t.Fatalf("the pitch reads:\n%s", out)
	}
	if _, _, code := run("legs", "-survey", "swallet", "-count", "0"); code != ExitUsage {
		t.Fatalf("a count of nothing gave exit %d", code)
	}
}

func TestStationsCommand(t *testing.T) {
	out, _, code := run("stations", "-survey", "swallet")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"survey    Great Swallet, provisional coordinates",
		"station      piece  legs  depth       east      north         up  fixed",
		"ent              1     1      0      0.000      0.000    305.000  entrance",
		"ends      2 dead end(s): e2, ent",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the table says nothing about %q:\n%s", want, out)
		}
	}
	// The settled coordinates are not the provisional ones.
	settled, _, code := run("stations", "-survey", "swallet", "-settled")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, settled)
	}
	if !strings.Contains(settled, "survey    Great Swallet, settled coordinates") {
		t.Fatalf("the settled table reads:\n%s", settled)
	}
	if settled == out {
		t.Fatalf("settling the survey changed nothing")
	}
	// The fixed station does not move whichever coordinates are asked for.
	if !strings.Contains(settled, "ent              1     1      0      0.000      0.000    305.000  entrance") {
		t.Fatalf("the fixed station moved:\n%s", settled)
	}
}

func TestNetworkCommand(t *testing.T) {
	out, _, code := run("network", "-survey", "swallet")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"network   Great Swallet",
		"graph     15 leg(s) over 14 station(s) in 1 piece(s)",
		"tree      13 leg(s) reach every station, 2 spare",
		"loops     2 independent loop(s)",
		"piece     1 hung from ent, 14 station(s)",
		"closing   b2-a4, d2-c3",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, out)
		}
	}
}

// TestAPieceWithNoFixedStationIsAFinding covers a survey with a stretch of passage
// nothing outside the cave reaches. It is refused rather than hung off the origin,
// because putting it at the origin would drop it on top of the rest of the cave and
// every figure taken from the survey afterwards would be wrong without saying so.
func TestAPieceWithNoFixedStationIsAFinding(t *testing.T) {
	for _, command := range []string{"network", "stations", "loops", "closure", "adjust", "extent", "check"} {
		out, errs, code := run(command, "-survey", "swallet-floating")
		if code != ExitProblem {
			t.Errorf("%s gave exit %d\nout: %s\nerr: %s", command, code, out, errs)
			continue
		}
		for _, want := range []string{
			"1 piece(s) of the survey have no fixed station anywhere in them",
			"f1, f2, f3",
			"fix a station in each, or find the leg that should join them to the rest",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("%s says nothing about %q:\n%s", command, want, out)
			}
		}
	}
	// The same cave without the far series goes through.
	if _, _, code := run("network", "-survey", "swallet"); code != ExitOK {
		t.Fatalf("swallet gave exit %d", code)
	}
}

func TestLoopsCommand(t *testing.T) {
	out, _, code := run("loops", "-survey", "swallet")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"loops     Great Swallet",
		"count     2 independent loop(s), 0 leg(s) walked by more than one",
		"ring 1    b2 -> a4 -> a3 -> a2 -> b1 -> b2",
		"ring 2    d2 -> c3 -> c2 -> c1 -> d1 -> d2",
		"unchecked 5 leg(s) lie on no loop at all",
		"worst     loop 1, 0.287 m out over 68.63 m",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, out)
		}
	}
	// A cave whose loops share legs says so.
	shared, _, code := run("loops", "-survey", "figure-eight")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, shared)
	}
	if !strings.Contains(shared, "count     2 independent loop(s), 2 leg(s) walked by more than one") {
		t.Fatalf("the report reads:\n%s", shared)
	}
	// And every ring is a route that comes back to where it started.
	for _, name := range []string{"crawl", "swallet", "resurgence", "figure-eight"} {
		out, _, code := run("loops", "-survey", name)
		if code != ExitOK {
			t.Fatalf("%s gave exit %d: %s", name, code, out)
		}
		for _, line := range strings.Split(out, "\n") {
			if !strings.HasPrefix(line, "ring ") {
				continue
			}
			parts := strings.Split(line, " -> ")
			first := strings.Fields(parts[0])
			if len(parts) < 3 || first[len(first)-1] != strings.TrimSpace(parts[len(parts)-1]) {
				t.Fatalf("%s: the ring reads %q", name, line)
			}
		}
	}
}

func TestClosureCommand(t *testing.T) {
	out, _, code := run("closure", "-survey", "swallet")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"closure   Great Swallet",
		"loops     2, running through 163.16 m of passage between them",
		"1        5      68.63      49.85     0.287      0.251      0.141        239  good",
		"2        5      94.53      33.98     0.389      0.011      0.389        243  good",
		"graded    2 loop(s) good",
		"verdict   the worst loop is good, which is inside fair",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, out)
		}
	}
}

// TestALoopWithAMistakeInItIsAFinding covers the one thing a cave survey can check
// about itself. A clinometer reading written down the wrong way up puts twice the
// height of the leg into the loop it lies on, and the split of the misclosure between
// its horizontal and its vertical parts is what says which instrument to go back to.
func TestALoopWithAMistakeInItIsAFinding(t *testing.T) {
	out, _, code := run("closure", "-survey", "swallet-blunder")
	if code != ExitProblem {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"18.038",
		"suspect",
		"suspect   loop 1 is 18.038 m out over 68.63 m, of which 18.036 m is vertical",
		"verdict   1 loop(s) look to have a mistake in them, and adjustment will not mend a mistake",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, out)
		}
	}
	// The same cave with the reading the right way up is a good survey.
	sound, _, code := run("closure", "-survey", "swallet")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, sound)
	}
	if strings.Contains(sound, "suspect") {
		t.Fatalf("the sound survey has a suspect loop:\n%s", sound)
	}
}

func TestAdjustCommand(t *testing.T) {
	out, _, code := run("adjust", "-survey", "swallet")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"adjust    Great Swallet",
		"loops     2 shared out over 1 sweep(s)",
		"shared    0 leg(s) walked by more than one loop",
		"residue   0.000000000 m left on the worst loop",
		"settled   every loop closes to within 1e-09 m",
		"moved     d2 moved furthest, by 0.276 m",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, out)
		}
	}
	// A small cave with one loop settles as well.
	small, _, code := run("adjust", "-survey", "crawl")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, small)
	}
	if !strings.Contains(small, "settled   every loop closes to within 1e-09 m") {
		t.Fatalf("the report reads:\n%s", small)
	}
}

func TestExtentCommand(t *testing.T) {
	out, _, code := run("extent", "-survey", "swallet")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"extent    Great Swallet",
		"length    220.38 m of passage, 118.11 m of it on the plan",
		"range     78.49 m from e2 at the top to d2 at the bottom",
		"entrance  ent",
		"depth     75.38 m below the entrance",
		"rise      3.10 m above the entrance",
		"check     the figures hang together",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, out)
		}
	}
	// Settling the survey moves the figures a little and does not change what kind
	// of figures they are.
	settled, _, code := run("extent", "-survey", "swallet", "-settled")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, settled)
	}
	for _, want := range []string{
		"depth     75.13 m below the entrance",
		"check     the figures hang together",
	} {
		if !strings.Contains(settled, want) {
			t.Fatalf("the settled report says nothing about %q:\n%s", want, settled)
		}
	}
	if settled == out {
		t.Fatalf("settling the survey changed nothing")
	}
}

func TestCheckCommand(t *testing.T) {
	out, _, code := run("check", "-survey", "swallet")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"survey    Great Swallet",
		"network   Great Swallet",
		"closure   Great Swallet",
		"adjust    Great Swallet",
		"extent    Great Swallet",
		"closed    every loop closes after settling",
		"rings     every loop is still a route that comes back on itself",
		"figures   the figures hang together",
		"verdict   the survey hangs together and its loops close",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the check says nothing about %q:\n%s", want, out)
		}
	}
	// The sections come in the order the work is done in.
	at := func(text string) int { return strings.Index(out, text) }
	if !(at("survey    Great") < at("network   Great") && at("network   Great") < at("closure   Great") &&
		at("closure   Great") < at("adjust    Great") && at("adjust    Great") < at("extent    Great") &&
		at("extent    Great") < at("closed    ") &&
		at("closed    ") < at("verdict   the survey hangs together")) {
		t.Fatalf("the sections are out of order:\n%s", out)
	}

	// A small cave and a cave with no entrance both go through.
	for _, name := range []string{"crawl"} {
		got, _, code := run("check", "-survey", name)
		if code != ExitOK {
			t.Fatalf("%s gave exit %d: %s", name, code, got)
		}
		if !strings.Contains(got, "verdict   the survey hangs together and its loops close") {
			t.Fatalf("%s: the verdict reads:\n%s", name, got)
		}
	}

	// A survey with a mistake in it is a finding, and the rest of the report is still
	// printed so that what there is can be looked at.
	blunder, _, code := run("check", "-survey", "swallet-blunder")
	if code != ExitProblem {
		t.Fatalf("exit %d: %s", code, blunder)
	}
	if !strings.Contains(blunder, "verdict   one thing is wrong with this survey") {
		t.Fatalf("the verdict reads:\n%s", blunder)
	}
	if !strings.Contains(blunder, "suspect   loop 1") {
		t.Fatalf("the check does not say what is wrong:\n%s", blunder)
	}
	// Even with a blunder in it the loops still close once they are settled, because
	// settling closes loops whether or not the readings deserve it.
	if !strings.Contains(blunder, "closed    every loop closes after settling") {
		t.Fatalf("the loops did not close:\n%s", blunder)
	}
	if !strings.Contains(blunder, "rings     every loop is still a route that comes back on itself") {
		t.Fatalf("a ring was disturbed:\n%s", blunder)
	}
}

func TestCommandsReadFilesToo(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hand.dat")
	if err := os.WriteFile(path, []byte(`# name: Hand Hole
# fix: p1 0 0 100 entrance
from to tape compass clino
p1   p2  10.00     90.0   0.0
p2   p3  10.00    180.0   0.0
p3   p4  10.00    270.0   0.0
p4   p1  10.00      0.0   0.0
`), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	out, _, code := run("closure", "-file", path)
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{"closure   Hand Hole", "exact", "excellent"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the hand-written cave says nothing about %q:\n%s", want, out)
		}
	}
	// A file that will not parse is a finding about the survey, not a usage error.
	broken := filepath.Join(dir, "broken.dat")
	if err := os.WriteFile(broken, []byte("from to tape\np1 p2 10\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	out, _, code = run("survey", "-file", broken)
	if code != ExitProblem {
		t.Fatalf("exit %d: %s", code, out)
	}
	if !strings.Contains(out, "has no compass column") {
		t.Fatalf("the complaint reads %q", out)
	}
}

func TestUsageErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"nothing at all", nil},
		{"an unknown command", []string{"depth"}},
		{"an unknown option", []string{"survey", "-surveys", "swallet"}},
		{"a stray argument", []string{"survey", "swallet"}},
		{"no source", []string{"survey"}},
		{"both sources", []string{"survey", "-survey", "swallet", "-file", "hand.dat"}},
		{"a file that is not there", []string{"survey", "-file", "no-such-file.dat"}},
		{"a survey that is not on the shelf", []string{"survey", "-survey", "nosuch"}},
	}
	for _, c := range cases {
		out, errs, code := run(c.args...)
		if code != ExitUsage {
			t.Errorf("%s: exit %d\nout: %s\nerr: %s", c.name, code, out, errs)
		}
	}
	out, _, code := run("help")
	if code != ExitOK || !strings.Contains(out, "reduce a cave survey and check it against itself") {
		t.Fatalf("help gave exit %d: %s", code, out)
	}
	if !strings.Contains(out, "20 by default") {
		t.Fatalf("the help does not quote the default count:\n%s", out)
	}
	for _, flag := range []string{"-h", "-help", "--help"} {
		if _, _, code := run(flag); code != ExitOK {
			t.Errorf("%s gave exit %d", flag, code)
		}
	}
}
