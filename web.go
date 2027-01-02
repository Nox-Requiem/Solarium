package main

// The window's side of things: a small web server only this computer can reach, only with the
// key handed to Solarium's own window.

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

type App struct {
	store   *Store
	planets *Planets
	choices *Choices
	frames  *Frames
	profile string // the browser's, for the windows
	port    int
	token   string

	lookMu   sync.Mutex // one look around at a time
	mu       sync.Mutex
	looking  bool
	busy     int // file choosers open
	update   *update
	swap     chan string // an update is ready to take over
	leaving  bool        // the windows are to close, because a new version takes over
	okFile   string      // written when a window has opened, for the version before this one
	tickets  map[string]ticket
	programs map[string]program     // the last list shown to choose from
	windows  map[chan struct{}]bool // lines to open windows, told when something changed
	seen     time.Time              // when the last window left (or, at first, how long to wait for one)
}

type ticket struct {
	at   time.Time
	page string
}

func newApp(dir, profile string) *App {
	a := &App{store: openStore(dir), planets: openPlanets(dir), choices: openChoices(dir), swap: make(chan string, 1), frames: openFrames(dir), profile: profile,
		token: newID(24), looking: true, tickets: map[string]ticket{}, windows: map[chan struct{}]bool{}, seen: time.Now().Add(time.Minute)}
	return a
}

func newID(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// idle says the windows have been closed for a little while, so Solarium stops: nothing of it stays behind unseen.
func (a *App) idle() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.windows) == 0 && a.busy == 0 && time.Since(a.seen) > 5*time.Second
}

func (a *App) origin() string { return fmt.Sprintf("http://127.0.0.1:%d", a.port) }
func (a *App) cookie() string { return fmt.Sprintf("terranova_%d", a.port) }

// ticket makes an address that lets one window in, once.
func (a *App) ticket(page string) string {
	t := newID(20)
	a.mu.Lock()
	a.tickets[t] = ticket{time.Now(), page}
	a.mu.Unlock()
	return a.origin() + "/enter?t=" + t
}

func same(x, y string) bool { return subtle.ConstantTimeCompare([]byte(x), []byte(y)) == 1 }

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	// a web page somewhere else can't reach in under another name
	if r.Host != fmt.Sprintf("127.0.0.1:%d", a.port) {
		http.Error(w, "Solarium only answers on this computer.", 403)
		return
	}
	switch p := r.URL.Path; {
	case p == "/ping": // a second start of Solarium asks the first one to open up
		if !same(r.Header.Get("X-TerraNova"), a.token) {
			http.Error(w, "no", 403)
			return
		}
		a.mu.Lock()
		open := len(a.windows) > 0 && findWindow(isPage("main")) != 0
		if !open {
			a.seen = time.Now().Add(20 * time.Second) // wait for the new window
		}
		a.mu.Unlock()
		out := map[string]any{"open": open}
		if !open {
			out["url"] = a.ticket("")
		}
		reply(w, 200, out)
	case p == "/enter":
		t := r.URL.Query().Get("t")
		a.mu.Lock()
		tk, ok := a.tickets[t]
		delete(a.tickets, t)
		a.mu.Unlock()
		if ok && time.Since(tk.at) < 2*time.Minute {
			http.SetCookie(w, &http.Cookie{Name: a.cookie(), Value: a.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		}
		http.Redirect(w, r, "/"+tk.page, http.StatusFound)
	case strings.HasPrefix(p, "/api/"):
		c, err := r.Cookie(a.cookie())
		if err != nil || !same(c.Value, a.token) {
			fail(w, 401, "Open Solarium from its icon to get in.")
			return
		}
		// other programs on this computer have pages too (same address, other port): only ours may ask
		if o := r.Header.Get("Origin"); o != a.origin() && !(o == "" && r.Header.Get("Sec-Fetch-Site") == "same-origin") {
			fail(w, 403, "Not from Solarium's window.")
			return
		}
		a.api(w, r, strings.TrimPrefix(p, "/api/"))
	default:
		static(w, r)
	}
}

func static(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "" {
		name = "index.html"
	} else if path.Ext(name) == "" {
		name += ".html"
	}
	b, err := fs.ReadFile(webFS, "web/"+name)
	ct := map[string]string{".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8", ".html": "text/html; charset=utf-8",
		".woff2": "font/woff2", ".webp": "image/webp", ".png": "image/png", ".txt": "text/plain; charset=utf-8"}[path.Ext(name)]
	if err != nil || ct == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Write(b)
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, code int, msg string) {
	reply(w, code, map[string]string{"error": msg})
}

func (a *App) api(w http.ResponseWriter, r *http.Request, what string) {
	if what == "live" {
		a.live(w, r)
		return
	}
	if what == "planet-picture" || what == "program-icon" {
		a.pictures(w, r, what)
		return
	}
	if r.Method != "POST" {
		fail(w, 405, "That isn't possible.")
		return
	}
	if a.skyAPI(w, r, what) || a.windowAPI(w, r, what) {
		return
	}
	if what == "look" {
		a.look()
		reply(w, 200, map[string]any{})
		return
	}
	if a.updateAPI(w, r, what) || a.planetsAPI(w, r, what) || a.systemsAPI(w, r, what) {
		return
	}
	p, ok := a.planets.get(r.URL.Query().Get("id"))
	if what != "open" || !ok || p.ID == earth {
		fail(w, 404, "That isn't possible.")
		return
	}
	a.open(w, p)
}

func (a *App) open(w http.ResponseWriter, p Planet) {
	k, path := kindOf(p.ID), p.Path
	window := func() uintptr { return findProgram(path) }
	if k == nil {
		k = p.lookedFor()
	}
	if k != nil {
		path, window = a.store.get(k.id).Path, func() uintptr { return findWindow(k.window) }
	}
	// already open: bring that window forward rather than make a second one
	if h := window(); h != 0 {
		raise(h)
		reply(w, 200, map[string]any{"already": true})
		return
	}
	if !there(path) && k != nil && p.Path == "" {
		a.look() // it may have moved
		path = a.store.get(k.id).Path
	}
	if !there(path) && p.App != "" {
		path = p.Path
	}
	if !there(path) {
		reply(w, 200, map[string]any{"missing": true})
		return
	}
	if err := launch(path); err != nil {
		fail(w, 500, "Windows didn't open "+p.title()+". "+err.Error())
		return
	}
	if !isSite(path) {
		go follow(window)
	}
	reply(w, 200, map[string]any{})
}

// follow brings a just opened app in front of Solarium: Windows can leave it behind, because it was
// Edge that got the click, not Solarium.
func follow(window func() uintptr) {
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		if h := window(); h != 0 {
			if oursInFront() {
				raise(h)
			}
			return
		}
	}
}

// look goes round the PC for the apps. One chosen by hand stays as it is while it's still there.
func (a *App) look() {
	a.lookMu.Lock()
	defer a.lookMu.Unlock()
	a.setLooking(true)
	defer a.setLooking(false)
	roots, extra := likely()
	kinds := a.allKinds()
	for _, k := range kinds {
		if p := a.store.get(k.id).Path; p != "" {
			extra = append(extra, p) // where it was last time
		}
	}
	found := search(kinds, roots, extra, time.Now().Add(20*time.Second))
	for _, k := range kinds {
		now := a.store.get(k.id)
		if now.Picked && isFile(now.Path) {
			continue
		}
		if p := newest(found[k.id]); p != "" {
			a.store.set(k.id, place{Path: p})
		}
	}
	for _, id := range []string{"europa", "pallas", "jupitoria", "plutonia", "mars", "venus", "terra-nova", "neptune", "tempest"} { // new in 1.8.0, 1.10.0, 1.11.0, 1.12.0, 1.13.0, 1.14.0, 1.15.0 and 1.16.0
		if exe := a.store.get(id).Path; isFile(exe) {
			a.planets.joins(id, exe)
		}
	}
}

func (a *App) setLooking(on bool) {
	a.mu.Lock()
	a.looking = on
	a.mu.Unlock()
	a.changed()
}

func (a *App) changed() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for c := range a.windows {
		select {
		case c <- struct{}{}:
		default: // already has news waiting
		}
	}
}

func (a *App) state() []byte {
	a.mu.Lock()
	looking, leaving := a.looking, a.leaving
	var up *update
	if a.update != nil {
		u := *a.update
		up = &u
	}
	a.mu.Unlock()
	planets, gone := a.planetState()
	b, _ := json.Marshal(map[string]any{"looking": looking, "planets": planets, "systems": a.systemState(), "welcome": a.planets.everything().Welcome, "update": up, "looks": a.choices.looks(), "fire": a.choices.fire(), "leaving": leaving, "gone": gone, "version": appVersion, "pins": a.frames.pinned()})
	return b
}

// live keeps a line open to the windows (they share one, see live.js). It carries news, and its end
// means the last one was closed.
func (a *App) live(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	c := make(chan struct{}, 1)
	a.mu.Lock()
	a.windows[c] = true
	ok := a.okFile
	a.okFile = ""
	a.mu.Unlock()
	if ok != "" {
		os.WriteFile(ok, []byte(appVersion), 0o600)
	}
	defer func() {
		a.mu.Lock()
		delete(a.windows, c)
		a.seen = time.Now()
		a.mu.Unlock()
	}()
	for {
		if _, err := fmt.Fprintf(w, "data: %s\n\n", a.state()); err != nil {
			return
		}
		w.(http.Flusher).Flush()
		select {
		case <-c:
		case <-r.Context().Done():
			return
		}
	}
}
