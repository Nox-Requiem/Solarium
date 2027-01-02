// Solarium: a starry window on your PC where the sun and the planets open your apps, whichever you like.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const appVersion = "1.18.0"

const firstPort = 47921

type session struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
}

func main() {
	dir := flag.String("data", "", "folder to keep settings in")
	noWindow := flag.Bool("no-window", false, "don't open a window; print its address (for testing)")
	okFile := flag.String("updated", "", "written once the window is open (used by updates)")
	flag.Parse()
	ownDir := *dir != ""
	profile := filepath.Join(*dir, "window")
	if *dir == "" {
		c, err := os.UserConfigDir()
		if err != nil {
			stopWith("Solarium couldn't find where Windows keeps settings. " + err.Error())
		}
		*dir = filepath.Join(c, "TerraNova")
		profile = filepath.Join(*dir, "window")
		if c, err := os.UserCacheDir(); err == nil {
			profile = filepath.Join(c, "TerraNova", "window")
		}
	}
	if err := os.MkdirAll(*dir, 0o700); err != nil {
		stopWith("Solarium couldn't make its settings folder. " + err.Error())
	}
	// Solarium was called Terra Nova until 1.15.0, and keeps its settings in the folder of that name.
	// its very first version was called Orrery; keep the places chosen there
	mine := filepath.Join(*dir, "terranova.json")
	if _, err := os.Stat(mine); os.IsNotExist(err) {
		if b, err := os.ReadFile(filepath.Join(filepath.Dir(*dir), "Orrery", "orrery.json")); err == nil {
			os.WriteFile(mine, b, 0o600)
		}
	}
	sesFile := filepath.Join(*dir, "session.json")
	if *okFile != "" {
		os.Remove(sesFile) // the version before this one has just stopped
	}
	if handOver(sesFile, profile, *noWindow) {
		return
	}

	prepare()
	a := newApp(*dir, profile)
	a.okFile = *okFile
	if exe, err := ownPath(); err == nil && !ownDir {
		if err := a.planets.addPack(filepath.Join(filepath.Dir(exe), packFolder)); err != nil {
			showError("The new planets couldn't be added: " + err.Error())
		}
	}
	var ln net.Listener
	var err error
	for p := firstPort; p < firstPort+20; p++ {
		if ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p)); err == nil {
			a.port = p
			break
		}
	}
	if ln == nil {
		stopWith("Solarium couldn't start. " + err.Error())
	}
	b, _ := json.Marshal(session{a.port, a.token})
	os.WriteFile(sesFile, b, 0o600)
	web := &http.Server{Handler: a, ReadHeaderTimeout: 10 * time.Second}
	go web.Serve(ln)
	go a.watchUpdates()
	go a.look()
	url := a.ticket("")
	if *noWindow {
		fmt.Println(url)
	} else {
		if openWindow(url, profile) != nil {
			os.Remove(sesFile)
			stopWith("Solarium couldn't open its window. It needs Microsoft Edge (part of Windows) or Google Chrome.")
		}
		watchWindows(a.frames)
	}
	seen := filepath.Join(*dir, "last-version")
	if b, _ := os.ReadFile(seen); string(b) != appVersion {
		refreshIcons() // this version may have another icon
		os.WriteFile(seen, []byte(appVersion), 0o600)
	}
	next := ""
	for next == "" && (*noWindow || !a.idle()) {
		select {
		case next = <-a.swap:
		case <-time.After(time.Second):
		}
	}
	if next == "" {
		os.Remove(sesFile)
		return
	}
	// an update is ready: the windows close themselves, then the new version takes over
	a.mu.Lock()
	a.leaving = true
	a.mu.Unlock()
	a.changed()
	time.Sleep(1200 * time.Millisecond)
	web.Close()
	os.Remove(sesFile)
	exe, err := ownPath()
	if err != nil {
		stopWith("The update couldn't be put in place. " + err.Error())
	}
	var args []string
	if ownDir {
		args = append(args, "-data", *dir)
	}
	if *noWindow {
		args = append(args, "-no-window")
	}
	ok := filepath.Join(*dir, "update-ok")
	if err := takeOver(exe, ok, append(args, "-updated", ok), 60*time.Second); err != nil {
		exec.Command(exe, args...).Start()
		showError("Solarium " + next + " couldn't start (" + err.Error() + "), so the version you had is back.")
	}
	os.Remove(ok)
}

// handOver: when Solarium is already running, bring that one forward (or give it a window again).
func handOver(sesFile, profile string, noWindow bool) bool {
	b, err := os.ReadFile(sesFile)
	if err != nil {
		return false
	}
	var s session
	if json.Unmarshal(b, &s) != nil || s.Port == 0 {
		return false
	}
	req, _ := http.NewRequest("GET", fmt.Sprintf("http://127.0.0.1:%d/ping", s.Port), nil)
	req.Header.Set("X-TerraNova", s.Token)
	cl := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{}}
	r, err := cl.Do(req)
	if err != nil {
		return false
	}
	defer r.Body.Close()
	var v struct {
		Open bool
		URL  string
	}
	if r.StatusCode != 200 || json.NewDecoder(r.Body).Decode(&v) != nil {
		return false
	}
	if v.Open {
		if h := findWindow(isPage("main")); h != 0 {
			raise(h)
		}
	} else if !noWindow {
		openWindow(v.URL, profile)
	}
	return true
}

func stopWith(msg string) {
	showError(msg)
	os.Exit(1)
}
