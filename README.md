# sumpline

A command line tool that reduces a cave survey and checks it against itself. It
reads the legs of a survey — a tape length, a compass bearing and a clinometer
reading between two stations — turns them into coordinates, finds the loops, says
how well each one closes, shares the misclosures out over the legs, and quotes the
length, the vertical range and the depth below the entrance.

Go standard library only. No network, no configuration, no state on disk. Six
surveys ship inside the binary so that every command can be run and checked without
a cave to hand.

## Building and running

```
go build ./cmd/sumpline
./sumpline help
```

Or in a container. The build stage runs `gofmt -l`, `go vet` and the tests, and the
run stage is `scratch` with nothing in it but the binary:

```
docker build -t sumpline .
docker run --rm --network none sumpline check -survey swallet
```

## Commands

The commands follow the order the work is done in.

| command    | what it does                                                        |
| ---------- | ------------------------------------------------------------------- |
| `survey`   | describe a survey: its legs, its corrections and its fixed stations |
| `legs`     | print a window of the legs with the offset each one comes to        |
| `stations` | print every station with its coordinates                            |
| `network`  | hang the legs together and say what the graph looks like            |
| `loops`    | find the loops and say how far each one fails to close              |
| `closure`  | grade the loops by their misclosure against their length            |
| `adjust`   | share the misclosures out over the legs and settle the survey       |
| `extent`   | the length, the vertical range and the depth below the entrance     |
| `check`    | run the lot on one survey                                           |
| `surveys`  | list the surveys that ship with the tool                            |

Every command reads either `-survey NAME` or `-file PATH`. `stations` and `extent`
take `-settled` to use the adjusted coordinates rather than the provisional ones.

Three exit codes are used:

- `0` the command succeeded and nothing is wrong
- `1` the command ran and found something wrong with the survey
- `2` the command line itself was not understood

## What a survey file looks like

A header of `# key: value` lines and then whitespace-separated columns. `from`,
`to`, `tape`, `compass` and `clino` are all required; a dash in the compass column
marks a leg plumbed straight up or straight down, which is measured without a
bearing because there is nothing to point a compass along.

```
# name: Great Swallet
# declination: -1.40
# tape: 0.020
# fix: ent 0.00 0.00 305.00 entrance
from  to    tape  compass  clino
ent   a1    11.33    119.0  -41.0
a1    a2    11.49    124.0  -28.5
c1    d1    35.37        -  -90.0
```

Station names carry the survey they were set out by, written with dots, so two
teams can both number their stations from one: `entrance.1` and `sump.1` are
different stations.

Two corrections belong to the survey rather than to any one leg. The declination is
added to every bearing to turn magnetic north into true north, east positive. The
tape correction is what the tape reads with nothing on it, and is added to every
length.

## Hanging the legs together

The legs of a survey are a graph. `network` says what that graph looks like:

```
$ sumpline network -survey swallet
graph     15 leg(s) over 14 station(s) in 1 piece(s)
tree      13 leg(s) reach every station, 2 spare
loops     2 independent loop(s)
piece     1 hung from ent, 14 station(s)
closing   b2-a4, d2-c3
```

Thirteen legs are needed to reach every station once; the other two join stations
that were already reached, and each of those closes a loop. Coordinates are worked
out along the thirteen, which is to say by one route to each station out of however
many there are, so they are provisional.

A stretch of passage with no fixed station anywhere in it is refused rather than
hung off the origin, because there is nothing to say where in the hill it sits:

```
$ sumpline network -survey swallet-floating
sumpline network: ... 1 piece(s) of the survey have no fixed station anywhere in
them ...: f1, f2, f3; fix a station in each, or find the leg that should join them
to the rest
```

That is usually a station name mistyped rather than a real discovery, and the
mistype shows up nowhere else.

## Loops

A loop is a route through the cave that comes back to where it started, so adding
up the offsets of its legs ought to come to nothing. Whatever is left over is the
misclosure, and it is the only check a survey has on itself: there is nothing else
underground to compare a tape and a compass against.

```
$ sumpline loops -survey swallet
loop  legs      length     misclosure          east    north       up
1        5      68.63          0.287    -0.057   -0.244    0.141
2        5      94.53          0.389     0.002   -0.011   -0.389
ring 1    b2 -> a4 -> a3 -> a2 -> b1 -> b2
ring 2    d2 -> c3 -> c2 -> c1 -> d1 -> d2
unchecked 5 leg(s) lie on no loop at all
```

The last line is worth as much as the rest. Five of these fifteen legs lie on no
loop, so nothing whatever checks them; a survey with no loops in it at all cannot
be wrong, because there is nothing to be wrong against.

## Grading the closure

A misclosure on its own says nothing: three centimetres over four metres is a bad
survey and three centimetres over six hundred metres is a very good one. So the
figure quoted is the misclosure as a fraction of the length of the loop, written as
one part in so many, and it is the loop's own length that the fraction is taken
against — the passage the tape was run along, not that length laid flat on a map.
A thirty-five metre pitch is thirty-five metres of survey and nothing at all across
the plan.

```
$ sumpline closure -survey swallet
loop  legs     length       plan     error      horiz       vert       1 in  grade
1        5      68.63      49.85     0.287      0.251      0.141        239  good
2        5      94.53      33.98     0.389      0.011      0.389        243  good
verdict   the worst loop is good, which is inside fair
```

The two loops are as good as each other, and the second one is only a third as long
across the plan as it is along the passage, because most of it is a shaft.

A loop past the last band is not a poor survey, it is a survey with a mistake in
it, and it is called out separately because adjustment will not mend a mistake:

```
$ sumpline closure -survey swallet-blunder
1        5      68.63      49.85    18.038      0.251     18.036          4  suspect
suspect   loop 1 is 18.038 m out over 68.63 m, of which 18.036 m is vertical
verdict   1 loop(s) look to have a mistake in them, and adjustment will not mend a mistake
```

Eighteen metres out, and all of it vertical, on a loop with a fourteen metre leg
that drops nine metres: that is one clinometer reading written down the wrong way
up, and the split between the horizontal and the vertical parts of the misclosure
is what says so.

## Settling the loops

`adjust` shares each loop's misclosure out over its legs in proportion to their
length, on the argument that a long leg has had more chance to go wrong than a
short one. That closes one loop exactly. It does not close a network of loops
exactly, because loops share legs: putting one right moves a leg another one walks.
So the sharing out is repeated until nothing moves.

```
$ sumpline adjust -survey swallet
loops     2 shared out over 1 sweep(s)
shared    0 leg(s) walked by more than one loop
residue   0.000000000 m left on the worst loop

$ sumpline adjust -survey figure-eight
loops     2 shared out over 19 sweep(s)
shared    2 leg(s) walked by more than one loop
residue   0.000000001 m left on the worst loop
```

One sweep was enough for the first, whose two loops have no leg in common, and
nineteen for the second, whose two loops share two legs.

## Extent

```
$ sumpline extent -survey swallet
length    220.38 m of passage, 118.11 m of it on the plan
range     78.49 m from e2 at the top to d2 at the bottom
entrance  ent
depth     75.38 m below the entrance
```

Length, vertical range and depth are three different measurements. Depth is the one
that needs something a survey may not have: a station named as the way in. A system
surveyed upstream from a resurgence is fixed at the rising, which is a way out for
the water and no way in for anybody, so no depth is quoted for it and the other
figures stand on their own.
