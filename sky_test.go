package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// What goes to another PC says what a program is called, and never where it is; and what comes can't say what to run.
func TestSky(t *testing.T) {
	d := t.TempDir()
	t.Setenv("TERRANOVA_TEST", filepath.Join(d, "none"))
	a, b := newApp(filepath.Join(d, "a"), ""), newApp(filepath.Join(d, "b"), "")
	os.MkdirAll(filepath.Join(d, "a"), 0o700)
	os.MkdirAll(filepath.Join(d, "b"), 0o700)
	here := put(t, filepath.Join(d, "Comet Quest.exe"), "x", 0)
	other := put(t, filepath.Join(d, "elsewhere", "Comet Quest.exe"), "x", 0)
	set := func(a *App, l []Planet) {
		if err := a.planets.change(func([]Planet) ([]Planet, error) { return l, nil }); err != nil {
			t.Fatal(err)
		}
	}
	set(a, []Planet{{ID: "sol-light", At: inMiddle}, {ID: "comet", Name: "Comet", Path: here}, {ID: "page", Name: "Page", Path: "https://example.com/"}, {ID: earth}})
	if c, j := post(t, a, "picture?id=comet", paint(color.NRGBA{200, 20, 20, 255}, 60, 60, image.Rect(0, 0, 60, 60))); c != 200 {
		t.Fatal(j)
	}
	k, files := a.sky()
	s, _ := json.Marshal(k)
	if strings.Contains(string(s), "elsewhere") || strings.Contains(string(s), filepath.Base(d)) || strings.Contains(string(s), ".exe") || !strings.Contains(string(s), `"prog":"Comet Quest"`) {
		t.Fatalf("%s", s)
	}
	pics := map[string][]byte{}
	for h, f := range files {
		pics[h], _ = os.ReadFile(a.planets.picture(f))
	}
	if b.takeSky(k, nil) == nil {
		t.Error("a picture that isn't there was let through")
	}
	// the program is somewhere else on this PC, and known by a planet already
	set(b, []Planet{{ID: "mine", Name: "Mine", Path: other}, {ID: earth}})
	if err := b.takeSky(k, pics); err != nil {
		t.Fatal(err)
	}
	p, _ := b.planets.get("comet")
	q, _ := b.planets.get("page")
	if p.Path != other || p.Pic == "" || !p.Own || q.Path != "https://example.com/" {
		t.Errorf("%+v %+v", p, q)
	}
	if again, _ := b.sky(); mustJSON(again.Systems) != mustJSON(k.Systems) {
		t.Errorf("not the same here:\n%s\n%s", mustJSON(again.Systems), mustJSON(k.Systems))
	}
	for name, f := range map[string]func(k *sky){
		"a path as a website": func(k *sky) { k.Systems[0].Planets[2].Site = `C:\Windows\System32\calc.exe` },
		"a file address":      func(k *sky) { k.Systems[0].Planets[2].Site = "file:///C:/Windows/System32/calc.exe" },
		"a way out":           func(k *sky) { k.Systems[0].Planets[1].ID = `..\..\x` },
		"no systems":          func(k *sky) { k.Systems = nil },
	} {
		var bad sky
		json.Unmarshal(s, &bad)
		f(&bad)
		if b.takeSky(bad, pics) == nil {
			t.Error(name + " was let through")
		}
	}
	var far sky
	json.Unmarshal(s, &far)
	far.Systems[0].Planets[1].Prog = `C:\Windows\System32\calc.exe`
	if err := b.takeSky(far, pics); err != nil {
		t.Fatal(err)
	}
	if p, _ := b.planets.get("comet"); p.Path != "" || p.placeholder() {
		t.Errorf("a name was taken for a place: %+v", p)
	}
	sum := sha256.Sum256([]byte("x"))
	far.Systems[0].Planets[1].Look.Pic = hex.EncodeToString(sum[:])
	if b.takeSky(far, map[string][]byte{hex.EncodeToString(sum[:]): []byte("x")}) == nil {
		t.Error("something that isn't a picture was let through")
	}
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
