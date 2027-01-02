"use strict";
/* The same solar systems on your other PCs, through Gravity (gravity.js, skies.js, sky.go). */
const Linked = (() => {
  const SKY = "solarium/sky", FIRE = "solarium/fire", PIC = "solarium/pic-", J = JSON.stringify;
  const b64 = b => { let s = ""; for (let i = 0; i < b.length; i += 8192) s += String.fromCharCode(...b.subarray(i, i + 8192)); return btoa(s); };
  const sent = () => { try { return new Set(JSON.parse(localStorage.picsSent || "{}")[g.cfg?.id] || []); } catch { return new Set(); } }, remember = s => localStorage.picsSent = J({[g.cfg?.id]: [...s]});
  const clean = k => J({v: 1, systems: k.systems.map(({id, name, look, planets}) => ({id, name, look: tidy(look), planets: planets.map(p => ({id: p.id, ...pick(p, ["name", "at", "site", "prog", "app", "said"]), look: tidy(p.look)}))})), joined: k.joined});
  const pick = (o, l) => Object.fromEntries(l.filter(k => o[k]).map(k => [k, o[k]])), tidy = l => pick(l || {}, ["pic", "icon", "ring", "fill", "light", "own"]);
  async function net(q){ // the page can't reach the home network itself
    const r = await fetch("/api/net", {method: "POST", body: q.body ?? "", headers: {"X-To": encodeURIComponent(J({method: q.method, url: q.url, headers: q.headers, timeout: q.timeout}))}}); if (!r.ok) throw Error("no answer");
    return {status: +r.headers.get("X-Status"), headers: JSON.parse(decodeURIComponent(r.headers.get("X-Headers"))), bytes: new Uint8Array(await r.arrayBuffer())};
  }
  async function local(){
    const s = await ask("sky"), had = sent(); // pictures go before the sky that shows them
    if (g.server) for (const [sum, file] of Object.entries(s.files)) if (!had.has(sum)) { const b = new Uint8Array(await (await fetch("/api/planet-picture?v=" + file)).arrayBuffer()), r = await g.server.put(PIC + sum, b, 0); if (r.ok || r.rev) { had.add(sum); remember(had); } }
    return new Map([[SKY, clean(s.sky)], [FIRE, J(s.fire)]]);
  }
  const g = Gravity({name: "Solarium", what: "Your solar systems stay", net, find: async () => (await ask("find-home")).found, css: {go: "bright"},
    read: async () => J(await ask("gravity")), write: t => ask("gravity-keep", t), open: p => p === SKY || p === FIRE, local,
    join: (p, o, a, b) => { const [x, y, z] = [o, a, b].map(t => t && JSON.parse(t)); return p === FIRE ? J(Gravity.fields(x, y, z)) : clean(Skies.join(x, y, z)); },
    async settled(){ while (places.open && places.dataset.on !== "link" && places.dataset.on !== "list" || choosing) await new Promise(r => setTimeout(r, 400)); },
    async take(p, t){
      if (!t) return; if (p === FIRE) { await ask("fire?" + new URLSearchParams(JSON.parse(t))); return; }
      const k = JSON.parse(t), {files} = await ask("sky"), pics = {}; for (const s of k.systems) for (const l of [s.look, ...s.planets.map(p => p.look)]) if (l?.pic && !files[l.pic] && !pics[l.pic]) { const x = await g.server.get(PIC + l.pic); if (!x) throw Error("a picture is missing"); pics[l.pic] = b64(x.bytes); }
      await ask("sky-take", J({sky: k, pics})); const had = sent(); for (const h in pics) had.add(h); remember(had);
    },
    told: line});
  function line(){ $("#link-line").textContent = g.cfg?.words ? g.line() : "Keep your solar systems the same on all of them"; }
  let last = ""; watch(s => { const now = J([s.planets, s.systems.map(({now, ...x}) => x), s.fire]); if (now !== last) { last = now; g.later(); } });
  $("#link-open").onclick = () => { part("link"); g.page($("#link")); }; line();
  navigator.locks.request("gravity", async () => { await g.start(); line(); return new Promise(() => {}); }); // one window does it
  return {g};
})();
