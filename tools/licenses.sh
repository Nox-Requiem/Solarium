#!/bin/sh
# Collects every bundled license into web/licenses.txt (shown from "My planets")
out=web/licenses.txt; cat LICENSE > $out
add(){ printf '\n\n======== %s ========\n\n' "$1" >> $out; cat "$2" >> $out; }
GOOS=windows go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Dir}}{{end}}{{end}}' . | sort -u | while read p d; do for f in "$d"/LICENSE* "$d"/NOTICE*; do [ -f "$f" ] && add "$p" "$f"; done; done
add "Go" "$(go env GOROOT)/LICENSE"
add "Pictures" web/img/planets/CREDITS.txt
add "Fonts" web/fonts/LICENSES.txt; add "SIL Open Font License" web/fonts/OFL.txt
add "The list of secret words (bitcoinjs/bip39)" web/words-LICENSE.txt
