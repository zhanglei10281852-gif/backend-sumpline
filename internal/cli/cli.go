// Package cli is the command line of the tool.
//
// The commands follow the order the work is done in: read the legs, hang them
// together into a graph, find the loops, grade how well they close, settle them, and
// then quote the figures the cave is described by. check runs the lot on one survey.
//
// Three exit codes are used. Nought is success. One means the command was
// understood and carried out, and the answer is that something is wrong with the
// survey. Two means the command line itself was not understood.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"sumpline/internal/adjust"
	"sumpline/internal/closure"
	"sumpline/internal/dataset"
	"sumpline/internal/extent"
	"sumpline/internal/geom"
	"sumpline/internal/leg"
	"sumpline/internal/loop"
	"sumpline/internal/network"
	"sumpline/internal/report"
)

// The exit codes the tool uses.
const (
	ExitOK      = 0
	ExitProblem = 1
	ExitUsage   = 2
)

// DefaultCount is how many legs the legs command prints when not told.
const DefaultCount = 20

const usage = `sumpline - reduce a cave survey and check it against itself

usage: sumpline <command> [options]

commands
  survey    describe a survey: its legs, its corrections and its fixed stations
  legs      print a window of the legs with the offset each one comes to
  stations  print every station with the coordinates the tree gives it
  network   hang the legs together and say what the graph looks like
  loops     find the loops and say how far each one fails to close
  closure   grade the loops by their misclosure against their length
  adjust    share the misclosures out over the legs and settle the survey
  extent    the length, the vertical range and the depth below the entrance
  check     run the lot on one survey
  surveys   list the surveys that ship with the tool
  help      print this text

where the survey comes from
  -survey NAME    use a survey that ships with the tool
  -file PATH      read a survey file

options
  -from N         the first leg to print, 1 by default (legs)
  -count N        how many legs to print, %d by default (legs)
  -settled        use the settled coordinates rather than the provisional ones
                  (stations, extent)

exit codes
  0 the command succeeded
  1 the command ran and found something wrong with the survey
  2 the command line was not understood
`

func usageText() string { return fmt.Sprintf(usage, DefaultCount) }

// Run carries out one command line and answers with the exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText())
		return ExitUsage
	}
	switch args[0] {
	case "survey":
		return surveyCmd(args[1:], stdout, stderr)
	case "legs":
		return legsCmd(args[1:], stdout, stderr)
	case "stations":
		return stationsCmd(args[1:], stdout, stderr)
	case "network":
		return networkCmd(args[1:], stdout, stderr)
	case "loops":
		return loopsCmd(args[1:], stdout, stderr)
	case "closure":
		return closureCmd(args[1:], stdout, stderr)
	case "adjust":
		return adjustCmd(args[1:], stdout, stderr)
	case "extent":
		return extentCmd(args[1:], stdout, stderr)
	case "check":
		return checkCmd(args[1:], stdout, stderr)
	case "surveys":
		if len(args) > 1 {
			fmt.Fprintf(stderr, "sumpline surveys takes no arguments\n")
			return ExitUsage
		}
		fmt.Fprint(stdout, dataset.Catalogue())
		return ExitOK
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usageText())
		return ExitOK
	default:
		fmt.Fprintf(stderr, "sumpline: %s is not a command\n\n%s", args[0], usageText())
		return ExitUsage
	}
}

// usageError marks a complaint about the command line rather than about the survey.
type usageError struct{ err error }

func (u usageError) Error() string { return u.err.Error() }
func (u usageError) Unwrap() error { return u.err }

func usagef(format string, a ...any) error {
	return usageError{err: fmt.Errorf(format, a...)}
}

// fail reports an error and answers with the exit code that goes with it: a misread
// command line goes to the error stream and exits two, and a survey that will not do
// is an answer and goes to the output.
func fail(stdout, stderr io.Writer, command string, err error) int {
	var u usageError
	if errors.As(err, &u) {
		fmt.Fprintf(stderr, "sumpline %s: %v\n", command, err)
		return ExitUsage
	}
	fmt.Fprintf(stdout, "sumpline %s: %v\n", command, err)
	return ExitProblem
}

// source is where a command is to read its survey from.
type source struct {
	name string
	path string
}

func (s *source) register(fs *flag.FlagSet) {
	fs.StringVar(&s.name, "survey", "", "a survey that ships with the tool")
	fs.StringVar(&s.path, "file", "", "a survey file")
}

func (s *source) read() (*leg.Survey, error) {
	switch {
	case s.name != "" && s.path != "":
		return nil, usagef("give either -survey or -file, not both")
	case s.name != "":
		held := dataset.Of(s.name)
		if held == nil {
			return nil, usagef("there is no survey called %q; the surveys are %s",
				s.name, strings.Join(dataset.Names(), ", "))
		}
		return leg.ParseString(held.Name, held.Data)
	case s.path != "":
		raw, err := os.ReadFile(s.path)
		if err != nil {
			return nil, usagef("%v", err)
		}
		return leg.Parse(s.path, strings.NewReader(string(raw)))
	default:
		return nil, usagef("nothing to read: give -survey %s, or -file with a survey file",
			strings.Join(dataset.Names(), "|"))
	}
}

// hang reads a survey and hangs it together.
func (s *source) hang() (*network.Network, error) {
	held, err := s.read()
	if err != nil {
		return nil, err
	}
	return network.Build(held)
}

// parse runs a flag set and turns a parse failure into the usage exit code.
func parse(fs *flag.FlagSet, args []string, stderr io.Writer) (bool, int) {
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return false, ExitUsage
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "sumpline %s: %s is not an option\n", fs.Name(), fs.Arg(0))
		return false, ExitUsage
	}
	return true, ExitOK
}

func surveyCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("survey", flag.ContinueOnError)
	var src source
	src.register(fs)
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	held, err := src.read()
	if err != nil {
		return fail(stdout, stderr, "survey", err)
	}
	fmt.Fprint(stdout, held.Summary())
	return ExitOK
}

func legsCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("legs", flag.ContinueOnError)
	var src source
	src.register(fs)
	from := fs.Int("from", 1, "the first leg to print")
	count := fs.Int("count", DefaultCount, "how many legs to print")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	if *count < 1 {
		fmt.Fprintf(stderr, "sumpline legs: a count of %d prints nothing\n", *count)
		return ExitUsage
	}
	held, err := src.read()
	if err != nil {
		return fail(stdout, stderr, "legs", err)
	}
	fmt.Fprintf(stdout, "survey    %s\n", held.Name)
	fmt.Fprint(stdout, report.Legs(held, *from, *count))
	return ExitOK
}

func stationsCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("stations", flag.ContinueOnError)
	var src source
	src.register(fs)
	settled := fs.Bool("settled", false, "use the settled coordinates")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	n, err := src.hang()
	if err != nil {
		return fail(stdout, stderr, "stations", err)
	}
	coords, err := where(n, *settled)
	if err != nil {
		return fail(stdout, stderr, "stations", err)
	}
	fmt.Fprintf(stdout, "survey    %s, %s coordinates\n", n.Survey.Name, kind(*settled))
	fmt.Fprint(stdout, report.Stations(n, coords))
	fmt.Fprint(stdout, report.Ends(n))
	return ExitOK
}

// where answers with the coordinates a command is to use.
func where(n *network.Network, settled bool) ([]geom.Point, error) {
	if !settled {
		return n.Coords(), nil
	}
	held, err := adjust.Distribute(loop.Find(n))
	if err != nil {
		return nil, err
	}
	return held.Coords(), nil
}

func kind(settled bool) string {
	if settled {
		return "settled"
	}
	return "provisional"
}

func networkCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("network", flag.ContinueOnError)
	var src source
	src.register(fs)
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	n, err := src.hang()
	if err != nil {
		return fail(stdout, stderr, "network", err)
	}
	fmt.Fprint(stdout, n.Render())
	if len(n.Misfits()) > 0 {
		return ExitProblem
	}
	return ExitOK
}

func loopsCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("loops", flag.ContinueOnError)
	var src source
	src.register(fs)
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	n, err := src.hang()
	if err != nil {
		return fail(stdout, stderr, "loops", err)
	}
	set := loop.Find(n)
	fmt.Fprint(stdout, set.Render())
	if ok, why := set.Rings(); !ok {
		fmt.Fprintf(stdout, "ring      %s\n", why)
		return ExitProblem
	}
	return ExitOK
}

func closureCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("closure", flag.ContinueOnError)
	var src source
	src.register(fs)
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	n, err := src.hang()
	if err != nil {
		return fail(stdout, stderr, "closure", err)
	}
	held := closure.Assess(loop.Find(n))
	fmt.Fprint(stdout, held.Render())
	if !held.Sound() {
		return ExitProblem
	}
	return ExitOK
}

func adjustCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("adjust", flag.ContinueOnError)
	var src source
	src.register(fs)
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	n, err := src.hang()
	if err != nil {
		return fail(stdout, stderr, "adjust", err)
	}
	held, err := adjust.Distribute(loop.Find(n))
	if err != nil {
		return fail(stdout, stderr, "adjust", err)
	}
	fmt.Fprint(stdout, held.Render())
	if !held.Settled {
		return ExitProblem
	}
	return ExitOK
}

func extentCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("extent", flag.ContinueOnError)
	var src source
	src.register(fs)
	settled := fs.Bool("settled", false, "use the settled coordinates")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	n, err := src.hang()
	if err != nil {
		return fail(stdout, stderr, "extent", err)
	}
	coords, err := where(n, *settled)
	if err != nil {
		return fail(stdout, stderr, "extent", err)
	}
	held, err := extent.Of(n, coords)
	if err != nil {
		return fail(stdout, stderr, "extent", err)
	}
	fmt.Fprint(stdout, held.Render())
	if ok, _ := held.Sound(); !ok {
		return ExitProblem
	}
	return ExitOK
}

func checkCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	var src source
	src.register(fs)
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	held, err := src.read()
	if err != nil {
		return fail(stdout, stderr, "check", err)
	}
	fmt.Fprint(stdout, held.Summary())
	fmt.Fprintf(stdout, "\n")

	n, err := network.Build(held)
	if err != nil {
		return fail(stdout, stderr, "check", err)
	}
	fmt.Fprint(stdout, n.Render())
	fmt.Fprintf(stdout, "\n")

	set := loop.Find(n)
	fmt.Fprint(stdout, closure.Assess(set).Render())
	fmt.Fprintf(stdout, "\n")

	problems := 0
	if !closure.Assess(set).Sound() {
		problems++
	}

	settled, err := adjust.Distribute(set)
	if err != nil {
		return fail(stdout, stderr, "check", err)
	}
	fmt.Fprint(stdout, settled.Render())
	fmt.Fprintf(stdout, "\n")

	measured, err := extent.Of(n, settled.Coords())
	if err != nil {
		return fail(stdout, stderr, "check", err)
	}
	fmt.Fprint(stdout, measured.Render())
	fmt.Fprintf(stdout, "\n")

	// Settling the survey has to leave every loop closed. Sharing a misclosure out
	// over the legs of a loop is the whole of the operation, so a loop that is still
	// open afterwards means the sharing out did not reach it.
	if ok, why := settled.Closes(adjust.Tolerance); !ok {
		problems++
		fmt.Fprintf(stdout, "closed    the loops do not close after settling: %s\n", why)
	} else {
		fmt.Fprintf(stdout, "closed    every loop closes after settling\n")
	}

	// And the loops have to still be the routes they were found as. Nothing here
	// changes a loop, so if one of them is no longer a walk from station to station,
	// something upstream has been handing its own working out to be written on.
	if ok, why := set.Rings(); !ok {
		problems++
		fmt.Fprintf(stdout, "rings     %s\n", why)
	} else {
		fmt.Fprintf(stdout, "rings     every loop is still a route that comes back on itself\n")
	}

	if ok, why := measured.Sound(); !ok {
		problems++
		fmt.Fprintf(stdout, "figures   %s\n", why)
	} else {
		fmt.Fprintf(stdout, "figures   the figures hang together\n")
	}

	fmt.Fprintf(stdout, "\n")
	switch problems {
	case 0:
		fmt.Fprintf(stdout, "verdict   the survey hangs together and its loops close\n")
		return ExitOK
	case 1:
		fmt.Fprintf(stdout, "verdict   one thing is wrong with this survey\n")
		return ExitProblem
	default:
		fmt.Fprintf(stdout, "verdict   %d things are wrong with this survey\n", problems)
		return ExitProblem
	}
}
