// Package dataset holds the surveys that ship inside the tool.
//
// They are here so that every command can be run and checked without a cave to
// hand. Nothing is read from disk and nothing is fetched.
//
// This file is generated. The surveys were worked backwards from a set of true
// coordinates: each leg was reduced to a tape, a bearing and an inclination, those
// were rounded to what an instrument reads and nudged by a fraction of a degree,
// and the declination and the tape correction were taken back off so that the tool
// puts them on again. That is why the loops do not close: not because anything was
// invented, but because the readings are rounded and the roundings do not cancel.
package dataset

import (
	"fmt"
	"sort"
	"strings"
)

// Set is one survey that ships with the tool.
type Set struct {
	Name  string
	About string
	Data  string
}

var shelf = map[string]*Set{
	"crawl": {
		Name:  "crawl",
		About: "a very small cave with one loop in it, for looking at the workings",
		Data: `# name: Nettle Crawl
# about: a very small cave with one loop in it, for looking at the workings
# declination: -1.40
# tape: 0.020
# fix: x1 0.00 0.00 180.00 entrance
from  to    tape  compass  clino
x1    x2      5.89    122.0   -10.0
x2    x3      6.54    143.0   -13.0
x3    x4      5.09    283.0    +5.5
x4    x1      8.28    332.0   +14.0
`,
	},
	"figure-eight": {
		Name:  "figure-eight",
		About: "two loops that share a leg between them, so neither can be settled on its own",
		Data: `# name: Bone Cave
# about: two loops that share a leg between them, so neither can be settled on its own
# declination: -1.40
# tape: 0.020
# fix: n1 0.00 0.00 220.00 entrance
from  to    tape  compass  clino
n1    n2     12.34    125.5   -29.0
n2    n3     11.74    132.5   -25.0
n3    n4      6.68    233.0   +17.5
n4    n2     11.75    346.0   +15.0
n3    n5     10.65    136.5   -22.0
n5    n4     13.75    285.5   +26.0
`,
	},
	"resurgence": {
		Name:  "resurgence",
		About: "a system surveyed upstream from the resurgence, so the fixed station is a way out and no way in",
		Data: `# name: Wet Rising
# about: a system surveyed upstream from the resurgence, so the fixed station is a way out and no way in
# declination: -1.40
# tape: 0.020
# fix: rise 0.00 0.00 148.00
from  to    tape  compass  clino
rise  r1      9.32    321.0    +9.5
r1    r2      9.33    312.5    +9.5
r2    r3     10.79    320.0   +10.5
r1    s1     12.32    337.0   +12.0
s1    s2     10.00    316.5    +8.5
s2    r3      4.47    208.5    -6.5
r3    r4     10.32    316.5   +16.5
`,
	},
	"swallet": {
		Name:  "swallet",
		About: "a stream cave with two loops, a shaft and an aven that comes out above the entrance",
		Data: `# name: Great Swallet
# about: a stream cave with two loops, a shaft and an aven that comes out above the entrance
# declination: -1.40
# tape: 0.020
# fix: ent 0.00 0.00 305.00 entrance
from  to    tape  compass  clino
ent   a1     11.33    119.0   -41.0
a1    a2     11.49    124.0   -28.5
a2    a3     11.86    132.5   -17.0
a3    a4     21.42    137.5   -55.0
a2    b1      9.69    163.0   -11.5
b1    b2     13.90    132.5   -40.0
b2    a4     11.66     96.5   -59.0
a4    c1     12.68    138.5   -23.0
c1    c2     12.01    129.0   -27.5
c2    c3     30.20    158.5   -77.5
c1    d1     35.37        -   -90.0
d1    d2      8.66    145.5    -7.0
d2    c3      8.19    134.5    +7.0
a3    e1      4.62    322.0   +32.5
e1    e2     17.00        -   +90.0
`,
	},
	"swallet-blunder": {
		Name:  "swallet-blunder",
		About: "the same cave with the sign of one clinometer reading written down backwards",
		Data: `# name: Great Swallet with a clino read the wrong way up
# about: the same cave with the sign of one clinometer reading written down backwards
# declination: -1.40
# tape: 0.020
# fix: ent 0.00 0.00 305.00 entrance
from  to    tape  compass  clino
ent   a1     11.33    119.0   -41.0
a1    a2     11.49    124.0   -28.5
a2    a3     11.86    132.5   -17.0
a3    a4     21.42    137.5   -55.0
a2    b1      9.69    163.0   -11.5
b1    b2     13.90    132.5   +40.0
b2    a4     11.66     96.5   -59.0
a4    c1     12.68    138.5   -23.0
c1    c2     12.01    129.0   -27.5
c2    c3     30.20    158.5   -77.5
c1    d1     35.37        -   -90.0
d1    d2      8.66    145.5    -7.0
d2    c3      8.19    134.5    +7.0
a3    e1      4.62    322.0   +32.5
e1    e2     17.00        -   +90.0
`,
	},
	"swallet-floating": {
		Name:  "swallet-floating",
		About: "the same cave with a piece found beyond the sump, surveyed and never joined to the rest",
		Data: `# name: Great Swallet with the far series
# about: the same cave with a piece found beyond the sump, surveyed and never joined to the rest
# declination: -1.40
# tape: 0.020
# fix: ent 0.00 0.00 305.00 entrance
from  to    tape  compass  clino
ent   a1     11.33    119.0   -41.0
a1    a2     11.49    124.0   -28.5
a2    a3     11.86    132.5   -17.0
a3    a4     21.42    137.5   -55.0
a2    b1      9.69    163.0   -11.5
b1    b2     13.90    132.5   -40.0
b2    a4     11.66     96.5   -59.0
a4    c1     12.68    138.5   -23.0
c1    c2     12.01    129.0   -27.5
c2    c3     30.20    158.5   -77.5
c1    d1     35.37        -   -90.0
d1    d2      8.66    145.5    -7.0
d2    c3      8.19    134.5    +7.0
a3    e1      4.62    322.0   +32.5
e1    e2     17.00        -   +90.0
f1    f2     10.41    128.0   -17.0
f2    f3      8.80    127.0   -13.0
`,
	},
}

// Names lists the surveys on the shelf in name order.
func Names() []string {
	out := make([]string, 0, len(shelf))
	for name := range shelf {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// Of answers with the survey of that name, or nil when there is none. The name is
// read without regard to case or surrounding space.
func Of(name string) *Set {
	return shelf[strings.ToLower(strings.TrimSpace(name))]
}

// Catalogue writes the shelf out.
func Catalogue() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-18s %s\n", "survey", "about")
	for _, name := range Names() {
		held := shelf[name]
		fmt.Fprintf(&b, "%-18s %s\n", held.Name, held.About)
	}
	return b.String()
}
