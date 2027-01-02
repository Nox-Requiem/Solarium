package main

import (
	"fmt"
	"strings"
	"testing"
)

func drawn(l []Planet) string {
	var out []string
	for _, p := range l {
		if p.ID != earth {
			out = append(out, p.ID+"@"+p.At)
		}
	}
	return strings.Join(out, " ")
}

const usual = "sol-light@sun mercury@ venus@ terra-nova@ luna@terra-nova mars@ pallas@ jupitoria@ europa@jupitoria neptune@ tempest@neptune plutonia@ planet-x@"

func TestNoxLayout(t *testing.T) {
	for _, k := range kinds {
		if find(noxLayout(), k.id) < 0 || downloadPage(k.id) == "" {
			t.Error(k.id, "is missing")
		}
	}
	if downloadPage("other") != "" || downloadPage(earth) != "" {
		t.Error("a page for something else")
	}
	l, err := arranged(starters())
	if err != nil || drawn(l) != usual {
		t.Error("new:", drawn(l), err)
	}
	// rings and pictures chosen by hand go back to the usual ones
	l, err = arranged([]Planet{{ID: "sol-light", At: inMiddle}, {ID: "mercury", Look: Look{Ring: "copper"}}, {ID: "europa"}, {ID: "pallas", Look: Look{Icon: "rocky-crater"}}, {ID: earth}})
	if err != nil || drawn(l) != usual {
		t.Error("mixed:", drawn(l), err)
	}
	for _, p := range l {
		if p.Look != (Look{}) {
			t.Error(p.ID, p.Look)
		}
	}
}

func TestNoxKeepsTheRest(t *testing.T) {
	look := Look{Pic: "a.png", Ring: "gold"}
	l, err := arranged([]Planet{{ID: "game", Path: "X:/g.exe", At: inMiddle}, {ID: "jupitoria"}, {ID: "europa", At: "jupitoria"},
		{ID: "pictures", Name: "Pictures", Path: "X:/p.exe", Look: look}, {ID: "site", Path: "https://example.com", At: "pallas"}, {ID: "pallas"}, {ID: earth}})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"game", "pictures", "site"} {
		if find(l, id) < 0 {
			t.Error(id, "is gone")
		}
	}
	if p := l[find(l, "pictures")]; p.Look != look || p.Name != "Pictures" || p.Path != "X:/p.exe" {
		t.Error(p)
	}
	if l[find(l, "site")].At != "pallas" || count(l, inMiddle) != 1 || count(l, "") > maxOnRing {
		t.Error(drawn(l))
	}
	if again, err := arranged(l); err != nil || drawn(again) != drawn(l) {
		t.Errorf("a second time: %s, was %s", drawn(again), drawn(l))
	}
	// far too many: nothing is thrown away, it says so
	many := []Planet{{ID: earth}}
	for i := range 40 {
		many = append(many, Planet{ID: fmt.Sprint("p", i), Path: "X:/x.exe"})
	}
	if _, err := arranged(many); err == nil {
		t.Error("40 planets fit?")
	}
}
