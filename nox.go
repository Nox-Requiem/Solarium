package main

// The Nox Requiem layout: our own apps in their usual places, for whoever chooses it. An app that isn't on this PC
// is there too, and leads to its download page.

import (
	"errors"
	"slices"
)

// noxLayout is every app that can be downloaded, in the order of the solar system.
func noxLayout() []Planet {
	return []Planet{{ID: "sol-light", At: inMiddle}, {ID: "mercury"}, {ID: "venus"}, {ID: "terra-nova"}, {ID: "luna", At: "terra-nova"}, {ID: earth}, {ID: "mars"}, {ID: "pallas"},
		{ID: "jupitoria"}, {ID: "europa", At: "jupitoria"}, {ID: "neptune"}, {ID: "tempest", At: "neptune"}, {ID: "plutonia"}, {ID: "planet-x"}}
}

// arranged puts our apps in their usual places with their usual looks. Whatever else somebody has there stays, behind
// the planet it was behind, and keeps its moons while there's room; only placeholders go.
func arranged(old []Planet) ([]Planet, error) {
	l := noxLayout()
	before := "" // the last planet that is in the new layout too
	for _, p := range old {
		if find(l, p.ID) >= 0 {
			before = p.ID
			continue
		}
		if p.placeholder() {
			continue
		}
		at := p.At
		l2, err := with(l, p)
		if err != nil {
			return nil, errors.New("There isn't enough room for our apps beside the other planets here. Make a new solar system with the + and use the layout there.")
		}
		p = l2[len(l2)-1]
		if h := find(l, at); h >= 0 && at != earth && l[h].At == "" && count(l, at) < maxMoons {
			p.At = at // it goes on round the same planet
		}
		i := len(l)
		if j := find(l, before); j >= 0 {
			i = j + 1
			for i < len(l) && l[i].At == before { // behind its moons as well
				i++
			}
		}
		l = slices.Insert(l, i, p)
		before = p.ID
	}
	return l, nil
}

// downloads says where our apps can be downloaded.
var downloads = map[string]string{
	"sol-light": "AuroraDizon/SolLight", "mercury": "AuroraDizon/Mercury", "luna": "AuroraDizon/Luna", "planet-x": "AuroraDizon/planetx", "europa": "Nox-Requiem/Europa",
	"pallas": "AuroraDizon/Pallas", "jupitoria": "AuroraDizon/Jupitoria", "plutonia": "AuroraDizon/Plutonia", "neptune": "AuroraDizon/Neptune", "tempest": "AuroraDizon/Tempest",
	"terra-nova": "Nox-Requiem/TerraNova", "mars": "AuroraDizon/Mars", "venus": "AuroraDizon/Venus",
}

// downloadPage is "" for what isn't one of our apps.
func downloadPage(id string) string {
	if r := downloads[id]; r != "" {
		return "https://github.com/" + r + "/releases/latest"
	}
	return ""
}
