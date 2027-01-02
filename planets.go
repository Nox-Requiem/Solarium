package main

// The solar systems and their planets: in what order, what each planet opens, and how they look.

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	earth      = "earth" // Solarium itself: its settings. It always stays
	inMiddle   = "sun"
	maxOnRing  = 10 // planets round the sun; more go round another planet
	maxMoons   = 3
	maxName    = 32
	maxSystems = 24
)

var rings = []string{"silver", "gold", "copper", "red", "blue", "green", "violet", "black"}

// Planet is one body in the sky. Our own apps have their kind's id, and are looked for by Solarium.
type Planet struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"` // "" is the kind's own name
	At   string `json:"at,omitempty"`   // "sun" for the middle, a planet's id to go round it, "" for a ring
	Path string `json:"path,omitempty"` // what it opens, if it isn't one of our own apps: a file, or a website
	App  string `json:"app,omitempty"`  // the name of a program that's looked for; Path opens until it's found
	Said string `json:"said,omitempty"` // the name a website gave itself
	Prog string `json:"prog,omitempty"` // the program's name on the PC where it was chosen; other PCs look for it by that (sky.go)
	Look
}

// Look is the picture of a planet or a system.
type Look struct {
	Pic   string `json:"pic,omitempty"`   // a file in the pictures folder; "" is the kind's logo
	Icon  string `json:"icon,omitempty"`  // or one of the planets that come with Solarium
	Ring  string `json:"ring,omitempty"`  // the metal round the picture; "" is none
	Fill  bool   `json:"fill,omitempty"`  // the picture fills the whole disc
	Light bool   `json:"light,omitempty"` // a dark logo, which needs a light disc
	Own   bool   `json:"own,omitempty"`   // a picture someone chose, not an app's icon
}

func (p Planet) title() string {
	if p.Name != "" {
		return p.Name
	}
	if k := kindOf(p.ID); k != nil {
		return k.name
	}
	return "Solarium"
}

func (p Planet) builtIn() bool { return p.ID == earth || kindOf(p.ID) != nil }

// System is one sky full of planets. Without a picture of its own it looks like the app in its middle.
type System struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Look
	Planets []Planet `json:"planets"`
}

type universe struct {
	Systems []System `json:"systems"`
	Now     string   `json:"now"`               // the one that's shown
	Planets []Planet `json:"planets,omitempty"` // 1.3.0 had only one system
	Packs   []string `json:"packs,omitempty"`   // the ready-made planets that were added
	Welcome bool     `json:"welcome,omitempty"` // someone new, who hasn't put the welcome away yet
}

func (u *universe) at(id string) int {
	return slices.IndexFunc(u.Systems, func(x System) bool { return x.ID == id })
}
func (u *universe) here() *System { return &u.Systems[max(0, u.at(u.Now))] }

func (u universe) clone() universe {
	u.Systems = slices.Clone(u.Systems)
	for i := range u.Systems {
		u.Systems[i].Planets = slices.Clone(u.Systems[i].Planets)
	}
	return u
}

func (u *universe) uses(pic string) bool {
	return slices.ContainsFunc(u.Systems, func(x System) bool {
		return x.Pic == pic || slices.ContainsFunc(x.Planets, func(p Planet) bool { return p.Pic == pic })
	})
}

func (u *universe) pictures() (out []string) {
	for _, x := range u.Systems {
		out = append(out, x.Pic)
		for _, p := range x.Planets {
			out = append(out, p.Pic)
		}
	}
	return
}

// Planets keeps the systems in planets.json, and the pictures in the pictures folder.
type Planets struct {
	mu  sync.Mutex
	dir string
	u   universe
}

func openPlanets(dir string) *Planets {
	s := &Planets{dir: dir, u: load[universe](dir, "planets")}
	if len(s.u.Systems) == 0 {
		l := s.u.Planets
		if new := len(l) == 0 && !usedBefore(dir); new {
			l, s.u.Welcome = starters(), true
		} else if len(l) == 0 {
			l = firstFour()
		}
		defer func() { saveKept(dir, "planets", s.u) }() // the next start can't tell any more which it was
		s.u.Systems = []System{{ID: "first", Name: "Solar system", Planets: l}}
	}
	s.u.Planets = nil
	seen := map[string]bool{}
	for i := range s.u.Systems {
		x := &s.u.Systems[i]
		if x.ID == "" || seen[x.ID] {
			x.ID = newID(5)
		}
		seen[x.ID] = true
		var l []Planet
		for _, p := range x.Planets {
			if p.ID != "" && find(l, p.ID) < 0 {
				l = append(l, p)
			}
		}
		if find(l, earth) < 0 {
			l = append(l, Planet{ID: earth}) // Solarium is in every system
		}
		x.Planets = settle(l)
	}
	s.u.Now = s.u.here().ID
	return s
}

// usedBefore says whether an older Solarium, which opened only our own four apps, was used here.
func usedBefore(dir string) bool {
	if b, _ := os.ReadFile(filepath.Join(dir, "last-version")); newer(string(b), "1.4.9") {
		return false
	}
	for _, f := range []string{"terranova.json", "timer.json", "time.json", "last-version"} {
		if isFile(filepath.Join(dir, f)) {
			return true
		}
	}
	return false
}

// firstFour are the planets Solarium had before 1.5.0.
func firstFour() []Planet {
	return []Planet{{ID: "sol-light", At: inMiddle}, {ID: "mercury"}, {ID: earth}, {ID: "luna", At: earth}, {ID: "planet-x"}}
}

// joins gives an app that's new among ours a planet, once, beside our others: whoever removes it won't get it
// again, and whoever has none of our apps finds it in the list of apps to add instead. Planets that already open its
// program become it. Pallas goes beside the Earth, so that the asteroid belt lies between the inner and outer planets.
// Jupitoria takes the ring of Europa, Jupiter's moon, which then goes round it.
// Plutonia goes far out, on the ring just inside Planet X's. Mars goes just outside the Earth, inside the belt,
// and Venus just inside the Earth's ring. Terra Nova, the board, takes the place of the Earth, which no longer shows as
// a planet since 1.15.0, and with it what went round it: Luna. Neptuna goes just inside Plutonia, or else Planet X, and
// Tempest round it. Planets with their ids that a pack made before they were ours become ours, with our names and logos.
func (s *Planets) joins(id, exe string) error {
	mark := "joined-" + id
	if slices.Contains(s.everything().Packs, mark) {
		return nil
	}
	return s.changeAll(func(u *universe) error {
		if id == "terra-nova" {
			defer func() {
				for _, x := range u.Systems {
					if i := find(x.Planets, id); i >= 0 && x.Planets[i].At == "" {
						for m := range x.Planets {
							if x.Planets[m].At == earth {
								x.Planets[m].At = id
							}
						}
					}
				}
			}()
		}
		u.Packs = append(slices.Clone(u.Packs), mark)
		best, most, there := 0, 0, false
		for i, x := range u.Systems {
			if j := find(x.Planets, id); j >= 0 && x.Planets[j].App != "" {
				old := x.Planets[j]
				x.Planets[j] = Planet{ID: id, At: old.At}
				if !strings.EqualFold(old.Name, kindOf(id).name) && !slices.Contains(formerly[id], old.Name) {
					x.Planets[j].Name = old.Name
				}
			}
			if j := slices.IndexFunc(x.Planets, func(p Planet) bool { return p.Path != "" && strings.EqualFold(p.Path, exe) }); j >= 0 && find(x.Planets, id) < 0 {
				old := x.Planets[j]
				x.Planets[j] = Planet{ID: id, At: old.At}
				if !strings.EqualFold(old.Name, kindOf(id).name) && !slices.Contains(formerly[id], old.Name) {
					x.Planets[j].Name = old.Name
				}
				if old.Own || old.Icon != "" {
					x.Planets[j].Look = old.Look
				}
				for m := range x.Planets {
					if x.Planets[m].At == old.ID {
						x.Planets[m].At = id
					}
				}
			}
			there = there || find(x.Planets, id) >= 0
			n := 0
			for _, p := range x.Planets {
				if kindOf(p.ID) != nil {
					n++
				}
			}
			if n > most {
				best, most = i, n
			}
		}
		if most > 0 && !there && id == "jupitoria" {
			l := u.Systems[best].Planets
			if i := find(l, "europa"); i >= 0 && l[i].At == "" && count(l, "europa") == 0 {
				l[i].At = id
				u.Systems[best].Planets = slices.Insert(l, i, Planet{ID: id})
				return nil
			}
		}
		if most > 0 && !there {
			if l, err := with(u.Systems[best].Planets, Planet{ID: id}); err == nil { // or it's full, and it stays in the list
				if n := len(l) - 1; (id == "pallas" || id == "mars") && l[n].At == "" {
					after := find(l, earth)
					if m := find(l, "mars"); id == "pallas" && m > after && l[m].At == "" {
						after = m
					}
					l = slices.Insert(l[:n:n], after+1, l[n])
				} else if e := earthly(l); id == "venus" && l[n].At == "" && e >= 0 && l[e].At == "" {
					l = slices.Insert(l[:n:n], e, l[n])
				} else if e := find(l, earth); id == "terra-nova" && l[n].At == "" && e >= 0 {
					l = slices.Insert(l[:n:n], e, l[n])
				} else if x := find(l, "planet-x"); id == "plutonia" && l[n].At == "" && x >= 0 && l[x].At == "" {
					l = slices.Insert(l[:n:n], x, l[n])
				} else if id == "neptune" && l[n].At == "" {
					for _, far := range []string{"plutonia", "planet-x"} {
						if x := find(l, far); x >= 0 && l[x].At == "" {
							l = slices.Insert(l[:n:n], x, l[n])
							break
						}
					}
				} else if x := find(l, "neptune"); id == "tempest" && x >= 0 && l[x].At == "" && count(l, "neptune") < maxMoons {
					l[n].At = "neptune"
				}
				u.Systems[best].Planets = l
			}
		}
		return nil
	})
}

// earthly says where the Earth's place is: Terra Nova's, or else Solarium's own.
func earthly(l []Planet) int {
	if i := find(l, "terra-nova"); i >= 0 {
		return i
	}
	return find(l, earth)
}

const vacant = "Your app" // under a placeholder

// starters are placeholders for someone new, each to be given an app.
func starters() []Planet {
	p := func(icon, at string) Planet {
		return Planet{ID: newID(5), Name: vacant, At: at, Look: Look{Icon: icon}}
	}
	return []Planet{p("star-gold", inMiddle), p("rocky-desert", ""), {ID: earth, Look: Look{Icon: "sol-earth"}}, p("moon-pearl", earth), p("gas-blue", ""), p("gas-ringed", "")}
}

// placeholder says a planet doesn't open anything yet.
func (p Planet) placeholder() bool {
	return p.Path == "" && p.App == "" && p.Prog == "" && !p.builtIn()
}

func isIcon(name string) bool {
	_, err := webFS.ReadFile("web/img/planets/" + name + ".webp")
	return err == nil
}

func find(l []Planet, id string) int {
	return slices.IndexFunc(l, func(p Planet) bool { return p.ID == id })
}

func count(l []Planet, at string) (n int) {
	for _, p := range l {
		if p.At == at && p.ID != earth { // Solarium itself is the fire round them, and has no ring
			n++
		}
	}
	return
}

// settle puts right what can't be: two suns, or a moon of something that isn't a planet on a ring.
func settle(l []Planet) []Planet {
	sun := false
	for i := range l {
		if l[i].ID == earth || l[i].At == inMiddle && sun {
			l[i].At = ""
		}
		sun = sun || l[i].At == inMiddle
	}
	for i, p := range l {
		if p.At == "" || p.At == inMiddle {
			continue
		}
		if j := find(l, p.At); j < 0 || j == i || l[j].At != "" {
			l[i].At = ""
		}
	}
	return l
}

func (s *Planets) everything() universe {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.u.clone()
}

// all gives the planets of the system that's shown.
func (s *Planets) all() []Planet {
	u := s.everything()
	return u.here().Planets
}

func (s *Planets) get(id string) (Planet, bool) {
	l := s.all()
	if i := find(l, id); i >= 0 {
		return l[i], true
	}
	return Planet{}, false
}

var errGone = errors.New("That planet isn't there any more.")

// changeAll works on a copy, which only counts once it's saved. Pictures nothing uses any more go.
func (s *Planets) changeAll(fn func(u *universe) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := s.u.clone()
	if err := fn(&u); err != nil {
		return err
	}
	u.Now = u.here().ID
	for i := range u.Systems {
		u.Systems[i].Planets = settle(u.Systems[i].Planets)
	}
	if err := saveKept(s.dir, "planets", u); err != nil {
		return errors.New("Solarium couldn't save that. " + err.Error())
	}
	for _, pic := range s.u.pictures() {
		if pic != "" && !u.uses(pic) {
			os.Remove(s.picture(pic))
		}
	}
	s.u = u
	return nil
}

// change is changeAll for the planets of the system that's shown.
func (s *Planets) change(fn func(l []Planet) ([]Planet, error)) error {
	return s.changeAll(func(u *universe) (err error) {
		x := u.here()
		x.Planets, err = fn(x.Planets)
		return
	})
}

func (s *Planets) edit(id string, fn func(p *Planet) error) error {
	return s.change(func(l []Planet) ([]Planet, error) {
		i := find(l, id)
		if i < 0 {
			return nil, errGone
		}
		return l, fn(&l[i])
	})
}

func (s *Planets) add(p Planet) error {
	return s.change(func(l []Planet) ([]Planet, error) { return with(l, p) })
}

// with gives a new planet a ring of its own, or when there are plenty, a place round another planet.
func with(l []Planet, p Planet) ([]Planet, error) {
	if find(l, p.ID) >= 0 {
		return nil, errors.New("That one is already there.")
	}
	p.At = ""
	if count(l, "") >= maxOnRing {
		best := maxMoons
		for _, q := range l {
			if n := count(l, q.ID); q.At == "" && q.ID != earth && n < best {
				best, p.At = n, q.ID
			}
		}
		if p.At == "" {
			return nil, errors.New("This system is full. Remove a planet first.")
		}
	}
	return append(l, p), nil
}

// send moves a planet to another system, where it gets a ring.
func (s *Planets) send(id, to string) error {
	return s.changeAll(func(u *universe) error {
		x, j := u.here(), u.at(to)
		i := find(x.Planets, id)
		if i < 0 || j < 0 {
			return errGone
		}
		if id == earth || u.Systems[j].ID == x.ID {
			return errors.New("That isn't possible.")
		}
		l, err := with(u.Systems[j].Planets, x.Planets[i])
		if err != nil {
			return err
		}
		u.Systems[j].Planets = l
		x.Planets = slices.Delete(x.Planets, i, i+1)
		return nil
	})
}

// ---- systems

var errNoIcon = errors.New("Solarium doesn't have that planet.")

var errNoSystem = errors.New("That system isn't there any more.")

func (s *Planets) editSystem(id string, fn func(x *System) error) error {
	return s.changeAll(func(u *universe) error {
		i := u.at(id)
		if i < 0 {
			return errNoSystem
		}
		return fn(&u.Systems[i])
	})
}

// newSystem makes one with these planets, and shows it. Its Earth looks the way it does in the system shown now.
func (s *Planets) newSystem(l []Planet) (id string, err error) {
	id = newID(5)
	return id, s.changeAll(func(u *universe) error {
		if len(u.Systems) >= maxSystems {
			return errors.New("There are as many systems as fit. Remove one first.")
		}
		if i, from := find(l, earth), u.here().Planets; i >= 0 && l[i].Look == (Look{}) {
			if j := find(from, earth); j >= 0 {
				l[i].Look = from[j].Look
			}
		}
		u.Systems = append(u.Systems, System{ID: id, Name: "New system", Planets: l})
		u.Now = id
		return nil
	})
}

func (s *Planets) removeSystem(id string) error {
	return s.changeAll(func(u *universe) error {
		i := u.at(id)
		if i < 0 {
			return errNoSystem
		}
		if len(u.Systems) == 1 {
			return errors.New("There has to be one system.")
		}
		u.Systems = slices.Delete(u.Systems, i, i+1)
		if u.Now == id {
			u.Now = u.Systems[max(0, i-1)].ID
		}
		return nil
	})
}

func (a *App) systemsAPI(w http.ResponseWriter, r *http.Request, what string) bool {
	id := r.URL.Query().Get("id")
	var err error
	out := map[string]any{}
	switch what {
	case "system-new":
		l := []Planet{{ID: earth}}
		if r.URL.Query().Get("with") == "placeholders" {
			l = starters()
		}
		out["id"], err = a.planets.newSystem(l)
	case "system-fill": // our own apps in their places, placeholders for one that's still empty, or none
		err = a.planets.changeAll(func(u *universe) error {
			i := u.at(id)
			if i < 0 {
				return errNoSystem
			}
			x := &u.Systems[i]
			if r.URL.Query().Get("with") == "nox" {
				l, err := arranged(x.Planets)
				if err == nil {
					x.Planets = l
				}
				return err
			}
			x.Planets = slices.DeleteFunc(x.Planets, Planet.placeholder)
			if r.URL.Query().Get("with") == "placeholders" {
				if len(x.Planets) > 1 {
					return errors.New("This system has planets already.")
				}
				x.Planets = starters()
			}
			return nil
		})
	case "welcome": // seen
		err = a.planets.changeAll(func(u *universe) error { u.Welcome = false; return nil })
	case "system-icon":
		name := r.URL.Query().Get("name")
		if !isIcon(name) {
			err = errNoIcon
			break
		}
		err = a.planets.editSystem(id, func(x *System) error { x.Look = Look{Icon: name}; return nil })
	case "system-go":
		err = a.planets.changeAll(func(u *universe) error {
			if u.at(id) < 0 {
				return errNoSystem
			}
			u.Now = id
			return nil
		})
	case "system-remove":
		err = a.planets.removeSystem(id)
	case "system-name":
		var name string
		if name, err = readName(r); err == nil && name == "" {
			err = errors.New("It needs a name.")
		}
		if err == nil {
			err = a.planets.editSystem(id, func(x *System) error { x.Name = name; return nil })
		}
	case "system-ring":
		c := r.URL.Query().Get("color")
		if c != "" && !slices.Contains(rings, c) {
			err = errors.New("Solarium doesn't know that color.")
			break
		}
		err = a.planets.editSystem(id, func(x *System) error { x.Ring = c; return nil })
	case "system-picture":
		var m image.Image
		if m, err = readPicture(r); err == nil {
			err = a.planets.editSystem(id, func(x *System) error { return a.planets.dress(&x.Look, x.ID, m) })
		}
	case "system-own-picture": // its sun's again
		err = a.planets.editSystem(id, func(x *System) error { x.Look = Look{}; return nil })
	default:
		return false
	}
	if err != nil {
		fail(w, 400, err.Error())
		return true
	}
	a.changed()
	reply(w, 200, out)
	return true
}

// shown says how a planet looks, for the window: one of our own logos, or a picture kept here.
func (p Planet) shown() map[string]any {
	pic := ""
	switch {
	case p.Pic != "" || p.Icon != "":
		return p.Look.shown()
	case p.ID == earth:
		pic = "img/solarium.webp"
	case kindOf(p.ID) != nil:
		pic = "img/" + p.ID + ".webp"
	}
	m := p.Look.shown()
	m["pic"] = pic
	if c := usualRing[p.ID]; c != "" && p.Ring == "" {
		m["ring"], m["usual"] = c, true
	}
	return m
}

// usualRing is the metal round those of our logos that have none of their own, until another is chosen.
var usualRing = map[string]string{"terra-nova": "black"} // as on the website

const noRing = "none" // somebody took the usual one away

func (l Look) shown() map[string]any {
	if l.Ring == noRing {
		l.Ring = ""
	}
	m := map[string]any{"pic": "", "ring": l.Ring, "fill": l.Fill, "light": l.Light, "ownPicture": l.Pic == "" && l.Icon == "", "icon": l.Icon}
	if l.Icon != "" {
		m["pic"] = "img/planets/" + l.Icon + ".webp"
	} else if l.Pic != "" {
		m["pic"] = "/api/planet-picture?v=" + l.Pic
	}
	return m
}

func (a *App) systemState() (out []map[string]any) {
	u := a.planets.everything()
	for _, x := range u.Systems {
		m := x.Look.shown()
		if i := slices.IndexFunc(x.Planets, func(p Planet) bool { return p.At == inMiddle }); x.Pic == "" && x.Icon == "" {
			m = map[string]any{"pic": "", "ring": "gold", "fill": false, "light": false} // the first letter of its name
			if i >= 0 {
				m = x.Planets[i].shown()
				m["letter"] = x.Planets[i].title()
			}
			m["ownPicture"] = true
		}
		m["id"], m["name"], m["now"], m["count"] = x.ID, x.Name, x.ID == u.Now, len(x.Planets)-1
		m["unused"] = !slices.ContainsFunc(x.Planets, func(p Planet) bool { return p.ID != earth && !p.placeholder() })
		out = append(out, m)
	}
	return
}

func (s *Planets) remove(id string) error {
	return s.change(func(l []Planet) ([]Planet, error) {
		i := find(l, id)
		if i < 0 {
			return nil, errGone
		}
		if id == earth {
			return nil, errors.New("The fire is Solarium itself, so it stays.")
		}
		return slices.Delete(l, i, i+1), nil
	})
}

// place puts a planet in the middle, on a ring, or round another planet. What was in the middle gets
// the ring this one left, and moons of a planet that leaves its ring get rings too.
func (s *Planets) place(id, at string) error {
	return s.change(func(l []Planet) ([]Planet, error) {
		i := find(l, id)
		if i < 0 {
			return nil, errGone
		}
		if l[i].At == at {
			return l, nil
		}
		if id == earth {
			return nil, errors.New("The fire stays round the whole system.")
		}
		if at != "" && at != inMiddle {
			if j := find(l, at); j < 0 || l[j].At != "" || j == i {
				return nil, errGone
			}
			if count(l, at) >= maxMoons {
				return nil, errors.New("That planet has enough moons.")
			}
		}
		if at == inMiddle {
			if j := slices.IndexFunc(l, func(p Planet) bool { return p.At == inMiddle }); j >= 0 {
				l[j].At = l[i].At
				l[i], l[j] = l[j], l[i]
				i = j
			}
		}
		l[i].At = at
		if count(settle(slices.Clone(l)), "") > maxOnRing {
			return nil, errors.New("The rings are full. Remove a planet first, or let it go round another one.")
		}
		return l, nil
	})
}

// step moves a planet one place nearer the sun or farther out, among those that go round the same thing.
func (s *Planets) step(id string, by int) error {
	return s.change(func(l []Planet) ([]Planet, error) {
		i := find(l, id)
		if i < 0 {
			return nil, errGone
		}
		for j := i + by; j >= 0 && j < len(l); j += by {
			if l[j].At == l[i].At && l[j].ID != earth { // the fire has no place among them
				l[i], l[j] = l[j], l[i]
				break
			}
		}
		return l, nil
	})
}

// ---- pictures

func (s *Planets) picture(name string) string {
	return filepath.Join(s.dir, "pictures", filepath.Base(name))
}

// dress gives a planet this picture; nil leaves it with only the first letter of its name.
func (s *Planets) dress(p *Look, id string, m image.Image) error {
	p.Pic, p.Icon, p.Fill, p.Light, p.Own = "", "", false, false, false
	if m == nil {
		if p.Ring == "" {
			p.Ring = "silver"
		}
		return nil
	}
	l := study(m)
	if l.img == nil {
		return errors.New("That picture is empty.")
	}
	var b bytes.Buffer
	if err := png.Encode(&b, l.img); err != nil {
		return err
	}
	name := id + "-" + newID(4) + ".png"
	if err := os.MkdirAll(filepath.Join(s.dir, "pictures"), 0o700); err != nil {
		return err
	}
	if err := swapIn(s.picture(name), b.Bytes()); err != nil {
		return errors.New("Solarium couldn't save the picture. " + err.Error())
	}
	p.Pic, p.Fill, p.Light = name, l.fill, l.light
	if p.Ring == "" {
		p.Ring = l.ring
	}
	return nil
}

type looks struct {
	img         *image.NRGBA
	fill, light bool
	ring        string
}

// study cuts the empty edge off a picture, and says whether it fills a round disc, whether it's too dark
// for a dark one, and which metal suits its colors.
func study(m image.Image) (l looks) {
	b := m.Bounds()
	src := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	box := image.Rectangle{}
	for y := range b.Dy() {
		for x := range b.Dx() {
			c := src.ColorModel().Convert(m.At(b.Min.X+x, b.Min.Y+y))
			src.Set(x, y, c)
			if src.Pix[src.PixOffset(x, y)+3] > 12 {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if box.Empty() {
		return
	}
	n := max(box.Dx(), box.Dy())
	l.img = image.NewNRGBA(image.Rect(0, 0, n, n))
	ox, oy := (n-box.Dx())/2, (n-box.Dy())/2
	var solid, round, bright, seen float64
	var hues [12]float64
	var vivid float64
	for y := range box.Dy() {
		for x := range box.Dx() {
			i, o := src.PixOffset(box.Min.X+x, box.Min.Y+y), l.img.PixOffset(ox+x, oy+y)
			copy(l.img.Pix[o:o+4], src.Pix[i:i+4])
		}
	}
	mid := float64(n-1) / 2
	for y := range n {
		for x := range n {
			q := l.img.Pix[l.img.PixOffset(x, y):]
			r, g, b, a := float64(q[0])/255, float64(q[1])/255, float64(q[2])/255, float64(q[3])/255
			dx, dy := float64(x)-mid, float64(y)-mid
			if dx*dx+dy*dy < mid*mid*.92 {
				round++
				solid += a
			}
			seen += a
			bright += a * (.3*r + .6*g + .1*b)
			hi, lo := max(r, g, b), min(r, g, b)
			if d := hi - lo; d > .15 {
				h := 0.
				switch hi {
				case r:
					h = (g - b) / d
				case g:
					h = 2 + (b-r)/d
				default:
					h = 4 + (r-g)/d
				}
				hues[(int(h*2+12.5))%12] += a * d // 0 red, 1 orange, 2 yellow, 4 green, 6 cyan, 8 blue, 10 magenta
				vivid += a * d
			}
		}
	}
	l.fill = solid > .97*round
	l.light = !l.fill && bright < .22*seen
	l.ring = "silver"
	if vivid > .08*seen {
		best := 0
		for i := range hues {
			if hues[i] > hues[best] {
				best = i
			}
		}
		l.ring = [12]string{"red", "copper", "gold", "green", "green", "green", "blue", "blue", "blue", "violet", "violet", "red"}[best]
	}
	return
}

// ---- programs to choose from

type program struct{ name, path string }

var (
	runs      = regexp.MustCompile(`(?i)\.(exe|lnk|url|bat|cmd|appref-ms)$`)
	noProgram = regexp.MustCompile(`(?i)\b(uninstall\w*|deinstall\w*|read ?me|manual|documentation|release notes|what's new|license|website|web site|homepage|faqs?|help)\b`)
	document  = regexp.MustCompile(`(?i)\.(txt|html?|chm|pdf|rtf|url|md|ini|log)$`)
	webLink   = regexp.MustCompile(`(?im)^URL=\s*(https?|file):`)
	addsTwo   = regexp.MustCompile(`(?i)( - (shortcut|copy))?( \(\d+\))?\.[a-z-]+$`)
)

const storeApp = `shell:AppsFolder\` // how Windows names apps from its store

func there(path string) bool {
	return isSite(path) || strings.HasPrefix(path, storeApp) || isFile(path)
}

func nameOf(path string) string {
	if isSite(path) {
		return siteName(path)
	}
	return addsTwo.ReplaceAllString(filepath.Base(path), "")
}

// shortcuts lists the programs in Start menu folders: not their manuals and uninstallers.
func shortcuts(dirs []string) (out []program) {
	for _, d := range dirs {
		filepath.WalkDir(d, func(path string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() || !runs.MatchString(path) || noProgram.MatchString(nameOf(path)) {
				return nil
			}
			if strings.EqualFold(filepath.Ext(path), ".url") { // games have these; so do web pages
				if b, err := os.ReadFile(path); err != nil || webLink.Match(b) {
					return nil
				}
			}
			out = append(out, program{nameOf(path), path})
			return nil
		})
	}
	return
}

// inTime runs fn, but doesn't wait for it longer than this: Windows can get stuck on an app that's broken.
func inTime[T any](most time.Duration, fn func() T) (v T, ok bool) {
	c := make(chan T, 1)
	go func() { c <- fn() }()
	select {
	case v = <-c:
		return v, true
	case <-time.After(most):
		return v, false
	}
}

// tidyList sorts by name and drops doubles; the first of the same name stays.
func tidyList(l []program) []program {
	slices.SortStableFunc(l, func(a, b program) int { return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name)) })
	return slices.CompactFunc(l, func(a, b program) bool { return strings.EqualFold(a.name, b.name) })
}

// ---- what the window asks for

func (a *App) planetsAPI(w http.ResponseWriter, r *http.Request, what string) bool {
	q := r.URL.Query()
	id := q.Get("id")
	var err error
	out := map[string]any{}
	switch what {
	case "programs":
		l := tidyList(programs())
		a.mu.Lock()
		a.programs = map[string]program{}
		shown := []map[string]string{}
		for _, p := range l {
			n := newID(6)
			a.programs[n] = p
			shown = append(shown, map[string]string{"id": n, "name": p.name})
		}
		a.mu.Unlock()
		out["programs"] = shown
	case "add": // one of our own, one from the list, or a file still to be chosen
		if k := kindOf(q.Get("app")); k != nil {
			err = a.planets.add(Planet{ID: k.id})
			out["id"] = k.id
			break
		}
		a.mu.Lock()
		p, ok := a.programs[q.Get("program")]
		a.mu.Unlock()
		if q.Has("site") {
			if p.path, err = siteOf(q.Get("site")); err != nil {
				break
			}
			p.name = nameOf(p.path)
		} else if !ok {
			if p.path, err = a.ask("Which app should the new planet open?", ""); err != nil {
				break
			}
			if p.path == "" {
				out["cancelled"] = true
				break
			}
			p.name = nameOf(p.path)
		}
		out["id"], err = a.addProgram(p)
	case "download": // the page of one of our own apps, in the browser
		page := downloadPage(id)
		if page == "" {
			err = errGone
			break
		}
		err = launch(page)
	case "choose":
		a.mu.Lock()
		p := a.programs[q.Get("program")]
		a.mu.Unlock()
		if k := kindOf(q.Get("app")); k != nil {
			err = a.become(id, k, out)
		} else if q.Has("site") {
			var s string
			if s, err = siteOf(q.Get("site")); err == nil {
				err = a.choose(id, s, nameOf(s), out)
			}
		} else {
			err = a.choose(id, p.path, p.name, out)
		}
	case "remove":
		err = a.planets.remove(id)
	case "place":
		err = a.planets.place(id, q.Get("at"))
	case "send":
		err = a.planets.send(id, q.Get("to"))
	case "step":
		by := 1
		if q.Get("by") == "-1" {
			by = -1
		}
		err = a.planets.step(id, by)
	case "name":
		var name string
		if name, err = readName(r); err != nil {
			break
		}
		err = a.planets.edit(id, func(p *Planet) error {
			if name == "" && !p.builtIn() {
				return errors.New("It needs a name.")
			}
			p.Name = name
			return nil
		})
	case "ring":
		c := q.Get("color")
		if c != "" && !slices.Contains(rings, c) {
			err = errors.New("Solarium doesn't know that color.")
			break
		}
		err = a.planets.edit(id, func(p *Planet) error {
			if c == "" && p.Pic == "" && p.Icon == "" && !p.builtIn() {
				return errors.New("Without a picture it needs a ring.")
			}
			if p.Ring = c; c == "" && p.Pic == "" && p.Icon == "" && usualRing[id] != "" {
				p.Ring = noRing
			}
			return nil
		})
	case "picture":
		var m image.Image
		if m, err = readPicture(r); err == nil {
			err = a.planets.edit(id, func(p *Planet) error {
				err := a.planets.dress(&p.Look, p.ID, m)
				p.Own = true
				return err
			})
		}
	case "icon":
		name := q.Get("name")
		if !isIcon(name) {
			err = errNoIcon
			break
		}
		err = a.planets.edit(id, func(p *Planet) error { p.Look = Look{Icon: name}; return nil })
	case "own-picture": // back to the app's own
		var icon image.Image
		if p, ok := a.planets.get(id); ok && p.App != "" && !p.builtIn() {
			at := a.store.get(p.lookedFor().id).Path
			if !isFile(at) {
				err = errors.New(p.App + " isn't on this PC yet.")
				break
			}
			icon = iconOf(at)
		} else if ok && !p.builtIn() { // first, as a website may take a while
			if _, icon = faceOf(p.Path); icon == nil && isSite(p.Path) {
				err = errors.New("That website has no icon that's large enough. Choose a planet or your own picture.")
				break
			}
		}
		err = a.planets.edit(id, func(p *Planet) error {
			p.Ring = ""
			if p.builtIn() {
				p.Look = Look{}
				return nil
			}
			return a.planets.dress(&p.Look, p.ID, icon)
		})
	default:
		return false
	}
	if err != nil {
		fail(w, 400, err.Error())
		return true
	}
	if what != "programs" {
		a.changed()
	}
	reply(w, 200, out)
	return true
}

func readName(r *http.Request) (string, error) {
	b, _ := io.ReadAll(io.LimitReader(r.Body, 1000))
	name := strings.Join(strings.Fields(string(b)), " ")
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) > maxName {
		return "", errors.New("That name is too long.")
	}
	return name, nil
}

func readPicture(r *http.Request) (image.Image, error) {
	b, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	bad := errors.New("Solarium can't read that picture.")
	if c, err := png.DecodeConfig(bytes.NewReader(b)); err != nil || c.Width > 1024 || c.Height > 1024 { // the window makes them smaller first
		return nil, bad
	}
	m, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, bad
	}
	return m, nil
}

// pictures gives the window a planet's picture, or a program's icon for the list.
func (a *App) pictures(w http.ResponseWriter, r *http.Request, what string) {
	if what == "planet-picture" {
		u, pic := a.planets.everything(), r.URL.Query().Get("v")
		if pic == "" || !u.uses(pic) {
			http.NotFound(w, r)
			return
		}
		b, err := os.ReadFile(a.planets.picture(pic))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable") // a new picture has a new address
		w.Write(b)
		return
	}
	a.mu.Lock()
	p := a.programs[r.URL.Query().Get("program")]
	a.mu.Unlock()
	var m image.Image
	if p.path != "" {
		m, _ = inTime(8*time.Second, func() image.Image { return iconOf(p.path) })
	}
	if m == nil {
		w.WriteHeader(204)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	png.Encode(w, m)
}

// ask has Windows show its file chooser. "" means it was closed.
func (a *App) ask(title, now string) (string, error) {
	a.mu.Lock()
	a.busy++
	a.mu.Unlock()
	p := pickFile(title, now, "Apps and shortcuts", "*.exe;*.lnk;*.url;*.bat;*.cmd;*.appref-ms")
	a.mu.Lock()
	a.busy--
	a.seen = time.Now()
	a.mu.Unlock()
	if p != "" && (!runs.MatchString(p) || !isFile(p)) {
		return "", errors.New("That isn't an app. Pick a program (.exe) or a shortcut.")
	}
	return p, nil
}

// ours says which of our own apps a program is, if any.
func ours(path string) *kind {
	if isSite(path) {
		return nil
	}
	if t, args := target(path); t != "" && args == "" {
		path = t
	}
	for i, k := range kinds {
		if k.file.MatchString(filepath.Base(path)) {
			if yes, _ := k.is(path); yes {
				return &kinds[i]
			}
		}
	}
	return nil
}

func (a *App) addProgram(p program) (string, error) {
	if k := ours(p.path); k != nil {
		if _, have := a.planets.get(k.id); have {
			return "", errors.New(k.name + " is already in this system.")
		}
		return k.id, a.planets.add(Planet{ID: k.id})
	}
	n := Planet{ID: newID(5), Name: short(p.name), Path: p.path}
	if !isSite(p.path) {
		n.Prog = p.name
	}
	said, icon := faceOf(p.path)
	if said != "" {
		n.Said = short(said)
		n.Name = n.Said
	}
	if icon == nil && isSite(p.path) {
		n.Icon = anotherPlanet(a.planets.all())
	} else if err := a.planets.dress(&n.Look, n.ID, icon); err != nil {
		if err = a.planets.dress(&n.Look, n.ID, nil); err != nil {
			return "", err
		}
	}
	err := a.planets.add(n)
	if err != nil && n.Pic != "" {
		os.Remove(a.planets.picture(n.Pic))
	}
	return n.ID, err
}

func short(s string) string {
	if r := []rune(s); len(r) > maxName {
		return strings.TrimSpace(string(r[:maxName]))
	}
	return s
}

// choose changes what a planet opens. One of our own apps stays itself when it's given another copy of
// that app; given anything else, it becomes a planet for that.
func (a *App) choose(id, path, name string, out map[string]any) error {
	p, ok := a.planets.get(id)
	if !ok || id == earth {
		return errGone
	}
	k, now := kindOf(id), p.Path
	if k != nil {
		now = a.store.get(id).Path
	}
	if path == "" {
		var err error
		if path, err = a.ask("What should "+p.title()+" open?", now); err != nil {
			return err
		}
		name = nameOf(path)
	}
	out["id"], out["cancelled"] = id, path == ""
	if path == "" {
		return nil
	}
	same := k
	if same == nil {
		same = p.lookedFor()
	}
	if same != nil {
		exe := path
		if t, args := target(path); t != "" && args == "" {
			exe = t
		}
		if same.file.MatchString(filepath.Base(exe)) {
			return a.store.set(same.id, place{exe, true})
		}
	}
	if k := ours(path); k != nil && k.id != id {
		return a.become(id, k, out)
	}
	n := Planet{ID: id, Name: p.Name, Path: path, At: p.At}
	if !isSite(path) {
		n.Prog = name
	}
	if k == nil && p.Prog != "" && p.Path == "" && !isSite(path) { // it came from another PC, and this is where the program is here
		n.Name, n.Prog, n.Look = p.Name, p.Prog, p.Look
		out["id"] = id
		return a.swapFor(id, n)
	}
	if k != nil {
		n.ID = newID(5)
	}
	said, icon := "", image.Image(nil)
	if keeps := p.Icon != "" || p.Own; isSite(path) || !keeps {
		said, icon = faceOf(path)
	}
	n.Said = short(said)
	if said != "" {
		name = said
	}
	if p.Name == "" || p.Name == vacant || p.Said != "" && p.Name == p.Said || !p.builtIn() && strings.EqualFold(p.Name, short(nameOf(p.Path))) {
		n.Name = short(name) // it had its app's name, so it gets the new one's
	}
	if p.Icon != "" || p.Own { // a look that was chosen stays
		n.Look = p.Look
	} else if icon == nil && isSite(path) {
		n.Icon = anotherPlanet(a.planets.all())
	} else if a.planets.dress(&n.Look, n.ID, icon) != nil {
		a.planets.dress(&n.Look, n.ID, nil)
	}
	out["id"] = n.ID
	return a.swapFor(id, n)
}

// become makes a planet one of our own apps.
func (a *App) become(id string, k *kind, out map[string]any) error {
	if _, have := a.planets.get(k.id); have {
		return errors.New(k.name + " is already in this system.")
	}
	p, ok := a.planets.get(id)
	if !ok || id == earth {
		return errGone
	}
	out["id"] = k.id
	return a.swapFor(id, Planet{ID: k.id, At: p.At})
}

func (a *App) swapFor(id string, n Planet) error {
	return a.planets.change(func(l []Planet) ([]Planet, error) {
		i := find(l, id)
		if i < 0 {
			return nil, errGone
		}
		l[i] = n
		for j := range l {
			if l[j].At == id {
				l[j].At = n.ID
			}
		}
		return l, nil
	})
}

func (a *App) planetState() (list []map[string]any, left []map[string]string) {
	left = []map[string]string{}
	all := a.planets.all()
	for _, p := range all {
		m := p.shown()
		m["id"], m["name"], m["at"], m["builtIn"] = p.ID, p.title(), p.At, p.builtIn()
		k := kindOf(p.ID)
		switch {
		case p.ID == earth:
			m["about"], m["found"] = "Settings", true
		case k != nil:
			at := a.store.get(k.id).Path
			m["about"], m["path"], m["found"], m["looked"] = k.about, at, isFile(at), true
		case p.App != "":
			at := a.store.get(p.lookedFor().id).Path
			m["about"], m["path"], m["found"], m["looked"] = "Open "+p.title(), at, isFile(at), true
			if !isFile(at) && p.Path != "" {
				m["about"], m["path"], m["found"] = "Open the page of "+p.title()+", until its app is on this PC", p.Path, true
			}
		case p.placeholder():
			m["about"], m["found"], m["placeholder"] = "A placeholder. Click to choose the app or website it opens.", true, true
		default:
			m["about"], m["path"], m["found"] = "Open "+p.title(), p.Path, there(p.Path)
			m["site"] = isSite(p.Path)
			if strings.HasPrefix(p.Path, storeApp) {
				m["path"] = "From the Microsoft Store"
			}
		}
		list = append(list, m)
	}
	for _, k := range kinds {
		if find(all, k.id) < 0 && isFile(a.store.get(k.id).Path) {
			left = append(left, map[string]string{"id": k.id, "name": k.name, "about": k.about})
		}
	}
	return
}
