"use strict";
/* Gravity in an app that has small things to keep the same on all devices: a board, notes, a list. Needs words.js and
   sync.js. The app says what it has and takes what comes in; this does the rest, and draws its page of the settings.

     const g = Gravity({name, what, net, find, read, write, local, take, join, open, settled, told, css})
       name      the app's name;  what: what is synced, for people ("Your board")
       net, find how the app reaches the home network (see sync.js); find() gives addresses
       read()    what this keeps, as write(text) was last given it (may be async); it holds the secret words
       local()   Map(path -> text) of everything here that is synced
       take(path, text)   something new for this device; text is null when it was removed elsewhere
       join(path, before, mine, theirs)  one text from two devices' changes. before: what both had, or null
       open(path)  is this path ours?
       settled()   resolves when nothing is being typed or dragged, so that things may change
       told()    the state or the page changed: draw again
       css       {go, quiet, bad}: the classes of the app's own buttons
     await g.start()     once, when the app is ready
     g.later()           after every change here
     g.knows(path)       has the server had this from here, or the other way round?
     g.server            the open Sync while it's on, for larger things an app sends by itself
     g.page(box)         draws the page into box;  g.line(): one line on how it's going;  g.on, g.state */
function Gravity({name, what, net, find, read, write, local, take, join, open, settled = async () => {}, told = () => {}, css = {}}){
  const te = new TextEncoder(), td = new TextDecoder();
  let S = {}, sync = null, on = false, run = 0, state = "", why = "", lane = Promise.resolve(), timer = 0, wake = () => {};
  const solo = f => lane = lane.then(f, f), keep = async () => { await write(JSON.stringify(S)); };
  const tell = (s, w = "") => { if (s === state && w === why) return; state = s; why = w; const l = box?.querySelector(".g-line"); if (l) l.textContent = line(); if (w === "words" && box?.isConnected && !box.contains(document.activeElement)) page(); told(); };
  const trouble = e => { if (!e.why) console.warn("sync", e); tell(e.why === "offline" ? "offline" : "stuck", e.why || "app"); };

  /* something from the server: joined with what's here, and remembered as what both now know */
  async function came(path, rev, bytes){
    await settled();
    const theirs = bytes ? td.decode(bytes) : null, before = S.base[path]?.data ?? null, mine = (await local()).get(path) ?? null;
    if (theirs === null) { if (mine !== null && mine === before) await take(path, null); delete S.base[path]; } // changed here meanwhile? Then it stays, and goes back
    else { const r = mine === null ? before === null || before !== theirs ? theirs : null : mine === theirs ? mine : before === mine ? theirs : before === theirs ? mine : await join(path, before, mine, theirs); if (r !== mine && r !== null) await take(path, r); S.base[path] = {rev, data: theirs}; }
    await keep();
  }
  async function pull(items){
    for (const i of items) { if (!open(i.path) || (S.base[i.path]?.rev || 0) === i.rev) continue; if (i.gone) { if (S.base[i.path]) await came(i.path, i.rev, null); continue; } const g = await sync.get(i.path); if (g) await came(i.path, g.rev, g.bytes); }
  }
  async function send(){
    const l = await local(); let again = false;
    for (const [path, text] of l) { const b = S.base[path]; if (b?.rev && b.data === text) continue; const r = await sync.put(path, te.encode(text), b?.rev || 0); if (r.ok) { S.base[path] = {rev: r.rev, data: text}; await keep(); } else { if (r.bytes) await came(path, r.rev, r.bytes); else delete S.base[path]; again = true; } }
    for (const path of Object.keys(S.base)) if (!l.has(path) && open(path)) { const r = await sync.remove(path, S.base[path].rev); if (r.ok || !r.bytes) { delete S.base[path]; await keep(); } else { await came(path, r.rev, r.bytes); again = true; } }
    if (again) later(300);
  }
  const push = () => on ? solo(async () => { if (!on) return; try { await send(); tell("ok"); } catch (e) { trouble(e); if (e.why === "offline") wake(); } }) : null;
  function later(ms = 1200){ if (!on) return; clearTimeout(timer); timer = setTimeout(push, ms); }

  async function loop(){
    const me = ++run; let wait = 2000, quick = true;
    while (on && me === run) try {
      const r = await sync.changes(S.since || 0, quick ? 0 : 25); if (me !== run) return;
      if (S.cfg.last !== sync.address) { S.cfg.last = sync.address; await keep(); }
      if (r.restarted) { S.since = 0; for (const b of Object.values(S.base)) b.rev = 0; await keep(); continue; } // another server, or an older copy of it: everything is compared again
      if (r.items.length) { let bad; await solo(async () => { try { if (me === run) await pull(r.items); } catch (e) { bad = e; } }); if (bad) throw bad; }
      if (me !== run) return; if (S.since !== r.since) { S.since = r.since; await keep(); }
      if (quick || r.items.length) await push(); else tell("ok");
      quick = false; wait = 2000;
    } catch (e) {
      if (me !== run) return; trouble(e);
      if (e.why === "offline" && await sync.seek([S.cfg.address], find).catch(() => false)) { quick = true; continue; }
      if (me !== run) return; await new Promise(r => { const t = setTimeout(r, wait); wake = () => { clearTimeout(t); r(); }; }); wait = Math.min(60000, wait * 1.7); quick = true;
    }
  }
  addEventListener("online", () => wake()); let hid = 0;
  document.addEventListener("visibilitychange", () => { if (document.hidden) hid = Date.now(); else if (on && Date.now() - hid > 20000) loop(); else wake(); }); // after a while asleep the old line is dead: ask anew
  async function go(){ if (!S.cfg?.words || on) return; S.base ||= {}; try { sync = await Sync.open({address: S.cfg.last || S.cfg.address, words: S.cfg.words, net}); } catch (e) { return trouble(e); } on = true; tell("starting"); loop(); }
  async function start(){ try { S = JSON.parse(await read() || "{}"); } catch { S = {}; } await go(); }
  const stop = () => { on = false; run++; wake(); clearTimeout(timer); };
  async function connect(address, words, code){
    const s = await Sync.open({address, words, net}); await s.hello(); if (code) await s.start(code); await s.check();
    stop(); await lane; S = S.cfg?.id === s.id ? {...S, cfg: {...S.cfg, address: s.address, last: s.address}} : {cfg: {address: s.address, words: Sync.tidy(words), id: s.id}, since: 0, base: {}}; await keep(); await go();
  }
  async function off(){ stop(); await lane; sync = null; S = {}; state = why = ""; await keep(); told(); }

  /* ---------- the page */
  const WHY = {offline: "Nothing answers at that address. Is your home server on, and is this device on the same network?", words: "That server doesn't know these words. Check them, or choose First device.", code: "That isn't the server's code. Gravity shows it under its address.", full: "The server's disk is full.", server: `The server had a problem. ${name} keeps trying.`, app: `Something from the server couldn't be read. ${name} keeps trying.`};
  const line = () => !S.cfg?.words ? "Not syncing" : state === "ok" ? "Everything is up to date" : state === "offline" ? "Your home server can't be reached now. Your changes go over when it answers." : state === "stuck" ? WHY[why] || WHY.app : "Looking for changes";
  let step = "", box = null, seen = null;
  const el = (tag, o = {}, ...kids) => { const e = document.createElement(tag); for (const k in o) k.startsWith("on") ? e[k] = o[k] : e.setAttribute(k, o[k]); e.append(...kids.filter(k => k != null)); return e; };
  const btn = (text, f, c = css.quiet || "") => el("button", {type: "button", class: c, onclick: f}, text), turn = s => () => { step = s; page(); };
  const field = (label, value = "") => { const i = el("input", {autocomplete: "off", autocapitalize: "off", spellcheck: "false", placeholder: label, "aria-label": label}); i.value = value; return i; };
  const list = w => el("ol", {class: "g-words"}, ...w.split(" ").map(x => el("li", {}, x)));
  function form(title, fields, button, act, back = true){
    const said = el("p", {class: "g-said", role: "alert"}), b = el("button", {class: css.go || ""}, button);
    return el("form", {class: "g-form", onsubmit: async e => { e.preventDefault(); if (b.disabled) return; b.disabled = true; said.textContent = "Connecting…"; try { await act(); page(); } catch (x) { said.textContent = WHY[x.why] || x.message; b.disabled = false; } }}, title ? el("h4", {}, title) : null, ...fields, said, el("div", {class: "g-row"}, back ? btn("Back", turn("")) : null, b));
  }
  const need = (v, t) => { if (!v) throw Error(t); return v; };
  function page(into = box){
    box = into; if (!box) return; const c = S.cfg, show = (...k) => box.replaceChildren(...k.filter(Boolean)); box.classList.add("gravity");
    if (c?.words) {
      if (step === "fresh") return show(el("h4", {}, "Your secret words"), list(c.words), el("p", {}, "Write these down and keep them safe. They lock everything before it leaves this device, and you type them on your other devices. Nobody can give you new ones if you lose them."), btn("I wrote them down", turn(""), css.go));
      const code = field("Server code");
      return show(el("p", {class: "g-line", role: "status"}, line()), el("p", {class: "g-soft"}, "Server: " + (c.last || c.address).replace(/^http:\/\//, "")),
        state === "stuck" && why === "words" ? form("Give the server your words again", [code], "Go on", () => connect(c.last || c.address, c.words, need(code.value.trim(), "Type the server's code.")), false) : null,
        step === "words" ? list(c.words) : null, el("div", {class: "g-row"}, btn(step === "words" ? "Hide the words" : "Show my secret words", turn(step === "words" ? "" : "words")), step === "off" ? btn("Really stop?", async () => { await off(); step = ""; page(); }, css.bad || css.quiet) : btn("Stop syncing here", turn("off"))),
        step === "off" ? el("p", {class: "g-soft"}, `${what} on this device. It just won't change together with your other devices.`) : null);
    }
    if (step === "other") {
      const words = field("Your 8 secret words"), at = field("Address, such as 192.168.1.20", seen?.[0] || ""), note = el("p", {class: "g-soft"}, "Looking for your home server…");
      show(form("Another device", [words, note, at], "Start syncing", async () => { const w = words.value, wrong = Sync.wrongWord(w); if (wrong) throw Error(/ /.test(wrong) ? wrong + "." : `“${wrong}” isn't one of the words. Check its spelling.`); await connect(need(at.value.trim(), "Type the server's address."), w); step = ""; }));
      find().catch(() => []).then(l => { seen = l; if (!note.isConnected) return; note.textContent = l.length ? "Found it on your network." : "Nothing answered by itself. Type the address."; if (l[0] && !at.value) at.value = l[0]; }); return;
    }
    if (step === "first") { const at = field("Address, such as 192.168.1.20"), code = field("Server code"); return show(form("First device", [el("p", {class: "g-soft"}, "Gravity shows its address and its code when it starts."), at, code], "Go on", async () => { await connect(need(at.value.trim(), "Type the server's address."), Sync.newWords(), need(code.value.trim(), "Type the server's code.")); step = "fresh"; })); }
    show(el("p", {}, `With Gravity on your home server, ${what[0].toLowerCase() + what.slice(1)} the same on all your devices. Everything is locked before it leaves this device: the server can't read it.`), el("div", {class: "g-row"}, btn("I have secret words", turn("other"), css.go), btn("This is my first device", turn("first"))), el("p", {class: "g-soft"}, "The words from Neptuna, Tempest or Plutonia Archive work here too."));
  }
  return {start, later, connect, off, page, line, knows: p => !!S.base?.[p], get server(){ return on ? sync : null; }, get on(){ return on; }, get state(){ return state; }, get cfg(){ return S.cfg; }};
}

/* Joining what two devices did to the same thing. o: what both had, or null; a: mine; b: theirs. Plain JSON.
   Gravity.list joins lists of things that have an id; each(o, a, b) joins two versions of one. What one device removed
   goes, unless the other changed it. Gravity.fields joins an object field by field. */
Gravity.same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
Gravity.list = (o, a, b, each) => {
  const S = Gravity.same, by = l => new Map((l || []).map(x => [x.id, x])), O = by(o), A = by(a), B = by(b), out = new Map();
  for (const id of new Set([...A.keys(), ...B.keys()])) {
    const x = A.get(id), y = B.get(id), z = O.get(id);
    if (x && y) out.set(id, S(x, y) ? x : each(z, x, y)); else if (!z || !S(x || y, z)) out.set(id, x || y);
  }
  // in whose order? The device that moved something; what only the other has comes after its neighbour there
  const ids = (l, other) => (l || []).map(x => x.id).filter(i => other.has(i)), moved = o && !S(ids(o, B), ids(b, O)) && S(ids(o, A), ids(a, O)) || !o, [first, second] = moved ? [b, a] : [a, b];
  const order = (first || []).map(x => x.id).filter(i => out.has(i));
  (second || []).forEach((x, n) => { if (!out.has(x.id) || order.includes(x.id)) return; let at = -1; for (let k = n - 1; k >= 0 && at < 0; k--) at = order.indexOf(second[k].id); order.splice(at + 1, 0, x.id); });
  return order.map(i => out.get(i));
};
Gravity.fields = (o, a, b, how = {}) => {
  const S = Gravity.same, r = {}; o ||= {};
  for (const k of new Set([...Object.keys(a), ...Object.keys(b)])) { const v = S(a[k], b[k]) || S(b[k], o[k]) ? a[k] : S(a[k], o[k]) ? b[k] : how[k] ? how[k](o[k], a[k], b[k]) : b[k]; if (v !== undefined) r[k] = v; }
  return r;
};
/* two longer texts that were both changed: nothing that someone wrote is lost */
Gravity.text = (o, a = "", b = "") => a.includes(b) ? a : b.includes(a) ? b : o && a.startsWith(o) && b.startsWith(o) ? b + a.slice(o.length) : b + "\n\n" + a;
/* a longer text changed on both sides, joined word by word; where both changed the same words, both stay */
Gravity.words = (o, a = "", b = "") => {
  if (!o) return Gravity.text(o, a, b); const cut = s => s.match(/\S+\s*|\s+/g) || [], O = cut(o), A = cut(a), B = cut(b);
  const pairs = (x, y) => { const m = new Map(); let s = 0, e = 0; while (s < x.length && s < y.length && x[s] === y[s]) m.set(s, s++); while (e < x.length - s && e < y.length - s && x[x.length - 1 - e] === y[y.length - 1 - e]) { e++; m.set(x.length - e, y.length - e); }
    const n = x.length - s - e, k = y.length - s - e, w = k + 1; if (n * k > 9e6) return null; const L = new Uint16Array((n + 1) * w); for (let i = n - 1; i >= 0; i--) for (let j = k - 1; j >= 0; j--) L[i * w + j] = x[s + i] === y[s + j] ? L[(i + 1) * w + j + 1] + 1 : Math.max(L[(i + 1) * w + j], L[i * w + j + 1]);
    for (let i = 0, j = 0; i < n && j < k;) if (x[s + i] === y[s + j]) m.set(s + i++, s + j++); else if (L[(i + 1) * w + j] >= L[i * w + j + 1]) i++; else j++; return m; };
  const P = pairs(O, A), Q = pairs(O, B); if (!P || !Q) return Gravity.text(o, a, b);
  const out = []; let i = 0, x = 0, y = 0; for (let k = 0; k <= O.length; k++) { const end = k === O.length; if (!end && !(P.has(k) && Q.has(k))) continue; const p = end ? A.length : P.get(k), q = end ? B.length : Q.get(k), u = O.slice(i, k).join(""), v = A.slice(x, p).join(""), z = B.slice(y, q).join(""); out.push(v === u ? z : z === u || v === z ? v : z + (/\s$/.test(z) || !z ? "" : " ") + v); if (!end) out.push(O[k]); i = k + 1; x = p + 1; y = q + 1; }
  return out.join("");
};
Gravity.set = (o = [], a = [], b = []) => [...new Set([...a, ...b])].filter(x => o.includes(x) ? a.includes(x) && b.includes(x) : true);
if (typeof module !== "undefined") module.exports = Gravity;
