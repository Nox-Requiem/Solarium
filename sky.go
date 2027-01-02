package main

// The same solar systems on someone's other PCs, through Gravity (web/gravity.js and web/skies.js). What goes along is how
// it all looks, the addresses of websites, and the names of programs. Never where a program is: every PC looks for it
// itself, so nothing that came from elsewhere can say what is run here.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type skyLook struct {
	Pic   string `json:"pic,omitempty"` // the SHA-256 of the picture, which goes by itself
	Icon  string `json:"icon,omitempty"`
	Ring  string `json:"ring,omitempty"`
	Fill  bool   `json:"fill,omitempty"`
	Light bool   `json:"light,omitempty"`
	Own   bool   `json:"own,omitempty"`
}

type skyPlanet struct {
	ID   string  `json:"id"`
	Name string  `json:"name,omitempty"`
	At   string  `json:"at,omitempty"`
	Site string  `json:"site,omitempty"` // a website
	Prog string  `json:"prog,omitempty"` // or the name of a program
	App  string  `json:"app,omitempty"`  // as in Planet
	Said string  `json:"said,omitempty"`
	Look skyLook `json:"look"`
}

type skySystem struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Look    skyLook     `json:"look"`
	Planets []skyPlanet `json:"planets"`
}

type sky struct {
	V       int         `json:"v"`
	Systems []skySystem `json:"systems"`
	Joined  []string    `json:"joined"` // our apps that have had their planet, so that a removed one stays away
}

var (
	skyID  = regexp.MustCompile(`^[A-Za-z0-9-]{1,40}$`)
	skySum = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

const maxPlanets = maxOnRing * (maxMoons + 1) * 2

// progName is the name by which other PCs look for what a planet opens.
func (p Planet) progName() string {
	switch {
	case p.Prog != "":
		return p.Prog
	case p.Path == "" || isSite(p.Path) || p.App != "":
		return ""
	case strings.HasPrefix(p.Path, storeApp):
		return p.Name
	}
	return nameOf(p.Path)
}

// sky describes everything here for other PCs, and says which file each picture is in.
func (a *App) sky() (out sky, files map[string]string) {
	files = map[string]string{}
	u := a.planets.everything()
	look := func(l Look) skyLook {
		v := skyLook{Icon: l.Icon, Ring: l.Ring, Fill: l.Fill, Light: l.Light, Own: l.Own}
		if l.Pic != "" {
			if b, err := os.ReadFile(a.planets.picture(l.Pic)); err == nil {
				h := sha256.Sum256(b)
				v.Pic = hex.EncodeToString(h[:])
				files[v.Pic] = l.Pic
			}
		}
		return v
	}
	out.V, out.Joined = 1, []string{}
	for _, m := range u.Packs {
		if strings.HasPrefix(m, "joined-") {
			out.Joined = append(out.Joined, m)
		}
	}
	slices.Sort(out.Joined)
	for _, x := range u.Systems {
		s := skySystem{ID: x.ID, Name: x.Name, Look: look(x.Look), Planets: []skyPlanet{}}
		for _, p := range x.Planets {
			q := skyPlanet{ID: p.ID, Name: p.Name, At: p.At, App: p.App, Said: p.Said, Prog: p.progName(), Look: look(p.Look)}
			if isSite(p.Path) {
				q.Site = p.Path
			}
			s.Planets = append(s.Planets, q)
		}
		out.Systems = append(out.Systems, s)
	}
	return
}

var errBadSky = errors.New("Solarium couldn't read what came from your other PC.")

func (l skyLook) good() bool {
	return (l.Pic == "" || skySum.MatchString(l.Pic)) && (l.Ring == "" || l.Ring == noRing || slices.Contains(rings, l.Ring))
}

func goodName(s string, most int) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= most && !strings.ContainsAny(s, "\n\r\x00")
}

func (k sky) good() bool {
	if len(k.Systems) == 0 || len(k.Systems) > maxSystems {
		return false
	}
	for _, x := range k.Systems {
		if !skyID.MatchString(x.ID) || !goodName(x.Name, maxName) || !x.Look.good() || len(x.Planets) > maxPlanets {
			return false
		}
		for _, p := range x.Planets {
			if !skyID.MatchString(p.ID) || p.At != "" && !skyID.MatchString(p.At) || !goodName(p.Name, maxName) || !goodName(p.Said, maxName) || !goodName(p.Prog, 200) || p.App != "" && !appName.MatchString(p.App) || !p.Look.good() {
				return false
			}
			if p.Site != "" {
				if s, err := siteOf(p.Site); err != nil || !isSite(s) {
					return false
				}
			}
		}
	}
	return true
}

// takeSky puts what came from another PC in place of what's here. Programs this PC knows already stay where they are.
func (a *App) takeSky(k sky, pics map[string][]byte) error {
	if !k.good() {
		return errBadSky
	}
	for h, b := range pics {
		sum := sha256.Sum256(b)
		if c, err := png.DecodeConfig(bytes.NewReader(b)); err != nil || c.Width > 1024 || c.Height > 1024 || hex.EncodeToString(sum[:]) != h {
			return errBadSky
		}
	}
	_, files := a.sky()
	was := a.planets.everything()
	// where a program is on this PC: known from a planet here, or else by its name in the Start menu
	at := map[string]string{}
	for _, x := range was.Systems {
		for _, p := range x.Planets {
			if n := strings.ToLower(p.progName()); n != "" && p.Path != "" && at[n] == "" {
				at[n] = p.Path
			}
		}
	}
	need := false
	for _, x := range k.Systems {
		for _, p := range x.Planets {
			need = need || p.Prog != "" && at[strings.ToLower(p.Prog)] == ""
		}
	}
	if need {
		l, _ := inTime(20*time.Second, programs)
		for _, p := range l {
			if n := strings.ToLower(p.name); at[n] == "" {
				at[n] = p.path
			}
		}
	}
	made := []string{}
	look := func(l skyLook, id string) (Look, error) {
		v := Look{Icon: l.Icon, Ring: l.Ring, Fill: l.Fill, Light: l.Light, Own: l.Own}
		if l.Icon != "" && !isIcon(l.Icon) {
			v.Icon = "moon-pearl" // from a newer Solarium
		}
		if l.Pic == "" || v.Icon != "" {
			return v, nil
		}
		if f := files[l.Pic]; f != "" && strings.HasPrefix(f, id+"-") {
			v.Pic = f
			return v, nil
		}
		b := pics[l.Pic]
		if f := files[l.Pic]; b == nil && f != "" {
			b, _ = os.ReadFile(a.planets.picture(f))
		}
		if b == nil {
			return v, errBadSky
		}
		v.Pic = id + "-" + newID(4) + ".png"
		if err := os.MkdirAll(filepath.Join(a.planets.dir, "pictures"), 0o700); err != nil {
			return v, err
		}
		made = append(made, v.Pic)
		return v, swapIn(a.planets.picture(v.Pic), b)
	}
	var l []System
	var err error
	for _, x := range k.Systems {
		s := System{ID: x.ID, Name: x.Name}
		if s.Look, err = look(x.Look, x.ID); err != nil {
			break
		}
		for _, p := range x.Planets {
			if find(s.Planets, p.ID) >= 0 {
				continue
			}
			q := Planet{ID: p.ID, Name: p.Name, At: p.At, Said: p.Said, App: p.App}
			if !q.builtIn() {
				q.Path, q.Prog = p.Site, p.Prog
				if p.Site == "" && p.Prog != "" {
					q.Path = at[strings.ToLower(p.Prog)]
				}
			}
			if q.Look, err = look(p.Look, p.ID); err != nil {
				break
			}
			s.Planets = append(s.Planets, q)
		}
		if err != nil {
			break
		}
		if find(s.Planets, earth) < 0 {
			s.Planets = append(s.Planets, Planet{ID: earth})
		}
		l = append(l, s)
	}
	if err == nil {
		err = a.planets.changeAll(func(u *universe) error {
			u.Systems, u.Welcome = l, false
			u.Packs = slices.Clone(u.Packs)
			for _, m := range k.Joined {
				if id, ok := strings.CutPrefix(m, "joined-"); ok && kindOf(id) != nil && !slices.Contains(u.Packs, m) {
					u.Packs = append(u.Packs, m)
				}
			}
			return nil
		})
	}
	if err != nil {
		for _, f := range made {
			os.Remove(a.planets.picture(f))
		}
	}
	return err
}

// skyAPI is for gravity.js and skies.js.
func (a *App) skyAPI(w http.ResponseWriter, r *http.Request, what string) bool {
	var err error
	switch what {
	case "net": // to the home server
		passOn(w, r)
		return true
	case "find-home":
		ctx, stop := context.WithTimeout(r.Context(), 1200*time.Millisecond)
		defer stop()
		reply(w, 200, map[string]any{"found": findServers(ctx)})
		return true
	case "gravity": // what gravity.js keeps: where the home server is, the secret words, what both know
		v := load[map[string]any](a.planets.dir, "gravity")
		if v == nil {
			v = map[string]any{}
		}
		reply(w, 200, v)
		return true
	case "gravity-keep":
		var v map[string]any
		if err = json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<20)).Decode(&v); err == nil {
			err = save(a.planets.dir, "gravity", v)
		}
	case "sky":
		k, files := a.sky()
		reply(w, 200, map[string]any{"sky": k, "files": files, "fire": a.choices.fire()})
		return true
	case "sky-take":
		var v struct {
			Sky  sky
			Pics map[string]string
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<20)).Decode(&v) != nil {
			err = errBadSky
			break
		}
		pics := map[string][]byte{}
		for h, s := range v.Pics {
			if pics[h], err = base64.StdEncoding.DecodeString(s); err != nil {
				break
			}
		}
		if err == nil {
			err = a.takeSky(v.Sky, pics)
		}
		if err == nil {
			go a.look() // our own apps may be new here
		}
		a.changed()
	default:
		return false
	}
	if err != nil {
		fail(w, 400, err.Error())
		return true
	}
	reply(w, 200, map[string]any{})
	return true
}
