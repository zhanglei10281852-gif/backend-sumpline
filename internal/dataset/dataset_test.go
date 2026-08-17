package dataset

import (
	"strings"
	"testing"
)

func TestTheShelf(t *testing.T) {
	want := "crawl,figure-eight,resurgence,swallet,swallet-blunder,swallet-floating"
	if got := strings.Join(Names(), ","); got != want {
		t.Fatalf("surveys=%q, want %q", got, want)
	}
	for _, name := range Names() {
		held := Of(name)
		if held == nil {
			t.Fatalf("%s is listed and is not on the shelf", name)
		}
		if held.Name != name {
			t.Fatalf("%s calls itself %s", name, held.Name)
		}
		if held.About == "" || held.Data == "" {
			t.Fatalf("%s has something missing", name)
		}
		if !strings.HasPrefix(held.Data, "# name:") {
			t.Fatalf("%s does not start with a name", name)
		}
	}
	if Of("  SWALLET  ") == nil {
		t.Fatalf("the name should be read without regard to case or space")
	}
	if Of("nosuch") != nil {
		t.Fatalf("a survey that is not there came back as something")
	}
}

func TestEverySurveyHasTheColumnsAndTheCorrections(t *testing.T) {
	for _, name := range Names() {
		held := Of(name)
		for _, want := range []string{
			"# declination: -1.40",
			"# tape: 0.020",
			"# fix: ",
			"from  to    tape  compass  clino",
		} {
			if !strings.Contains(held.Data, want) {
				t.Errorf("%s says nothing about %q", name, want)
			}
		}
		if got := legs(held.Data); got < 4 {
			t.Errorf("%s holds %d legs", name, got)
		}
	}
	// Only some of them name an entrance. A cave surveyed upstream from a resurgence
	// is fixed at the rising, which is a way out for the water and no way in.
	if !strings.Contains(Of("swallet").Data, " entrance\n") {
		t.Fatalf("swallet should be fixed at its entrance")
	}
	if strings.Contains(Of("resurgence").Data, " entrance\n") {
		t.Fatalf("resurgence should name no entrance")
	}
	// One of them has a piece with no fixed station in it at all.
	if !strings.Contains(Of("swallet-floating").Data, "f1") {
		t.Fatalf("swallet-floating should hold the far series")
	}
	if strings.Contains(Of("swallet").Data, "f1") {
		t.Fatalf("swallet should not hold the far series")
	}
	// Two of them are plumbed legs, written with a dash where the bearing would be.
	if got := strings.Count(Of("swallet").Data, "        -  "); got != 2 {
		t.Fatalf("swallet holds %d plumbed legs, want 2", got)
	}
	if got := strings.Count(Of("crawl").Data, "        -  "); got != 0 {
		t.Fatalf("crawl holds %d plumbed legs, want none", got)
	}
}

func TestTheBlunderIsOneClinoReadTheWrongWayUp(t *testing.T) {
	sound := rows(Of("swallet").Data)
	blunder := rows(Of("swallet-blunder").Data)
	if len(sound) != len(blunder) {
		t.Fatalf("%d legs against %d", len(sound), len(blunder))
	}
	differ := 0
	for at := range sound {
		if sound[at] != blunder[at] {
			differ++
			if !strings.HasPrefix(sound[at], "b1    b2") {
				t.Fatalf("the leg that differs is %q", sound[at])
			}
		}
	}
	if differ != 1 {
		t.Fatalf("%d legs differ, want 1", differ)
	}
	// And the far series is the only difference the other way.
	if !strings.HasPrefix(Of("swallet-floating").Data[strings.Index(Of("swallet-floating").Data, "from"):],
		"from  to    tape  compass  clino") {
		t.Fatalf("the far series survey has no column heading where it should")
	}
	if got := len(rows(Of("swallet-floating").Data)); got != len(sound)+2 {
		t.Fatalf("the far series survey holds %d legs against %d", got, len(sound))
	}
}

func TestCatalogue(t *testing.T) {
	text := Catalogue()
	for _, name := range Names() {
		held := Of(name)
		if !strings.Contains(text, name) {
			t.Fatalf("the catalogue does not list %s:\n%s", name, text)
		}
		if !strings.Contains(text, held.About) {
			t.Fatalf("the catalogue does not say what %s is:\n%s", name, text)
		}
	}
	if !strings.HasPrefix(text, "survey") {
		t.Fatalf("the catalogue reads:\n%s", text)
	}
}

func rows(data string) []string {
	var out []string
	for _, line := range strings.Split(strings.TrimRight(data, "\n"), "\n") {
		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "from") {
			continue
		}
		out = append(out, line)
	}
	return out
}

func legs(data string) int { return len(rows(data)) }
