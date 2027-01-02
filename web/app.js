let flame, lit = "", choosing, chosen; // the moving fire (fire.js), how it's lit, and colors on their way to being kept
const places = $("#places"), bodies = new Map(); // by the planet's id
const metals = ["silver", "gold", "copper", "red", "blue", "green", "violet", "black"];
const make = (tag, props = {}, ...kids) => { const e = Object.assign(document.createElement(tag), props); e.append(...kids); return e; };

/* A planet's picture: one of our logos as it is, or any picture set in a metal ring. */
function dress(pic, p){
  const now = JSON.stringify([p.pic, p.ring, p.fill, p.light, p.placeholder, p.pic ? "" : p.letter || p.name]);
  if (pic.now === now) return;
  pic.now = now;
  const shown = p.pic ? make("img", {src: p.pic, alt: "", draggable: false}) : make("span", {className: "letter", textContent: [...(p.letter || p.name)][0]?.toUpperCase() || "?"});
  if (p.icon) pic.dataset.planet = p.icon; else delete pic.dataset.planet;
  if (p.ring) {
    pic.dataset.ring = p.ring;
    const logo = p.pic?.startsWith("img/"); // ours fill the disc
    pic.replaceChildren(make("span", {className: "disc" + (p.fill || logo && !p.icon ? " fill" : "") + (p.light ? " light" : "")}, shown), make("img", {className: "rim", src: `img/ring-${p.ring}.webp`, alt: "", draggable: false}));
  } else { delete pic.dataset.ring; pic.replaceChildren(shown); }
  if (p.placeholder) pic.append(make("span", {className: "plus", innerHTML: icons.plus})); // still to be given an app
}

/* The solar system, filling the window. All planets share one speed, so they never catch up with each
   other; how far apart they start is worked out so that none touches another on the way round. */
const system = (() => {
  const root = $("#system"), orbits = [], TAU = Math.PI * 2;
  let W, H, now, turn = 0, last = 0;
  const rocks = make("canvas", {id: "belt"}), belt = makeBelt(rocks, "img/rocks.webp", () => now && place());
  root.prepend(rocks);

  // where everything is after a turn, from the middle of the window
  function at(s, turn){
    const out = [];
    s.ring.forEach((p, i) => {
      const a = s.start[i] + turn, o = s.size[i], x = Math.cos(a) * o.rx, y = Math.sin(a) * o.ry;
      out.push({p, x, y, s: o.px});
      p.moons.forEach((m, j) => {
        // three times round for one of the planet's, and always outside when that is above or below the sun
        const b = Math.PI + a * 3 + j * TAU / p.moons.length, my = y + s.moon.down;
        out.push({p: m, x: x + Math.cos(b) * s.moon.rx, y: my + Math.sin(b) * s.moon.ry, s: s.moon.px, up: Math.sin(b) < 0, of: p});
      });
    });
    return out;
  }
  // the smallest gap between any two planets (and their names) in a whole turn
  function room(s){
    const n = s.moons ? 60 : 36; let worst = 1e9;
    for (let k = 0; k < n; k++) {
      const all = at(s, k * TAU / n);
      for (let i = 0; i < all.length; i++) {
        const a = all[i], r = a.s / 2 * (a.p.id === "saturna" && !a.p.ring ? 1.3 : 1); // Saturn's rings reach further out
        worst = Math.min(worst, Math.hypot(a.x, a.y) - r - s.sun / 2);
        for (let j = 0; j < all.length; j++) {
          if (i === j) continue;
          const b = all[j];
          if (i < j) worst = Math.min(worst, Math.hypot(a.x - b.x, a.y - b.y) - r - b.s / 2);
          // b's name against a's disc
          const w = b.p.wide * s.name / 2, h = s.name * 1.2, top = b.up ? b.y - b.s / 2 - 2 - h : b.y + b.s / 2 + 4;
          const dx = Math.max(0, Math.abs(a.x - b.x) - w), dy = Math.max(0, top - a.y, a.y - top - h);
          worst = Math.min(worst, Math.hypot(dx, dy) - r + 4);
          if (i < j) { // names against each other
            const w2 = a.p.wide * s.name / 2, t2 = a.up ? a.y - r - 2 - h : a.y + r + 4;
            worst = Math.min(worst, Math.max(Math.abs(a.x - b.x) - w - w2, Math.abs(top - t2) - h) + 3);
          }
        }
        if (worst < s.enough) return worst;
      }
    }
    return worst;
  }
  function sizes(ring, moons, f){
    const n = ring.length, k = Math.max(.55, Math.min(1.7, W / 1180, H / 760)) * f, usual = n === 3;
    const px = i => (ring[i].id === "plutonia" ? 64 : usual ? [74, 96, 98][i] : {pallas: 78, jupitoria: 104, saturna: 90, venus: 80, mars: 74}[ring[i].id] || 92) * k, name = Math.max(13, Math.min(32, Math.max(18 * f, 22 * k)));
    // the outermost planet and its name just fit inside the window
    const wide = Math.max(98 * .64 * k, ...ring.map(p => p.wide * name / 2)), sun = 168 * k;
    const far = [0]; // from ring to ring; those beside the asteroid belt are further away
    for (let i = 1; i < n; i++) far.push(far[i - 1] + (ring[i].id === "pallas" || ring[i - 1].id === "pallas" ? 1.8 : 1));
    const step = i => far[i] / far[n - 1];
    const fx = i => usual ? [.43, .7, 1][i] : n < 3 ? [n === 1 ? .7 : .6, 1][i] : (n > 4 ? .36 : .43) + (n > 4 ? .64 : .57) * step(i);
    const fy = i => usual ? [.6, .71, 1][i] : n < 3 ? [n === 1 ? .74 : .65, 1][i] : .56 + .44 * step(i) ** 1.3;
    const fire = {rx: W / 2 - Math.max(26, W * .055), ry: H / 2 - Math.max(24, H * .085)}; // everything stays inside it
    let rx = fire.rx - wide - 6, ry = fire.ry - 98 * k / 2 - name * 1.1 - 4;
    const near = Math.max(0, ...ring.map((p, i) => p.moons.length ? px(i) : 0)), moon = {rx: 122 * k, ry: usual ? 104 * k : near / 2 + 56 * k, px: 46 * k, down: 14 * k};
    ring.forEach((p, i) => { // moons stay inside the window too
      if (!p.moons.length) return;
      rx = Math.min(rx, (fire.rx - moon.rx - Math.max(moon.px, ...p.moons.map(m => m.wide * name)) / 2 - 4) / fx(i));
      ry = Math.min(ry, (fire.ry - moon.ry - moon.down - moon.px / 2 - name * 1.2 - 6) / fy(i));
    });
    const size = ring.map((p, i) => ({rx: Math.max(rx * fx(i), i ? 0 : sun / 2 + 74 * f), ry: ry * fy(i), px: px(i)}));
    if (usual) moon.rx = Math.max(76 * k, Math.min(moon.rx, size[1].rx - sun / 2 - 30 * k));
    return {ring, size, moons, name, k, f, start: [], moon, fire, sun: n ? Math.max(44, Math.min(sun, 2 * (size[0].ry - size[0].px / 2 - 5))) : sun};
  }
  // try many arrangements and take the roomiest
  function plan(){
    // Solarium is the fire round all of them; what used to go round it has an orbit of its own
    const all = [...bodies.values()].filter(p => p.id !== "earth"), ring = all.filter(p => p.at === "" || p.at === "earth"), moons = all.length - ring.length - all.filter(p => p.at === "sun").length;
    if (!ring.length) return {...sizes(ring, 0, 1), start: []};
    for (const p of ring) p.moons = all.filter(m => m.at === p.id);
    let best = null, most = -1e9;
    for (let f = 1; f > .42; f *= .92) {
      const s = sizes(ring, moons, f);
      for (let step = .06; step < .95; step += .0137) {
        s.start = ring.map((p, i) => .75 + TAU * i * step); s.enough = best && best.f === f ? most : -1e9;
        const r = room(s);
        if (!best || best.f !== f || r > most) { if (best && best.f !== f && r <= most) continue; most = r; best = {f, start: s.start, s}; }
      }
      if (most > 5) break;
    }
    best.s.start = best.start; best.s.gap = most;
    return best.s;
  }
  let later;
  function measure(quick){
    if (!bodies.size) return;
    W = innerWidth; H = innerHeight;
    clearTimeout(later);
    if (quick === true && now) { // the window is being dragged: the same arrangement for now
      const {ring, moons, f, start} = now;
      now = {...sizes(ring, moons, f), start}; later = setTimeout(measure, 250);
    } else now = plan();
    const rounds = [...now.size, ...now.ring.filter(p => p.moons.length).map(p => ({...now.moon, of: p}))];
    while (orbits.length < rounds.length) { const o = make("i", {className: "orbit"}); orbits.push(o); root.prepend(o); }
    while (orbits.length > rounds.length) orbits.pop().remove();
    rounds.forEach((o, i) => {
      Object.assign(orbits[i].style, {width: o.rx * 2 + "px", height: o.ry * 2 + "px", transform: ""});
      orbits[i].classList.toggle("moon", !!o.of); orbits[i].of = o.of;
    });
    root.style.setProperty("--name", now.name + "px");
    lay(); burn();
    for (const x of at(now, 0)) x.p.el.style.setProperty("--s", x.s + "px");
    $(".sun", root).style.setProperty("--s", now.sun + "px");
    place();
  }
  // the asteroid belt, along the orbit of Pallas: as wide as the orbits beside it leave room for
  function lay(){
    const i = now.ring.findIndex(p => p.id === "pallas"), o = now.size[i];
    if (!o) return belt.clear();
    const near = way => Math.min(70 * now.k, ...[i - 1, i + 1].filter(j => now.size[j]).map(j => Math.abs(now.size[j][way] - o[way]) * .62));
    belt.lay(W, H, o.rx, o.ry, near("rx"), near("ry"), now.k);
  }
  // the fire is a picture of a circle, .74 as wide as the picture, stretched round the whole system
  function burn(){
    const p = bodies.get("earth"), {rx, ry} = now.fire; if (!p) return;
    Object.assign($("img", p.el).style, {width: rx * 2 / .74 + "px", height: ry * 2 / .74 + "px"});
    p.el.style.setProperty("--low", ry + "px");
  }
  function place(){
    const all = at(now, turn);
    for (const {p, x, y, s, up, of} of all) {
      const el = p.el, top = y - s / 2, side = Math.max(0, W / 2 - 130);
      // keep the description inside the window when its planet is near an edge
      el.style.setProperty("--dx", Math.max(-side, Math.min(side, x)) - x + "px");
      el.classList.toggle("under", H / 2 + top < 110);
      el.style.transform = `translate(${x}px,${top}px)`;
      el.classList.toggle("above", !!up); // a moon's name stays clear of its planet
      el.style.zIndex = of ? up ? 5 : 7 : ""; // behind its planet, and in front
    }
    belt.draw(turn);
    for (const o of orbits) if (o.of) { const c = all.find(x => x.p === o.of); o.style.transform = `translate(${c.x}px,${c.y + now.moon.down}px)`; }
  }
  function move(t){
    // hold still while someone is aiming at a planet
    if (now && last && !$(".planet:is(:hover,:focus-visible)", root)) { turn += Math.min(100, t - last) * .00006; place(); }
    last = t; requestAnimationFrame(move);
  }
  addEventListener("resize", () => measure(true));
  document.fonts.ready.then(() => { for (const p of bodies.values()) p.wide = 0; widths(); measure(); });
  if (!still) requestAnimationFrame(move);

  // how wide each name is, for a letter size of 1
  function widths(){
    const size = parseFloat(root.style.getPropertyValue("--name")) || 22;
    for (const p of bodies.values()) if (!p.wide) p.wide = $("b", p.el).getBoundingClientRect().width / size || 4;
  }
  let shape = "";
  return {
    show(list){
      for (const [id, p] of bodies) if (!list.some(x => x.id === id)) { p.el.remove(); bodies.delete(id); }
      const old = new Map(bodies); bodies.clear(); // in their new order
      for (const x of list) {
        let p = old.get(x.id);
        if (!p) {
          const fire = x.id === "earth"; // Solarium itself: only to look at, the gear has its settings
          const el = make(fire ? "div" : "button", fire ? {} : {type: "button"}, make("span", {className: "pic"}), make("b", {hidden: fire}), make("span", {className: "tip", hidden: fire}));
          if (x.id === "earth") { el.id = "earth"; $(".pic", el).innerHTML = '<img src="img/solarium-fire.webp" alt="" draggable="false">'; flame = moveFire($("img", el)); flame.el = el; lit = ""; light(state.fire); }
          el.dataset.id = x.id;
          p = {el, id: x.id, moons: [], wide: 0};
          if (!fire) { el.onclick = () => start(x.id); el.oncontextmenu = () => { openAt(() => edit(x.id)); }; }
        }
        if (p.at !== x.at || p.name !== x.name) p.wide = 0;
        p.at = x.at; p.name = x.name;
        const el = p.el, middle = x.at === "sun", kind = x.id === "earth" ? "halo" : "body " + (middle ? "sun" : x.at && x.at !== "earth" ? "planet a-moon" : "planet");
        for (const c of ["sun", "planet", "a-moon", "body", "halo"]) el.classList.toggle(c, kind.split(" ").includes(c));
        if (middle) { el.style.transform = ""; el.style.zIndex = ""; el.classList.remove("under", "above"); }
        if (x.ring) el.dataset.metal = x.ring; else delete el.dataset.metal;
        if (x.id !== "earth") dress($(".pic", el), x);
        const name = $("b", el), tip = $(".tip", el), text = x.found ? x.about : state.looking && x.looked ? `Looking for ${x.name}…` : x.builtIn ? `${x.name} isn't on this PC yet. Click to get it.` : `I can't find ${x.name}. Click to show me where it is.`;
        if (name.textContent !== x.name) name.textContent = x.name;
        if (tip.textContent !== text) tip.textContent = text;
        el.classList.toggle("missing", !x.found); el.classList.toggle("placeholder", !!x.placeholder);
        if (!el.isConnected) root.append(el);
        bodies.set(x.id, p);
      }
      // with nothing in the middle, there's still a sun
      if (list.some(x => x.at === "sun")) bare.remove(); else if (!bare.isConnected) root.append(bare);
      const s = JSON.stringify(list.map(x => [x.id, x.at, x.name]));
      if (s !== shape) { shape = s; widths(); measure(); }
    },
    get plan(){ return now; }, at: t => at(now, t),
  };
})();
const bare = make("button", {type: "button", className: "body sun", onclick: () => openAt(() => part("add"))},
  make("span", {className: "pic"}, make("img", {src: "img/sun.webp", alt: ""})), make("b", {textContent: "The sun"}), make("span", {className: "tip", textContent: "It doesn't open anything yet. Click to add an app."}));

const planet = id => state.planets.find(p => p.id === id);
async function start(id){
  const p = planet(id), {el} = bodies.get(id), name = p.name;
  if (el.classList.contains("opening") || el.choosing) return;
  if (p.placeholder) return openAt(() => part("add", id));
  el.classList.add("opening");
  say(`Opening ${name}…`, 0);
  try {
    const j = await ask("open?id=" + id);
    if (j.missing && p.builtIn) { say(""); el.classList.remove("opening"); return getApp(p); }
    if (j.missing) { say(`I can't find ${name}. Show me where it is.`, 9000); el.classList.remove("opening"); await choose(id); return; }
    say(j.already ? `${name} is already open.` : `Opening ${name}…`, j.already ? 2500 : 5000);
    await new Promise(r => setTimeout(r, j.already ? 300 : 2500)); // a second click right away shouldn't open it twice
  } catch (e) { say(e.message, 9000); }
  el.classList.remove("opening");
}
/* One of our own apps that isn't on this PC: get it, or show where it is. */
function getApp(p){
  const box = $("#get"), [no, own, go] = box.querySelectorAll("button");
  $("p", box).textContent = `${p.name} isn't on this PC, or Solarium can't find it. Download it, unzip it and click ${p.name} again, and it opens.`;
  box.hidden = false; go.focus();
  no.onclick = () => box.hidden = true;
  own.onclick = () => { box.hidden = true; choose(p.id); };
  go.onclick = async () => { box.hidden = true; try { await ask("download?id=" + p.id); say(`The page of ${p.name} opens in your browser.`, 5000); } catch (e) { say(e.message, 9000); } };
}
async function choose(id){
  const {el} = bodies.get(id);
  if (el.choosing) return;
  el.choosing = true;
  try {
    const j = await ask("choose?id=" + id);
    if (!j.cancelled) say("Got it. It's ready.");
    return j.cancelled ? id : j.id;
  } catch (e) { say(e.message, 9000); return id; }
  finally { el.choosing = false; }
}

const noxText = "Use this layout";
/* The dialog behind the gear: the list, adding an app, and changing a planet. */
let editing = "", programs = [], listNote = "", filling = "", fromEdit = false, home = "";
function openAt(go){ home = ""; if (!places.open) places.showModal(); go(); } // straight to a part, which then ends the visit
function done(){ if (home) part(home); else places.close(); }
function part(name, forPlanet = ""){
  filling = forPlanet; fromEdit = false;
  if (name === "add") $("#add-title").textContent = !filling ? "Add an app or website" : planet(filling).placeholder ? "Choose what it opens" : `What should ${planet(filling).name} open?`;
  places.dataset.on = name; for (const s of places.children) s.hidden = s.dataset.part !== name;
  places.scrollTop = 0; $("#nox").textContent = noxText;
  if (name !== "edit" && name !== "planets") editing = "";
  if (name !== "system" && name !== "planets") changing = "";
  if (name === "add") { $("#find").value = ""; $("#find").placeholder = "Search your apps, or type a website"; programs = []; listNote = "Looking through your Start menu…"; listPrograms(); $("#find").focus();
    ask("programs").then(j => { programs = j.programs; listNote = programs.length ? "" : "Windows gave no apps. The button below lets you find one on your PC."; listPrograms(); }, e => { listNote = e.message; listPrograms(); }); }
}
function row(p){
  const li = make("li"), steps = make("div", {className: "steps"});
  li.dataset.row = p.id;
  for (const by of [-1, 1]) {
    const b = make("button", {type: "button", innerHTML: icons[by < 0 ? "back" : "next"], onclick: () => tell(`step?id=${p.id}&by=${by}`)});
    b.dataset.by = by; steps.append(b);
  }
  li.append(make("span", {className: "pic"}), make("b"), make("span", {className: "path"}), steps, make("button", {type: "button", className: "change", textContent: "Change", onclick: () => edit(p.id)}));
  return li;
}
function showList(){
  const list = $("#mine"), order = [];
  for (const p of state.planets.filter(p => p.at === "sun")) order.push(p);
  for (const p of state.planets.filter(p => p.id !== "earth" && (p.at === "" || p.at === "earth"))) order.push(p, ...state.planets.filter(m => m.at === p.id));
  // keep the rows, so that a button being used isn't replaced under the mouse
  const rows = new Map([...list.children].map(li => [li.dataset.row, li]));
  order.forEach((p, i) => {
    const li = rows.get(p.id) || row(p); rows.delete(p.id);
    if (list.children[i] !== li) { const f = li.contains(document.activeElement) && document.activeElement; list.insertBefore(li, list.children[i] || null); f && f.focus(); }
    li.classList.toggle("goes-round", !!p.at && p.at !== "sun" && p.at !== "earth");
    dress($(".pic", li), p);
    $("b", li).textContent = p.name;
    const where = $(".path", li), text = p.placeholder ? "A placeholder: nothing yet" : p.found ? p.path : state.looking && p.looked ? "Looking…" : p.path ? "Not there any more: " + p.path : "Not found yet";
    where.textContent = where.title = text;
    const near = order.filter(q => q.at === p.at), n = near.indexOf(p);
    for (const b of li.querySelectorAll("[data-by]")) {
      b.disabled = !near[n + +b.dataset.by];
      b.title = +b.dataset.by < 0 ? "Nearer the sun" : "Farther from the sun"; b.setAttribute("aria-label", `${p.name}: ${b.title.toLowerCase()}`);
    }
    $(".steps", li).style.visibility = near.length > 1 ? "" : "hidden";
    $(".change", li).setAttribute("aria-label", "Change " + p.name);
  });
  for (const li of rows.values()) li.remove();
  $("#look").disabled = state.looking;
  $("#look").textContent = state.looking ? "Looking…" : "Look again";
  $("#look").hidden = !state.planets.some(p => p.looked);
}
const globe = '<svg viewBox="0 0 24 24" width="30" height="30" fill="none" stroke="currentColor" stroke-width="1.4"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c5.5 5.5 5.5 12.5 0 18M12 3c-5.5 5.5-5.5 12.5 0 18"/></svg>';
const looksLikeSite = s => /^https?:\/\/\S+$/i.test(s) || /^([\w\u00a1-\uffff-]+\.)+[a-z\u00a1-\uffff]{2,}(:\d+)?([/?#]\S*)?$/i.test(s) && !/\.(exe|lnk|bat|cmd)$/i.test(s) || /^(localhost|\d+\.\d+\.\d+\.\d+)(:\d+)?([/?#]\S*)?$/i.test(s);
function listPrograms(){
  const want = $("#find").value.trim().toLowerCase(), fits = p => p.name.toLowerCase().includes(want), rows = [];
  const site = looksLikeSite(want) && $("#find").value.trim();
  if (site || !want) rows.push(make("li", {}, make("button", {type: "button", onclick: () => site ? add("site=" + encodeURIComponent(site)) : ($("#find").value = "", $("#find").placeholder = "example.com", $("#find").focus())}, make("i", {innerHTML: globe}), make("span", {}, site ? "Open " + site : "A website", make("small", {textContent: site ? "A website, in your own browser" : "Type or paste its address above"})))));
  // our own apps stand among the others: on top they'd fill a small window, as if there were nothing else
  const all = [...state.gone, ...programs.filter(p => !state.gone.some(q => q.name === p.name))].sort((a, b) => a.name.localeCompare(b.name));
  for (const p of all.filter(fits)) {
    const ours = "about" in p, icon = make("img", {loading: "lazy", src: ours ? `img/${p.id}.webp` : "/api/program-icon?program=" + p.id, alt: ""});
    if (ours) icon.className = "round"; else icon.onerror = () => icon.remove();
    rows.push(make("li", {}, make("button", {type: "button", onclick: () => add((ours ? "app=" : "program=") + p.id)}, make("i", {}, icon), ours ? make("span", {}, p.name, make("small", {textContent: p.about})) : p.name)));
  }
  $("#how-many").textContent = listNote ? "" : want && !site ? `${all.filter(fits).length} of ${all.length} apps` : `${all.length} apps on this PC. Scroll to see them all.`;
  if (listNote || !rows.length) rows.push(make("p", {textContent: listNote || "Nothing here by that name. The button below lets you find it on your PC."}));
  $("#programs").replaceChildren(...rows);
}
let adding = false;
async function add(what){
  if (adding) return;
  adding = true;
  if (what.startsWith("site=")) say("Looking at the website…", 0);
  try {
    const j = await ask(filling ? `choose?id=${filling}&${what}` : "add?" + what);
    if (!j.cancelled) edit(j.id);
    if (what.startsWith("site=")) say("");
  } catch (e) { say(e.message, 9000); }
  adding = false;
}
function edit(id){ part("edit"); editing = id; $("#its-name").value = ""; $("#its-remove").textContent = "Remove"; $("#its-ring").replaceChildren(); showEdit(); }
function showRings(box, p, pick){
  if (!box.children.length) for (const c of ["", ...metals]) {
    const b = make("button", {type: "button", title: c ? c[0].toUpperCase() + c.slice(1) : "No ring", onclick: () => pick(c)}, c ? make("img", {src: `img/ring-${c}.webp`, alt: c}) : "None");
    b.dataset.color = c; if (!c) b.className = "none"; box.append(b);
  }
  for (const b of box.children) b.setAttribute("aria-pressed", b.dataset.color === p.ring);
  box.firstChild.hidden = !p.pic;
}
function showEdit(){
  const p = planet(editing);
  if (!p) return; // news of it is on its way
  dress($("#look-at .pic"), p);
  if (p.ring) $("#look-at").dataset.metal = p.ring; else delete $("#look-at").dataset.metal;
  const name = $("#its-name");
  if (document.activeElement !== name || !name.value) name.value = p.name;
  $("#its-app output").textContent = p.placeholder ? "Nothing yet" : p.found ? p.path : "Not found yet";
  $("#its-choose").textContent = p.placeholder ? "Choose what it opens" : "Change";
  $("#its-own").textContent = p.builtIn ? "Its own logo" : p.site ? "The website's icon" : "The app's icon"; $("#its-own").hidden = p.placeholder || p.builtIn && p.ownPicture && (!p.ring || p.usual);
  showRings($("#its-ring"), p, c => tell(`ring?id=${editing}&color=${c}`));
  const where = $("#its-place select"), others = state.planets.filter(q => q.at === "" && q.id !== p.id && q.id !== "earth");
  const opts = [["", "On a ring of its own"], ["sun", "In the middle, as the sun"], ...others.map(q => [q.id, `Going round ${q.name}, as a moon`])];
  const elsewhere = state.systems.filter(x => !x.now).map(x => ["to:" + x.id, x.name]), key = JSON.stringify([opts, elsewhere]), option = ([value, textContent]) => make("option", {value, textContent});
  if (where.now !== key) {
    where.now = key; where.replaceChildren(...opts.map(option));
    if (elsewhere.length) where.append(make("optgroup", {label: "Move it to another system"}, ...elsewhere.map(option)));
  }
  where.value = p.at === "earth" ? "" : p.at;
}
$("#its-name").onchange = e => tell("name?id=" + editing, e.target.value).then(showEdit);
$("#its-name").onkeydown = e => { if (e.key === "Enter") e.target.blur(); };
$("#its-choose").onclick = () => { const id = editing; part("add", id); fromEdit = true; };
$("#its-place select").onchange = async e => {
  const to = e.target.value, p = planet(editing);
  if (!to.startsWith("to:")) return tell(`place?id=${editing}&at=${to}`).then(showEdit);
  try { await ask(`send?id=${editing}&to=${to.slice(3)}`); done(); say(`${p.name} is now in ${state.systems.find(x => x.id === to.slice(3)).name}.`); }
  catch (err) { say(err.message, 9000); showEdit(); }
};
$("#its-own").onclick = () => tell("own-picture?id=" + editing);
$("#its-picture").onclick = () => $("#its-file").click();
async function sendPicture(e, where){
  const f = e.target.files[0]; e.target.value = "";
  if (!f) return;
  try {
    const m = await createImageBitmap(f).catch(() => { throw Error("I can't read that picture. Try a PNG or JPG."); });
    // its middle, as a square, unless parts of it are see-through: then all of it
    const c = make("canvas"), g = c.getContext("2d"), draw = (n, w, h) => { const k = n / Math.max(w, h); c.width = c.height = Math.round(n); g.imageSmoothingQuality = "high"; g.drawImage(m, (n - m.width * k) / 2, (n - m.height * k) / 2, m.width * k, m.height * k); };
    draw(64, m.width, m.height);
    const k = 64 / Math.max(m.width, m.height), x = 32 - m.width * k / 2, y = 32 - m.height * k / 2, inside = g.getImageData(Math.ceil(x), Math.ceil(y), Math.max(1, Math.floor(m.width * k) - 1), Math.max(1, Math.floor(m.height * k) - 1)).data;
    const solid = !inside.some((v, i) => i % 4 === 3 && v < 250), short = Math.min(m.width, m.height), long = Math.max(m.width, m.height);
    if (solid) draw(Math.min(512, short), short, short); else draw(Math.min(512, long), long, long);
    await ask(where, await new Promise(r => c.toBlob(r, "image/png")));
  } catch (err) { say(err.message, 9000); }
}
$("#its-file").onchange = e => sendPicture(e, "picture?id=" + editing);
$("#its-remove").onclick = async e => {
  const p = planet(editing);
  if (!p) return;
  if (e.target.textContent === "Remove") { e.target.textContent = "Really remove it?"; return; }
  try { await ask("remove?id=" + p.id); say(`${p.name} is gone from your sky.${p.placeholder ? "" : " The app itself is still on your PC."}`, 6000); done(); } catch (err) { say(err.message, 9000); }
};
$("#places-open").onclick = () => { home = "list"; part("list"); places.showModal(); };
$("#places-close").onclick = () => places.close();
$("#add-open").onclick = () => part("add");
$("#browse").onclick = () => add("");
$("#find").oninput = () => listPrograms();
$("#find").onkeydown = e => { if (e.key === "Enter" && looksLikeSite(e.target.value.trim())) { e.preventDefault(); $("#programs button").click(); } };
for (const b of places.querySelectorAll("[data-back]")) b.onclick = () => fromEdit ? edit(filling) : done();
places.addEventListener("pointerdown", e => { if (e.target === places) places.close(); });
places.addEventListener("close", () => document.body.append($("#say")));
$("#look").onclick = () => tell("look");

/* The other solar systems: a row of their logos, to flip between. */
const here = () => state.systems.find(x => x.now);
let changing = "", shown = "";
function flip(id){ if (id !== here().id) tell("system-go?id=" + id); }
async function newSystem(){
  try { const j = await ask("system-new"); openAt(() => changeSystem(j.id)); } catch (e) { say(e.message, 9000); }
}
function changeSystem(id){ part("system"); changing = id; $("#system-remove").textContent = "Remove this system"; $("#system-name").value = ""; showSystem(); $("#system-name").focus(); $("#system-name").select(); }
function showSystem(){
  const x = state.systems.find(x => x.id === changing), name = $("#system-name");
  if (!x) return; // news of it is on its way
  dress($("#system-look"), x);
  if (x.ring) $("#system-look").dataset.metal = x.ring; else delete $("#system-look").dataset.metal;
  if (document.activeElement !== name || !name.value) { name.value = x.name; if (document.activeElement === name) name.select(); }
  $("#system-own").hidden = x.ownPicture;
  $("#system-ring").parentNode.hidden = x.ownPicture; // its sun's ring, then
  showRings($("#system-ring"), x, c => tell(`system-ring?id=${changing}&color=${c}`));
  $("#system-start").hidden = !x.unused;
  for (const b of $("#system-start .set").children) b.setAttribute("aria-pressed", !!b.dataset.with === x.count > 0);
  $("#system-remove").style.visibility = state.systems.length > 1 ? "" : "hidden";
}
function showSystems(){
  const nav = $("#systems"), x = here(), rows = new Map([...nav.children].map(b => [b.dataset.system, b]));
  state.systems.forEach((x, i) => {
    let b = rows.get(x.id); rows.delete(x.id);
    if (!b) {
      b = make("button", {type: "button", onclick: () => x.id === here().id ? openAt(() => changeSystem(x.id)) : flip(x.id), oncontextmenu: () => openAt(() => changeSystem(x.id))}, make("span", {className: "pic"}), make("span"));
      b.dataset.system = x.id;
    }
    if (nav.children[i] !== b) nav.insertBefore(b, nav.children[i] || null);
    dress(b.firstChild, x);
    b.lastChild.textContent = x.name; b.lastChild.hidden = !x.now;
    b.title = x.now ? `${x.name}. Click to change its name and logo.` : `Go to ${x.name}`;
    b.setAttribute("aria-label", b.title);
    if (x.now) b.setAttribute("aria-current", "true"); else b.removeAttribute("aria-current");
  });
  const add = rows.get("+") || make("button", {type: "button", className: "new", title: "New solar system", innerHTML: icons.plus, onclick: newSystem});
  add.dataset.system = "+"; add.setAttribute("aria-label", add.title); rows.delete("+");
  if (nav.lastChild !== add) nav.append(add);
  for (const b of rows.values()) b.remove();
  dress($("#this-system .pic"), x); $("#places-title").textContent = x.name;
  if (shown && shown !== x.id) { const s = $("#system"); s.classList.remove("arrive"); s.offsetWidth; s.classList.add("arrive"); } // it comes in from afar
  shown = x.id;
}
$("#system").addEventListener("animationend", e => { if (e.target === e.currentTarget) e.target.classList.remove("arrive"); });
$("#system-change").onclick = () => changeSystem(here().id);
$("#system-name").onchange = e => tell("system-name?id=" + changing, e.target.value).then(showSystem);
$("#system-name").onkeydown = e => { if (e.key === "Enter") e.target.blur(); };
$("#system-picture").onclick = () => $("#system-file").click();
$("#system-file").onchange = e => sendPicture(e, "system-picture?id=" + changing);
$("#system-own").onclick = () => tell("system-own-picture?id=" + changing);
$("#system-done").onclick = done;
$("#system-remove").onclick = async e => {
  const x = state.systems.find(x => x.id === changing);
  if (!x) return;
  if (e.target.textContent === "Remove this system") { e.target.textContent = x.count ? `Really remove it and its ${x.count === 1 ? "planet" : x.count + " planets"}?` : "Really remove it?"; return; }
  try { await ask("system-remove?id=" + x.id); places.close(); say(`${x.name} is gone. The apps themselves are still on your PC.`, 6000); } catch (err) { say(err.message, 9000); }
};
addEventListener("keydown", e => { // the arrow keys flip too
  const by = {ArrowLeft: -1, ArrowRight: 1}[e.key], n = state?.systems.length;
  if (!by || n < 2 || e.repeat || places.open) return;
  flip(state.systems[(state.systems.indexOf(here()) + by + n) % n].id);
});

/* The planets that come with Solarium. */
const sets = {
  "Our solar system": {"sol-mercury": "Mercury", "sol-venus": "Venus", "sol-earth": "Earth", "sol-moon": "Moon", "sol-mars": "Mars", "sol-jupiter": "Jupiter", "sol-saturn": "Saturn", "sol-uranus": "Uranus", "sol-neptune": "Neptune"},
  "Rocky worlds": {"rocky-desert": "Desert", "rocky-ocean": "Ocean", "rocky-jungle": "Jungle", "rocky-violet": "Violet", "rocky-lava": "Lava", "rocky-crater": "Craters"},
  "Gas giants": {"gas-amber": "Amber", "gas-blue": "Blue", "gas-violet": "Violet", "gas-green": "Green", "gas-ringed": "Ringed gold", "gas-rose": "Ringed rose"},
  "Ice worlds and moons": {"ice-blue": "Blue ice", "ice-cracked": "Cracked ice", "ice-dark": "Dark ice", "moon-sulfur": "Sulfur", "moon-rust": "Rust", "moon-pearl": "Pearl"},
  "Stars": {"star-gold": "Gold", "star-orange": "Orange", "star-red": "Red", "star-blue": "Blue", "star-white": "White", "star-eclipse": "Eclipse"},
};
function pickPlanet(){
  const now = changing ? state.systems.find(x => x.id === changing) : planet(editing), back = changing ? (id => () => changeSystem(id))(changing) : (id => () => edit(id))(editing), where = changing ? "system-icon?id=" + changing : "icon?id=" + editing;
  part("planets"); $("#planets-back").onclick = back;
  $("#planets").replaceChildren(...Object.entries(sets).flatMap(([title, set]) => [make("h2", {textContent: title}), make("div", {}, ...Object.entries(set).map(([id, name]) => {
    const b = make("button", {type: "button", onclick: async () => { try { await ask(`${where}&name=${id}`); back(); } catch (e) { say(e.message, 9000); } }}, make("img", {src: `img/planets/${id}.webp`, alt: "", loading: "lazy"}), name);
    b.setAttribute("aria-pressed", id === now?.icon);
    return b;
  }))]));
}
$("#its-planet").onclick = $("#system-planet").onclick = pickPlanet;
for (const b of $("#system-start .set").children) b.onclick = () => tell(`system-fill?id=${changing}&with=${b.dataset.with}`);

/* For someone new, and for a new version. */
$("#welcome-done").onclick = () => tell("welcome");
$("#welcome-blank").onclick = async () => { await tell("system-fill?id=" + here().id); await tell("welcome"); say("Click the sun to add your first app.", 6000); };
$("#welcome-nox").onclick = async () => { try { await ask("system-fill?with=nox&id=" + here().id); await ask("welcome"); say("Click a planet to open its app, or to get it.", 7000); } catch (e) { say(e.message, 9000); } };
$("#nox").onclick = async e => {
  if (e.target.textContent === noxText) { e.target.textContent = "Yes, use it"; say("Our apps get their usual places, names, pictures and rings back. Your other planets stay.", 9000); return; }
  try { await ask("system-fill?with=nox&id=" + here().id); places.close(); say("There it is. Click a planet to open its app, or to get it.", 7000); } catch (err) { e.target.textContent = noxText; say(err.message, 9000); }
};
let later = "";
/* The fire's colors: some to choose from, or your own three, and how much of it shows. */
const fires = {
  "Solarium": ["", "", "", "#1238c0", "#6ab4ff", "#8a3fd8"], "Violet": ["#5a1fd0", "#b48aff", "#ff5fd2"], "Northern lights": ["#0b8f7a", "#7dffb8", "#a04dff"], "Emerald": ["#067a4e", "#5ff0b0", "#3f8cff"],
  "Deep sea": ["#0a4f8f", "#3fe0d8", "#1f7bff"], "Ice": ["#4a8fc0", "#e6f6ff", "#8fd0ff"], "Real fire": ["#c93a06", "#ffb13d", "#ff2a1a"], "Gold": ["#a86a10", "#ffe08a", "#ff8a3c"],
  "Sunset": ["#b02a5c", "#ff9a4d", "#6a3df0"], "Crimson": ["#a30f1c", "#ff6a5a", "#ff2f8e"], "Rose": ["#c2306e", "#ffa6c9", "#9a5cff"], "Poison": ["#3f8a0c", "#d0ff5a", "#8a2be2"],
  "Silver": ["#5f6878", "#f0f3fa", "#9aa6c4"], "Raven": ["#3a3a46", "#b9b3a6", "#7a45d6"]};
function light(f){ // as it's kept, or while a color is being chosen
  if (!flame || !f) return; const now = JSON.stringify(f); if (now === lit) return; lit = now;
  flame.colors(f.main ? [f.main, f.second, f.accent] : null); flame.el.style.setProperty("--fire", f.strength / 100);
}
watch(s => { if (!choosing) light(s.fire); if (!$("[data-part=fire]").hidden && !choosing) showFire(); });
function setFire(f){ chosen = f; light(f); clearTimeout(choosing); choosing = setTimeout(async () => { await tell("fire?" + new URLSearchParams(f)); choosing = 0; chosen = null; showFire(); }, 200); }
function showFire(){
  const f = state.fire, own = Object.values(fires).every(([m, s, a]) => m !== f.main || s !== f.second || a !== f.accent), [m, s, a] = f.main ? [f.main, f.second, f.accent] : fires.Solarium.slice(3), box = $("#fires");
  if (!box.children.length) for (const [n, c] of Object.entries(fires)) { const [x, y, z] = c.slice(-3), b = make("button", {type: "button", onclick: () => setFire({main: c[0], second: c[1], accent: c[2], strength: +$("#fire-strength").value})}, make("i"), make("span", {textContent: n})); b.style.cssText = `--m:${x};--s2:${y};--a:${z}`; b.dataset.fire = n; box.append(b); }
  for (const b of box.children) b.setAttribute("aria-pressed", !own && fires[b.dataset.fire][0] === f.main && fires[b.dataset.fire][1] === f.second);
  for (const [id, v] of [["main", m], ["second", s], ["accent", a]]) if (document.activeElement !== $("#fire-" + id) || $("#fire-" + id).value !== v) $("#fire-" + id).value = v;
  if (document.activeElement !== $("#fire-strength")) $("#fire-strength").value = f.strength;
}
const picked = () => ({main: $("#fire-main").value, second: $("#fire-second").value, accent: $("#fire-accent").value, strength: +$("#fire-strength").value});
for (const id of ["main", "second", "accent"]) $("#fire-" + id).oninput = () => setFire(picked());
$("#fire-strength").oninput = e => setFire({...(chosen || state.fire), strength: +e.target.value});
$("#fire-open").onclick = () => { part("fire"); showFire(); };
$("#looks").onchange = e => tell("update-checks?on=" + +e.target.checked);
$("#look-newer").onclick = async () => { say("Looking…", 0); try { say((await ask("update-look")).found ? "There's a new version." : "You have the newest version."); } catch (e) { say(e.message, 9000); } };
$("#licenses").onclick = () => window.open("/licenses.txt", "terranova-licenses", "popup,width=760,height=760");
const topup = TopUpdate({app: "Solarium", button: $("#topup"), text: "It's fetched and checked, and Solarium opens again with your planets as they are.", colors: {main: "#ffc46b"}, async look(){ const j = await ask("update-look"); for (let i = 0; j.found && !state.update && i < 20; i++) await new Promise(r => setTimeout(r, 150)); return j.found ? state.update?.version || "" : ""; }, go: () => tell(state.update?.easy ? "update" : "update-page")});
function showNews(){
  topup.is(state.update?.version); topup.busy(state.update?.stage === "getting" ? `Getting it… ${state.update.percent}%` : "");
  $("#welcome").hidden = !state.welcome;
  $("#version").textContent = "Solarium " + state.version; $("#looks").checked = state.looks;
  const u = state.update, box = $("#newer"), [wait, go] = box.querySelectorAll("button"), busy = u?.stage === "getting";
  box.hidden = !u || !u.stage && !u.error; // that there is one is said by the button at the top (top.js); this is for how it goes
  if (!u) return;
  $("p", box).textContent = u.error || (busy ? `Getting Solarium ${u.version}… ${u.percent}%` : `Solarium ${u.version} is out.`);
  go.textContent = !u.easy ? "See it" : u.error ? "Try again" : "Update"; go.disabled = busy; wait.hidden = busy;
  go.onclick = () => tell(u.easy ? "update" : "update-page"); wait.onclick = () => { later = u.version; box.hidden = true; };
}

watch(() => { showNews(); system.show(state.planets); showSystems(); showList(); if (editing) showEdit(); if (changing) showSystem(); });
