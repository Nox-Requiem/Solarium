# Building Solarium

Needs Go 1.27.5 or newer. The pages in `web/` are built into the program.

- `main.go` starting up, one copy at a time; `web.go` the window's side (a web server only this PC can reach, with a one-time ticket)
- `planets.go` the solar systems (one is shown at a time) and their planets: their order, what each opens, names and pictures, in `planets.json` and the `pictures` folder; `programs_windows.go` any program on the PC: the Start menu, shortcuts, icons, open windows
- `sites.go` planets that open a website: only http and https addresses, handed to the default browser; the site is asked once for its name and icon
- `pack.go` ready-made planets: a folder "Planets to add" beside the program (planets.json and pngs), added once; a planet can wait for an app by name and open a page until that app is found
- `nox.go` the Nox Requiem layout: our apps in their usual places, and the page where each can be downloaded
- `apps.go` our own eleven apps and finding them; what's found is kept in `%AppData%\TerraNova\terranova.json`
- `update.go` looking for a new version on GitHub, checking its signature and putting it in place; `tools/signrelease` signs one (the private key is never in this folder)
- `windows.go` where the window was, and whether it stays on top; `files.go` saving, and the newest good copy of a damaged file
- `pins_windows.go` keeps the taskbar button, and other shortcuts to Solarium, on the newest copy and its logo
- `win_windows.go` everything asked of Windows; `win_other.go` stand-ins so it also builds elsewhere for testing
- `sky.go` what goes to someone's other PCs and what comes from them: names of programs, never where they are. `web/link.js` and `web/skies.js` (how two skies are joined) are the window's side; `web/gravity.js`, `web/sync.js` and `web/words.js` are copies from Gravity's `js/` folder (change them there), `net.go` the way to the home server
- `web/` the window: `index.html`, with one line to the program (`live.js`), `app.js`, `sky.js` (the stars) and the planets, copied from the website

`app.js` works out the orbits: it tries many arrangements and takes the one where no planet or name touches another during a turn. `tools/ring.py` (Blender's `bpy`) and `tools/rings.py` make the metal rings and the plain sun. The asteroid belt lies along the orbit of Pallas: `belt.js` draws it, and `tools/rocks.py` makes its rocks and the picture of Pallas from Pallas's own source. `tools/pluto.py` makes the picture of Plutonia, with its heart, from Plutonia's own. `tools/planets.py` draws the sets of planets in `web/img/planets/` (see its CREDITS.txt); `tools/licenses.sh` gathers all licenses in `web/licenses.txt`, which "Credits" shows. The logo is drawn by `tools/logo.py`, its smoke by a small fluid simulation; with `ring` it makes `web/img/solarium-fire.webp`, the fire round the whole system. That fire is Solarium itself (the planet with id `earth`, which has no orbit in the window).

Someone who had a version before 1.5.0 and never changed a planet keeps the planets it had then: Sol Light, Mercury, Luna and Planet X. Europa, new in 1.8.0, joins our other apps once when it is on the PC (`joins` in `planets.go`). So does Pallas, new in 1.10.0, behind the Earth; a planet that already opened Pallas.exe becomes it. Jupitoria, new in 1.11.0, takes the ring of Europa, which then goes round it as its moon. Plutonia, new in 1.12.0, goes just inside Planet X's ring. Mars, new in 1.13.0, goes just outside the Earth, inside the asteroid belt. Venus, new in 1.14.0, goes just inside the Earth's ring. Neptuna and Tempest, new in 1.16.0, go just inside Plutonia's, Tempest as Neptuna's moon.

The page never says what to run: only what Windows' file chooser gave, an entry of the list the program made, or a web address that `siteOf` checked can be opened.

One of our own apps is recognised by its file name and the product name inside the program (or, for the first Luna, which has none, by its page title). Apps that were renamed are known by both names (`formerly` in `apps.go`). The newest copy wins, unless one was chosen by hand.
An app whose window is already open is brought forward instead of being started again.

The window is Microsoft Edge (or Chrome) in app mode, with its own profile in `%LocalAppData%\TerraNova`.

The logos in `web/img/`, `web/icon-256.png` and `solarium.ico` come from each app's own logo files.

Until 1.16.2 Solarium had a focus timer. It lives in Terra Nova now. What was worked and written with it stays in the settings folder (`time.json`, `writing.json`), untouched.

Build:

    python3 tools/icofix.py solarium.ico                 # after changing the icon: plain bitmaps below 256 pixels
    python3 tools/winres.py solarium.ico 1.19.0            # only after changing the icon or version
    GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui" -o Solarium.exe .

The version is also `appVersion` in `main.go`, and goes behind `icon-256.png?` in the pages in `web/`. Test with `go test .`. To try it in an ordinary browser:
`TERRANOVA_TEST=/some/folder go run . -no-window -data /tmp/t` prints an address that works once. `TERRANOVA_PROGRAMS` is a folder to list as the Start menu there, `TERRANOVA_PICK` the file the chooser gives.

Until 1.15.0 Solarium was called Terra Nova. Its settings folder, taskbar ID and test settings keep that name. A release also needs `TerraNova.exe` (a copy of `Solarium.exe`), so that older copies can update; `tools/signrelease` then writes a list for them as well.

## Making your own version

Solarium is MIT licensed, so you're welcome to fork it, change it and share your version. For one-click updates from your own releases:

1. `go run ./tools/signrelease -newkey update.key` makes a key and prints its public half. Keep `update.key` private and backed up.
2. Put your repository and the public half at the top of `update.go`.
3. For each release, run `go run ./tools/signrelease -key update.key -version 1.19.0 -out release Solarium.exe` and add `Solarium.exe`, `Solarium-update.json` and `Solarium-update.json.sig` to a release tagged `v1.19.0`. Releases marked "pre-release" aren't seen.
