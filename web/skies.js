"use strict";
/* How two PCs' solar systems are joined (Gravity, gravity.js). The server side of it is sky.go. */
const Skies = (() => {
  const G = Gravity, EARTH = "earth", RING = 10, MOONS = 3;
  const empty = p => p.id !== EARTH && !p.site && !p.prog && !p.app && /^[0-9a-f]{10}$/.test(p.id); // a placeholder
  const real = d => d.systems.some(s => s.planets.some(p => p.id !== EARTH && !empty(p)));
  const what = p => p.site ? "s " + p.site.toLowerCase().replace(/\/$/, "") : p.prog ? "p " + p.prog.toLowerCase() : p.app ? "a " + p.app.toLowerCase() : "k " + p.id;
  // two PCs that never met: systems with the same name are one, and so are planets that open the same thing
  function meet(a, b){
    const low = s => s.trim().toLowerCase(); return {...a, systems: a.systems.map(s => { const t = b.systems.find(t => t.id === s.id) || b.systems.find(t => low(t.name) === low(s.name) && !a.systems.some(o => o.id === t.id)); if (!t) return s;
      const to = new Map(); for (const p of s.planets) { const q = t.planets.find(q => what(q) === what(p)); if (q && q.id !== p.id && !s.planets.some(o => o.id === q.id)) to.set(p.id, q.id); } const at = i => to.get(i) || i;
      return {...s, id: t.id, planets: s.planets.filter(p => !empty(p)).map(p => ({...p, id: at(p.id), ...(p.at ? {at: at(p.at)} : {})}))}; })};
  }
  /* a sky has room for ten rings, and three moons round each planet: what's too many goes round another one, or into a sky of its own */
  function room(list){
    const out = [], todo = list.map(s => ({...s})); for (const s of todo) { const l = s.planets.map(p => ({...p})), on = i => l.filter(p => (p.at || "") === i && p.id !== EARTH), fix = () => { let sun = false; for (const p of l) { if (p.at === "sun") { if (sun) delete p.at; sun = true; } } for (const p of l) if (p.at && p.at !== "sun") { const q = l.find(q => q.id === p.at); if (!q || q === p || q.at) delete p.at; } }; fix(); const extra = [];
      for (const q of l.slice()) { const m = on(q.id); if (q.id !== "sun") for (const p of m.slice(MOONS)) delete p.at; }
      while (on("").length > RING) { const p = on("").reverse().find(p => !on(p.id).length) || on("").pop(), q = on("").find(q => q !== p && on(q.id).length < MOONS); for (const m of on(p.id)) delete m.at; if (q) p.at = q.id; else { extra.push(p); l.splice(l.indexOf(p), 1); } }
      out.push({...s, planets: l}); if (!extra.length) continue;
      const id = (s.id + "x").slice(-40), more = extra.map(({at, ...p}) => p), next = todo.slice(todo.indexOf(s) + 1).find(t => t.id === id); // the sky for what's too many may be there from before
      if (next) { next.planets = [...next.planets, ...more.filter(p => !next.planets.some(q => q.id === p.id))]; } else todo.push({id, name: (s.name.slice(0, 29) + " 2").trim(), look: {}, planets: [{id: EARTH, look: {}}, ...more]}); }
    return out;
  }
  function join(o, a, b){
    if (!o) { if (!real(a)) return b; if (!real(b)) return a; a = meet(a, b); }
    const bare = d => d && d.systems.map(s => ({...s, planets: o ? s.planets : s.planets.filter(p => !empty(p))})), plain = ({planets, ...s}) => s;
    const systems = G.list(bare(o), bare(a), bare(b), (o, a, b) => ({...G.fields(o && plain(o), plain(a), plain(b)), planets: G.list(o?.planets, a.planets, b.planets, (o, a, b) => G.fields(o, a, b))}));
    return {v: 1, systems: room(systems), joined: G.set(o?.joined, a.joined, b.joined).sort()};
  }
  return {join, room};
})();
if (typeof module !== "undefined") module.exports = Skies;
