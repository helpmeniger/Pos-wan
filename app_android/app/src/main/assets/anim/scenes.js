/* Décors et schémas partagés par les leçons animées HELP-ME. */
window.SC = (function () {
  "use strict";

  /** Bureau : pièce, table, écran (éteint par défaut), clavier, souris, pot à crayons, unité centrale, prise. */
  function deskSet(E, opt) {
    opt = opt || {};
    const $ = E.$, set = E.set();
    $("div", "room", set);
    $("div", "window-light", set, { left: "300px" }); $("div", "window-light", set, { left: "1650px" });
    $("div", "desk", set);
    const r = {};
    if (opt.outlet) {
      r.outlet = $("div", "outlet", set);
      $("div", "sock", r.outlet, { top: "18px" }); $("div", "sock", r.outlet, { top: "94px" });
      r.cable = $("div", "cable", set);
      r.plug = $("div", "plug", set);
    }
    if (opt.tower) {
      r.tower = $("div", "tower", set);
      $("div", "grill", r.tower);
      r.button = $("div", "powerbtn", r.tower); r.button.innerHTML = E.svgPower(52, "#9fb4cc", 5);
      $("div", "slot", r.tower); $("div", "usb", r.tower);
    } else {
      $("div", "pencils", set);
    }
    r.monitor = $("div", "monitor", set);
    r.screen = $("div", "screen", r.monitor);
    r.led = $("div", "led", r.monitor);
    $("div", "stand", set); $("div", "foot", set);
    r.keyboard = $("div", "keyboard", set);
    for (let y = 0; y < 3; y++) for (let x = 0; x < 15; x++) $("i", "", r.keyboard, { left: 16 + x * 52 + "px", top: 12 + y * 26 + "px" });
    r.mouse = $("div", "mousedev", set);
    r.set = set;
    return r;
  }

  /** Ordinateur portable (pièce aux tons roses, comme dans les vidéos d'origine). */
  function laptopSet(E) {
    const $ = E.$, set = E.set("laptop");
    $("div", "room pink", set);
    $("div", "desk", set, { top: "760px" });
    const r = { set };
    r.lscreen = $("div", "lscreen", set);
    r.screen = $("div", "screen", r.lscreen);
    $("div", "base", set); $("div", "deck", set);
    r.touchpad = $("div", "touchpad", set);
    r.pwr = $("div", "pwr", set);
    return r;
  }

  /** Schéma de souris (SVG) : met en valeur la partie utilisée. */
  function mouseSVG(part) {
    const hl = "#326fbf", base = "#f2f4f8", line = "#465063";
    const L = part === "left" || part === "double" ? hl : base, R = part === "right" ? hl : base, Wh = part === "wheel" ? hl : "#7a8496";
    return `<svg width="250" height="330" viewBox="0 0 250 330">
      <rect x="35" y="15" width="180" height="300" rx="88" fill="${base}" stroke="${line}" stroke-width="6"/>
      <path d="M41 103 L125 103 L125 21 C 75 21 41 50 41 103 Z" fill="${L}"/>
      <path d="M209 103 L125 103 L125 21 C 175 21 209 50 209 103 Z" fill="${R}"/>
      <line x1="125" y1="18" x2="125" y2="105" stroke="${line}" stroke-width="5"/>
      <line x1="38" y1="105" x2="212" y2="105" stroke="${line}" stroke-width="5"/>
      <rect x="112" y="38" width="26" height="48" rx="13" fill="${Wh}"/>
      ${part === "double" ? '<text x="83" y="78" font-size="34" font-weight="800" fill="#fff">×2</text>' : ""}
    </svg>`;
  }

  /** Carte de souris dont la partie mise en valeur suit le temps. */
  function mouseCard(E, plan) {           // plan: [[t0, t1, part, titre], ...]
    const cards = plan.map(([a, b, part, title]) => E.card(`${title}<svg width="250" height="330"></svg><small></small>`, a, b, { top: "120px", width: "330px" }));
    plan.forEach(([a, b, part], i) => {
      const c = cards[i], holder = c.querySelector("svg");
      holder.outerHTML = mouseSVG(part);
      if (part === "move") {
        const svg = c.querySelector("svg");
        E.track(t => { if (t >= a && t <= b) svg.style.transform = `translateX(${Math.sin((t - a) * 3.4) * 26}px)`; });
      }
      if (part === "wheel") {
        const svg = c.querySelector("svg");
        E.track(t => { if (t >= a && t <= b) svg.querySelector("rect:nth-of-type(2)").setAttribute("y", 38 + ((t - a) * 30 % 14)); });
      }
      if (part === "left" || part === "double" || part === "right") {
        const svg = c.querySelector("svg");
        E.track(t => { if (t >= a && t <= b) { const k = (Math.sin((t - a) * (part === "double" ? 14 : 7)) + 1) / 2; svg.style.filter = `brightness(${1 + 0.15 * k})`; } });
      }
    });
  }

  /** Carte du pavé tactile : doigts qui glissent ou tapotent. */
  function touchCard(E, a, b, title, gesture) {
    const c = E.card(`${title}<svg width="360" height="230" viewBox="0 0 360 230">
       <rect x="10" y="10" width="340" height="210" rx="26" fill="#e7ebf2" stroke="#9ea7b5" stroke-width="5"/>
       <circle class="f1" r="24" fill="#ffcfac" stroke="#c98a6e" stroke-width="4"/>
       <circle class="f2" r="24" fill="#ffcfac" stroke="#c98a6e" stroke-width="4"/>
       <circle class="w1" r="30" fill="none" stroke="#326fbf" stroke-width="5"/>
       <circle class="w2" r="30" fill="none" stroke="#326fbf" stroke-width="5"/>
       <path class="arr" d="M325 40 l-14 24 h28 z M325 190 l-14 -24 h28 z" fill="#326fbf"/></svg>`, a, b, { top: "120px", width: "440px" });
    const q = s => c.querySelector(s);
    const two = gesture === "two" || gesture === "scroll";
    q(".f2").style.display = two ? "" : "none"; q(".w2").style.display = gesture === "two" ? "" : "none";
    q(".w1").style.display = gesture === "tap" || gesture === "two" ? "" : "none";
    q(".arr").style.display = gesture === "scroll" ? "" : "none";
    E.track(t => {
      if (t < a || t > b) return;
      const ph = ((t - a) % 1.6) / 1.6;
      let x = 180, y = 115;
      if (gesture === "move") x = 70 + 220 * E.ease(1 - Math.abs(2 * ph - 1));
      if (gesture === "scroll") y = 50 + 130 * E.ease(ph);
      const set = (el, cx, cy) => { el.setAttribute("cx", cx); el.setAttribute("cy", cy); };
      set(q(".f1"), two ? x - 38 : x, y); set(q(".f2"), x + 38, y);
      const r = 26 + 60 * ph;
      [q(".w1"), q(".w2")].forEach((w, i) => { set(w, two ? x + (i ? 38 : -38) : x, y); w.setAttribute("r", r); w.style.opacity = 1 - ph; });
    });
  }


  // ------------------------------------------------------------------ outils de placement et caméra
  /** Centre de l'élément el, en coordonnées de root (1600 x 900 pour un écran Windows). */
  function pos(el, root, dx, dy) {
    let x = el.offsetWidth / 2, y = el.offsetHeight / 2;
    for (let e = el; e && e !== root; e = e.offsetParent) { x += e.offsetLeft; y += e.offsetTop; }
    return [x + (dx || 0), y + (dy || 0)];
  }
  /** Coin haut-gauche de l'élément el en coordonnées de root. */
  function corner(el, root) {
    let x = 0, y = 0;
    for (let e = el; e && e !== root; e = e.offsetParent) { x += e.offsetLeft; y += e.offsetTop; }
    return [x, y];
  }
  /**
   * Caméra exprimée en coordonnées de l'écran du moniteur (1600 x 900) : [[t, x, y, zoom, durée]],
   * zoom 1 = l'écran remplit l'image ; [t, "room", durée] = vue d'ensemble de la pièce.
   */
  function screenCam(E, list) {
    const k = 1076 / 1600, Z = 1920 / 1076;
    const clampTo = (v, z, size) => { const half = size / z / 2; return Math.min(Math.max(v, half), size - half); };   // reste dans l'écran
    E.camera(list.map(e => e[1] === "room" ? [e[0], 960, 540, 1, e[2]]
      : [e[0], 422 + clampTo(e[1], e[3], 1600) * k, 62 + clampTo(e[2], e[3], 900) * k, Z * e[3], e[4]]));
  }

  const IBEAM = `<svg viewBox="0 0 38 54" width="38" height="54"><path d="M11 6 h6 l2 2 l2 -2 h6 M19 8 v38 M11 48 h6 l2 -2 l2 2 h6" fill="none" stroke="#fff" stroke-width="7" stroke-linecap="round"/>
    <path d="M11 6 h6 l2 2 l2 -2 h6 M19 8 v38 M11 48 h6 l2 -2 l2 2 h6" fill="none" stroke="#111" stroke-width="2.6" stroke-linecap="round"/></svg>`;

  /** Bascule le dessin du curseur selon le temps : [[t, "arrow" | "ibeam"]]. */
  function cursorModes(E, cur, list) {
    E.track(t => {
      let m = "arrow";
      for (const [a, v] of list) if (t >= a) m = v;
      if (cur.dataset.m !== m) { cur.dataset.m = m; cur.innerHTML = m === "ibeam" ? IBEAM : E.ARROW; cur.style.margin = m === "ibeam" ? "-27px 0 0 -19px" : "0"; }
    });
  }

  /** Texte tapé progressivement dans el entre a et b (avec point d'insertion clignotant). */
  function typeText(E, el, text, a, b, before) {
    before = before || "";
    const esc = x => x.replace(/&/g, "&amp;").replace(/</g, "&lt;");
    E.track(t => {
      const n = t <= a ? 0 : t >= b ? text.length : Math.round(text.length * (t - a) / (b - a));
      const typing = text.length > 0 && t > a && t < b;
      const caret = t > a - 0.6 && t < b + 1.4 && (typing || Math.floor(t * 2.2) % 2 === 0);
      const html = esc(before) + esc(text.slice(0, n)) + (caret ? '<span class="caret"></span>' : "");
      if (el._h !== html) { el.innerHTML = html; el._h = html; }
    });
  }

  /** Carte avec des touches du clavier (enfoncées à tour de rôle). keys : ["Ctrl", "A"]. */
  function keysCard(E, title, keys, a, b, pos, note) {
    const c = E.card(`${title}<div style="margin-top:20px;text-align:center">${keys.map((k, i) => (i ? '<span style="font-size:30px;color:#667386"> + </span>' : "") + `<span class="kbd">${k}</span>`).join("")}</div>${note ? `<small>${note}</small>` : ""}`, a, b, pos);
    const ks = [...c.querySelectorAll(".kbd")];
    E.track(t => { const on = t > a + 0.6 && ((t - a) % 2.2) > 0.6 && ((t - a) % 2.2) < 1.6; ks.forEach(k => k.classList.toggle("dn", on)); });
    return c;
  }

  /** Remplit el avec un <span> par mot (pour les sélections) ; renvoie la liste des mots. */
  function words(E, el, text) {
    return text.split(/(?<= )/).map(w => { const s = E.$("span", "", el); s.textContent = w; return s; });
  }
  /** Sélection progressive : les mots list[i0..i1] passent en surbrillance de a à b, restent jusqu'à c. */
  function selectRange(E, list, i0, i1, a, b, c) {
    list.forEach((w, i) => {
      if (i < i0 || i > i1) return;
      if (!w._sr) { w._sr = []; E.track(t => w.classList.toggle("sel", w._sr.some(f => f(t)))); }
      w._sr.push(t => {
        const k = t < a ? -1 : t >= b ? i1 : i0 + Math.floor((i1 - i0 + 1) * (t - a) / Math.max(b - a, 1e-3));
        return t >= a && t <= c && i <= k;
      });
    });
  }

  /**
   * Parcours du curseur : [[t, cible, durée, clics]] ; la cible est un élément de root ou [x, y].
   * Le curseur arrive sur la cible à l'instant t (déplacement de « durée » secondes) ; clics = 0, 1 ou 2.
   */
  function tourFn(E, root, over, cur, list) { return tour(E, root, over, cur, list); }
  function tour(E, root, over, cur, list) {
    const keys = [];
    list.forEach(([t, target, dur, n]) => {
      const [x, y] = Array.isArray(target) ? target : pos(target, root);
      if (keys.length) keys.push([Math.max(t - (dur == null ? 0.6 : dur), keys[keys.length - 1][0] + 0.01), keys[keys.length - 1][1], keys[keys.length - 1][2]]);
      keys.push([t, x, y, dur == null ? 0.6 : dur]);
      if (n) E.click(over, t + 0.05, x, y, n);
    });
    E.move(cur, keys);
  }

  /**
   * Grand clavier AZERTY (avec pavé numérique si opt.num) posé dans parent (calque HUD 1920 x 1080).
   * K.key(id) : touche ; K.press(id, a, b) : enfoncée de a à b ; K.hl(id, a, b) : entourée.
   */
  function board(E, parent, opt) {
    opt = opt || {};
    const $ = E.$, root = $("div", "kb2", parent);
    const R = [
      [["²"], ["&", 1, "1"], ["é", 1, "2"], ["\"", 1, "3"], ["'", 1, "4"], ["(", 1, "5"], ["-", 1, "6"], ["è", 1, "7"], ["_", 1, "8"], ["ç", 1, "9"], ["à", 1, "0"], [")"], ["="], ["&#9003;", 1.9, "bk"]],
      [["Tab &#8677;", 1.4, "tab"], ["A"], ["Z"], ["E"], ["R"], ["T"], ["Y"], ["U"], ["I"], ["O"], ["P"], ["^"], ["$"], ["Entrée &#8629;", 1.5, "ent"]],
      [["Verr. Maj", 1.75, "caps"], ["Q"], ["S"], ["D"], ["F"], ["G"], ["H"], ["J"], ["K"], ["L"], ["M"], ["ù"], ["*"], ["", 1.15, "x"]],
      [["Maj &#8679;", 1.3, "shift"], ["<"], ["W"], ["X"], ["C"], ["V"], ["B"], ["N"], [","], [";"], [":"], ["!"], ["Maj &#8679;", 2.6, "shift2"]],
      [["Ctrl", 1.5, "ctrl"], ["&#8862;", 1.2, "win"], ["Alt", 1.2, "alt"], ["", 6.6, "space"], ["Alt Gr", 1.3, "altgr"], ["Ctrl", 1.5, "ctrl2"]]];
    const NUM = [[["Verr. Num", 1, "nlock"], ["/", 1, "ndiv"], ["*", 1, "nmul"], ["-", 1, "nmin"]], [["7", 1, "n7"], ["8", 1, "n8"], ["9", 1, "n9"], ["+", 1, "nplus"]], [["4", 1, "n4"], ["5", 1, "n5"], ["6", 1, "n6"], ["", 1, "nx"]], [["1", 1, "n1"], ["2", 1, "n2"], ["3", 1, "n3"], ["Entrée", 1, "nent"]], [["0", 2.08, "n0"], [".", 1, "ndot"], ["", 1, "ny"]]];
    const U = opt.unit || 70, keys = {};
    const block = (rows, host) => rows.forEach(r => { const row = $("div", "row", host); r.forEach(([l, w, id]) => { const k = $("div", "k", row, { width: (w || 1) * U + ((w || 1) - 1) * 8 + "px", height: U - 6 + "px", fontSize: Math.round(U * 0.3) + "px" }); k.innerHTML = l; const key = id || l; if (!keys[key]) keys[key] = k; if (!id && !keys[l]) keys[l] = k; }); });
    const main = $("div", "main", root); block(R, main);
    if (opt.num) { const n = $("div", "num", root); block(NUM, n); const led = $("i", "led", n); root.led = led; }
    const K = { root, keys, key: id => keys[id],
      press: (id, a, b) => E.cls(keys[id], "dn", a, b),
      hl: (id, a, b) => E.cls(keys[id], "hl", a, b) };
    return K;
  }

  // ------------------------------------------------------------------ Microsoft Word
  /**
   * Fenêtre Word plein écran (1600 x 900) posée dans host (écran du moniteur).
   * Renvoie les éléments utiles : onglets, rubans, boutons, page, calques et curseur.
   */
  function word(E, host, w, h, docTitle) {
    const $ = E.$;
    const root = $("div", "win word");
    const W = { root, el: {} };
    const t = $("div", "wt", root);
    t.innerHTML = `<span class="logo">W</span><span style="color:#555">Enregistrement automatique</span><span class="q sv">&#128190;</span>
      <span class="q undo">&#8630;</span><span class="q redo">&#8631;</span><span class="ttl" style="margin-left:60px">${docTitle || "Document1"} - Word</span><span class="search">&#128269;&nbsp; Rechercher</span>`;
    W.el.undo = t.querySelector(".undo"); W.el.redo = t.querySelector(".redo"); W.el.save = t.querySelector(".sv"); W.el.title = t.querySelector(".ttl");
    const tabs = $("div", "tabs", root);
    W.tabs = {};
    ["Fichier", "Accueil", "Insertion", "Dessin", "Conception", "Mise en page", "Références", "Publipostage", "Révision", "Affichage", "Aide", "En-tête et pied de page", "Format de l’image"]
      .forEach(n => { W.tabs[n] = $("span", "", tabs); W.tabs[n].textContent = n; });
    Object.assign(W.tabs["En-tête et pied de page"].style, { display: "none", color: "#185abd", fontWeight: "600" });
    Object.assign(W.tabs["Format de l’image"].style, { display: "none", color: "#185abd", fontWeight: "600" });
    const ribbon = $("div", "ribbon", root);
    W.rb = {};
    const grp = (rb, label, html, launch) => {
      const g = $("div", "grp", rb); const c = $("div", "gc", g); c.innerHTML = html; $("div", "gl", g).textContent = label;
      if (launch) g.launch = $("i", "launch", g);
      return g;
    };
    // Accueil
    let rb = W.rb.Accueil = $("div", "rb", ribbon);
    grp(rb, "Presse-papiers", `<span class="b big"><i style="background:#c9a227">&#128203;</i>Coller</span><div style="display:flex;flex-direction:column;gap:2px"><span class="b">&#9986;</span><span class="b">&#10697;</span></div>`);
    const gp = grp(rb, "Police", `<div style="display:flex;gap:4px;width:250px"><span class="combo font" style="width:170px">Calibri (Corps)</span><span class="combo size" style="width:56px">11</span><span class="b" style="font-size:15px">A<sup>+</sup></span></div>
      <div style="display:flex;gap:1px;width:300px"><span class="b bold" style="font-weight:800">G</span><span class="b italic" style="font-style:italic;font-family:serif">I</span><span class="b under" style="text-decoration:underline">S</span>
      <span class="b strike" style="text-decoration:line-through">ab</span><span class="b">x<sub>2</sub></span><span class="b">x<sup>2</sup></span>
      <span class="b high" style="flex-direction:column;line-height:14px">&#9998;<i style="display:block;width:20px;height:5px;background:#ffeb00"></i></span>
      <span class="b color" style="flex-direction:column;line-height:16px;font-weight:700">A<i style="display:block;width:20px;height:5px;background:#e00000"></i></span></div>`, true);
    const gpa = grp(rb, "Paragraphe", `<div style="display:flex;gap:1px;width:250px"><span class="b bul">&#8226;&#8801;</span><span class="b num">1&#8801;</span><span class="b mlt">&#8942;&#8801;</span><span class="b indl">&#8676;</span><span class="b indr">&#8677;</span><span class="b">&#182;</span></div>
      <div style="display:flex;gap:1px"><span class="b al">&#8676;&#8801;</span><span class="b ac">&#8801;</span><span class="b ar">&#8801;&#8677;</span><span class="b aj">&#9776;</span><span class="b sp">&#8693;&#8801;</span><span class="b brd" style="font-size:20px">&#8862;&#9662;</span></div>`, true);
    const gs = grp(rb, "Styles", `<div class="sty"><div><span style="font-size:15px">AaBbCc</span><br>Normal</div><div><span style="font-size:15px">AaBbCc</span><br>Sans interligne</div><div class="t1"><b>AaBbCc</b>Titre 1</div><div class="t2"><b style="font-size:15px">AaBbCcD</b>Titre 2</div><div><b style="font-size:21px">AaB</b>Titre</div></div>`);
    const ge = grp(rb, "Édition", `<div style="display:flex;flex-direction:column;gap:2px"><span class="b" style="font-size:14px">&#128269; Rechercher &#9662;</span><span class="b repl" style="font-size:14px">&#8644; Remplacer</span><span class="b" style="font-size:14px">&#8689; Sélectionner &#9662;</span></div>`);
    W.el.repl = ge.querySelector(".repl");
    Object.assign(W.el, {
      font: gp.querySelector(".font"), size: gp.querySelector(".size"), bold: gp.querySelector(".bold"), italic: gp.querySelector(".italic"), under: gp.querySelector(".under"),
      strike: gp.querySelector(".strike"), high: gp.querySelector(".high"), color: gp.querySelector(".color"), launchFont: gp.launch, launchPara: gpa.launch,
      bul: gpa.querySelector(".bul"), num: gpa.querySelector(".num"), mlt: gpa.querySelector(".mlt"), indl: gpa.querySelector(".indl"), indr: gpa.querySelector(".indr"),
      brd: gpa.querySelector(".brd"), al: gpa.querySelector(".al"), ac: gpa.querySelector(".ac"), ar: gpa.querySelector(".ar"), aj: gpa.querySelector(".aj"), sp: gpa.querySelector(".sp"),
      t1: gs.querySelector(".t1"), t2: gs.querySelector(".t2"), grpFont: gp, grpPara: gpa, grpStyles: gs
    });
    // Insertion (décor)
    rb = W.rb.Insertion = $("div", "rb", ribbon);
    grp(rb, "Pages", `<span class="b big"><i style="background:#326fbf">&#128196;</i>Page de garde</span><span class="b big"><i style="background:#5a6b80">&#9645;</i>Page vierge</span>`);
    grp(rb, "Tableaux", `<span class="b big"><i style="background:#1d6f42">&#9638;</i>Tableau</span>`);
    grp(rb, "Illustrations", `<span class="b big"><i style="background:#c43e1c">&#128444;</i>Images</span><span class="b big"><i style="background:#7a5cd6">&#9650;</i>Formes</span>`);
    const ghf = grp(rb, "En-tête et pied de page", `<span class="b big"><i style="background:#5a6b80">&#9636;</i>En-tête</span><span class="b big"><i style="background:#5a6b80">&#9635;</i>Pied de page</span><span class="b big pgnum"><i style="background:#326fbf">#</i>Numéro de page</span>`);
    W.el.pgnum = ghf.querySelector(".pgnum");
    const gtx = grp(rb, "Texte", `<span class="b big tbox"><i style="background:#5a6b80">A&#9633;</i>Zone de texte</span><span class="b big drop"><i style="background:#5a6b80;font-family:serif">A&#8801;</i>Lettrine</span>`);
    const gsy = grp(rb, "Symboles", `<span class="b big eq"><i style="background:#326fbf;font-family:serif">&pi;</i>Équation</span><span class="b big"><i style="background:#5a6b80">&Omega;</i>Symbole</span>`);
    W.el.tbox = gtx.querySelector(".tbox"); W.el.drop = gtx.querySelector(".drop"); W.el.eq = gsy.querySelector(".eq");
    // Conception (arrière-plan de la page)
    rb = W.rb.Conception = $("div", "rb", ribbon);
    grp(rb, "Mise en forme du document", `<div class="sty"><div><b>Titre</b>Thème</div><div><b style="color:#c43e1c">Titre</b>Couleurs</div><div><b style="font-family:serif">Titre</b>Polices</div></div>`);
    const gbg = grp(rb, "Arrière-plan de la page", `<span class="b big"><i style="background:#5a6b80">A</i>Filigrane</span><span class="b big"><i style="background:#c9a227">&#9632;</i>Couleur de page</span><span class="b big pgb"><i style="background:#326fbf">&#9634;</i>Bordures de page</span>`);
    W.el.pgb = gbg.querySelector(".pgb");
    // Format de l'image (onglet contextuel)
    rb = W.rb["Format de l’image"] = $("div", "rb", ribbon);
    grp(rb, "Styles d’image", `<div class="sty">${["#fff", "#eee", "#ddd"].map((c, i) => `<div style="background:${c}"><span style="display:block;height:44px;border:${i ? 4 : 1}px solid ${i === 2 ? "#222" : "#999"};${i === 1 ? "box-shadow:3px 3px 6px #888" : ""}"></span></div>`).join("")}</div><div style="display:flex;flex-direction:column;gap:2px"><span class="b" style="font-size:14px">&#9634; Bordure de l’image &#9662;</span><span class="b fx" style="font-size:14px">&#10022; Effets &#9662;</span></div>`);
    const gor = grp(rb, "Organiser", `<span class="b big"><i style="background:#5a6b80">&#9635;</i>Position</span><span class="b big wrap"><i style="background:#326fbf">&#8801;</i>Habillage du texte</span><div style="display:flex;flex-direction:column;gap:2px"><span class="b algn" style="font-size:14px">&#8676;&#8801; Aligner &#9662;</span><span class="b rot" style="font-size:14px">&#8635; Rotation &#9662;</span><span class="b" style="font-size:14px">&#9707; Grouper</span></div>`);
    grp(rb, "Taille", `<div style="font-size:14px;line-height:2">&#8597; 6,2 cm<br>&#8596; 9,5 cm</div>`);
    Object.assign(W.el, { wrap: gor.querySelector(".wrap"), algn: gor.querySelector(".algn"), rot: gor.querySelector(".rot"), fx: rb.querySelector(".fx") });
    // Mise en page
    rb = W.rb["Mise en page"] = $("div", "rb", ribbon);
    const gmp = grp(rb, "Mise en page", `<span class="b big"><i style="background:#5a6b80">&#9634;</i>Marges</span><span class="b big"><i style="background:#5a6b80">&#8635;</i>Orientation</span><span class="b big"><i style="background:#5a6b80">&#128196;</i>Taille</span><span class="b big"><i style="background:#5a6b80">&#9776;</i>Colonnes</span>
      <div style="display:flex;flex-direction:column;gap:2px"><span class="b breaks" style="font-size:14px">&#8676; Sauts de pages &#9662;</span><span class="b" style="font-size:14px">Numéros de lignes &#9662;</span><span class="b" style="font-size:14px">Coupure de mots &#9662;</span></div>`);
    W.el.breaks = gmp.querySelector(".breaks");
    grp(rb, "Paragraphe", `<div style="font-size:13px;line-height:1.9">Retrait &nbsp; Gauche : 0 cm<br>Espacement &nbsp; Avant : 0 pt</div>`);
    // Révision
    rb = W.rb["Révision"] = $("div", "rb", ribbon);
    grp(rb, "Vérification", `<span class="b big"><i style="background:#5a6b80">&#10003;</i>Orthographe</span>`);
    grp(rb, "Commentaires", `<span class="b big"><i style="background:#5a6b80">&#128172;</i>Nouveau commentaire</span>`);
    grp(rb, "Suivi", `<span class="b big"><i style="background:#5a6b80">&#9998;</i>Suivi des modifications</span>`);
    const gpr = grp(rb, "Protéger", `<span class="b big restrict"><i style="background:#326fbf">&#128274;</i>Restreindre la modification</span>`);
    W.el.restrict = gpr.querySelector(".restrict");
    // En-tête et pied de page (onglet contextuel)
    rb = W.rb["En-tête et pied de page"] = $("div", "rb", ribbon);
    const ghp = grp(rb, "En-tête et pied de page", `<span class="b big"><i style="background:#5a6b80">&#9636;</i>En-tête</span><span class="b big"><i style="background:#5a6b80">&#9635;</i>Pied de page</span><span class="b big hpgnum"><i style="background:#326fbf">#</i>Numéro de page</span>`);
    const gnav = grp(rb, "Navigation", `<div style="display:flex;flex-direction:column;gap:2px"><span class="b" style="font-size:14px">&#8593; Précédent</span><span class="b" style="font-size:14px">&#8595; Suivant</span><span class="b link on" style="font-size:14px">&#128279; Lier au précédent</span></div>`);
    grp(rb, "Fermer", `<span class="b big"><i style="background:#c42b1c">&#10005;</i>Fermer l’en-tête et le pied de page</span>`);
    W.el.link = gnav.querySelector(".link"); W.el.hpgnum = ghp.querySelector(".hpgnum");
    // Références
    rb = W.rb["Références"] = $("div", "rb", ribbon);
    const gt = grp(rb, "Table des matières", `<span class="b big toc"><i style="background:#326fbf">&#9776;</i>Table des<br>matières</span><div style="display:flex;flex-direction:column;gap:2px"><span class="b" style="font-size:14px">+ Ajouter le texte</span><span class="b tocupd" style="font-size:14px">&#10227; Mettre à jour la table</span></div>`);
    grp(rb, "Notes de bas de page", `<span class="b big"><i style="background:#5a6b80">ab<sup>1</sup></i>Insérer une note</span>`);
    grp(rb, "Citations et bibliographie", `<span class="b big"><i style="background:#5a6b80">&#10077;</i>Insérer une citation</span>`);
    grp(rb, "Légendes", `<span class="b big"><i style="background:#5a6b80">&#9635;</i>Insérer une légende</span>`);
    W.el.toc = gt.querySelector(".toc"); W.el.tocUpd = gt.querySelector(".tocupd");
    // Affichage
    rb = W.rb.Affichage = $("div", "rb", ribbon);
    grp(rb, "Affichages", `<span class="b big"><i style="background:#5a6b80">&#128214;</i>Mode Lecture</span><span class="b big on"><i style="background:#326fbf">&#128196;</i>Page</span><span class="b big"><i style="background:#5a6b80">&#127760;</i>Web</span>`);
    const ga = grp(rb, "Afficher", `<div style="display:flex;flex-direction:column;gap:6px;padding-top:4px"><span class="chk rule"><i></i>Règle</span><span class="chk"><i></i>Quadrillage</span><span class="chk"><i></i>Volet de navigation</span></div>`);
    grp(rb, "Zoom", `<span class="b big"><i style="background:#5a6b80">&#128269;</i>Zoom</span><span class="b big"><i style="background:#5a6b80">100</i>100 %</span>`);
    W.el.rule = ga.querySelector(".rule");
    // règle, document, barre d'état
    W.ruler = $("div", "ruler", root); $("i", "", W.ruler);
    W.docarea = $("div", "docarea", root);
    W.page = $("div", "page", W.docarea);
    $("div", "status", root).innerHTML = "<span>Page 1 sur 1</span><span class=\"words\">0 mot</span><span>Français (France)</span><span style=\"margin-left:auto\">Focus &nbsp; &#9636; &#9637; &nbsp; ─────●──── 100 %</span>";
    W.layer = $("div", "abs", root, { inset: "0" });
    W.over = $("div", "abs", root, { inset: "0" });
    W.cursor = $("div", "cursor", W.over); W.cursor.innerHTML = E.ARROW;
    root.style.transform = `scale(${w / 1600}, ${h / 900})`;
    host.appendChild(root);
    /** Onglet actif selon le temps : [[t, "Accueil"], ...]. */
    W.tabAt = list => E.track(tt => {
      let n = "Accueil"; for (const [a, v] of list) if (tt >= a) n = v;
      if (W._tab !== n) { W._tab = n; for (const k in W.tabs) W.tabs[k].classList.toggle("on", k === n); for (const k in W.rb) W.rb[k].classList.toggle("on", k === n); }
    });
    W.pos = (el, dx, dy) => pos(el, root, dx, dy);
    return W;
  }

  /** Mode Fichier (« backstage ») de Word : colonne bleue + contenu. Renvoie { root, item(nom), main }. */
  function backstage(E, W, a, b) {
    const $ = E.$;
    const bs = $("div", "bs", W.layer);
    const bl = $("div", "bl", bs), main = $("div", "bm", bs);
    const items = {};
    ["&#8592;", "Accueil", "Nouveau", "Ouvrir", "Informations", "Enregistrer", "Enregistrer sous", "Imprimer", "Partager", "Exporter", "Fermer"]
      .forEach(n => { items[n] = $("div", "", bl); items[n].innerHTML = n; });
    E.show(bs, a, b, 0.2);
    return { root: bs, item: n => items[n], main };
  }

  // ------------------------------------------------------------------ Microsoft Excel
  const CROSS = `<svg viewBox="0 0 40 40" width="40" height="40"><path d="M14 3h12v11h11v12H26v11H14V26H3V14h11z" fill="#fff" stroke="#111" stroke-width="2.4" stroke-linejoin="round"/></svg>`;
  /**
   * Fenêtre Excel plein écran (1600 x 900). cell(k) donne la case « B3 » ; at(k) son centre ;
   * select(k, a, b) place le cadre vert ; range(k1, k2, a, b) affiche une plage.
   */
  function excel(E, host, w, h, title) {
    const $ = E.$;
    const root = $("div", "win word xl");
    const X = { root, el: {} };
    const t = $("div", "wt", root);
    t.innerHTML = `<span class="logo">X</span><span style="color:#555">Enregistrement automatique</span><span class="q">&#128190;</span><span class="q">&#8630;</span><span class="q">&#8631;</span><span style="margin-left:60px">${title || "Classeur1"} - Excel</span><span class="search">&#128269;&nbsp; Rechercher</span>`;
    const tabs = $("div", "tabs", root);
    X.tabs = {};
    ["Fichier", "Accueil", "Insertion", "Mise en page", "Formules", "Données", "Révision", "Affichage", "Aide", "Création de tableau"]
      .forEach(n => { X.tabs[n] = $("span", n === "Création de tableau" ? "ctx" : "", tabs); X.tabs[n].textContent = n; });
    X.tabs["Création de tableau"].style.display = "none";
    const ribbon = $("div", "ribbon", root);
    X.rb = {};
    const grp = (rb, label, html) => { const g = $("div", "grp", rb); $("div", "gc", g).innerHTML = html; $("div", "gl", g).textContent = label; return g; };
    let rb = X.rb.Accueil = $("div", "rb", ribbon);
    grp(rb, "Presse-papiers", `<span class="b big"><i style="background:#c9a227">&#128203;</i>Coller</span>`);
    grp(rb, "Police", `<div style="display:flex;gap:4px;width:230px"><span class="combo" style="width:150px">Calibri</span><span class="combo" style="width:56px">11</span></div><div style="display:flex;gap:1px"><span class="b" style="font-weight:800">G</span><span class="b" style="font-style:italic;font-family:serif">I</span><span class="b" style="text-decoration:underline">S</span><span class="b">&#9638;</span><span class="b" style="color:#c9a227">&#9641;</span><span class="b" style="color:#c00000;font-weight:700">A</span></div>`);
    grp(rb, "Alignement", `<div style="display:flex;gap:1px;width:170px"><span class="b">&#8676;&#8801;</span><span class="b">&#8801;</span><span class="b">&#8801;&#8677;</span><span class="b">&#8645;</span></div><div style="display:flex;gap:1px"><span class="b" style="font-size:13px">Fusionner</span></div>`);
    grp(rb, "Nombre", `<div style="width:150px"><span class="combo" style="width:140px;display:block">Standard</span></div><div style="display:flex;gap:1px"><span class="b">%</span><span class="b">000</span><span class="b">,0</span></div>`);
    const gst = grp(rb, "Styles", `<div style="display:flex;flex-direction:column;gap:2px"><span class="b" style="font-size:13px">&#9638; Mise en forme conditionnelle</span><span class="b mft" style="font-size:13px">&#9638; Mettre sous forme de tableau</span><span class="b" style="font-size:13px">&#9638; Styles de cellules</span></div>`);
    grp(rb, "Cellules", `<span class="b big"><i style="background:#5a6b80">+</i>Insérer</span>`);
    grp(rb, "Édition", `<span class="b big"><i style="background:#5a6b80">&Sigma;</i>Somme</span>`);
    X.el.mft = gst.querySelector(".mft");
    rb = X.rb.Insertion = $("div", "rb", ribbon);
    grp(rb, "Tableaux", `<span class="b big"><i style="background:#107c41">&#9638;</i>Tableau croisé dynamique</span><span class="b big tbl"><i style="background:#107c41">&#9636;</i>Tableau</span>`);
    grp(rb, "Illustrations", `<span class="b big"><i style="background:#5a6b80">&#128444;</i>Illustrations</span>`);
    grp(rb, "Graphiques", `<span class="b big"><i style="background:#2b7cd3">&#9636;</i>Graphiques recommandés</span><span class="b big"><i style="background:#ed7d31">&#9685;</i>Secteurs</span><span class="b big"><i style="background:#21a366">&#9650;</i>Courbes</span>`);
    grp(rb, "Filtres", `<span class="b big"><i style="background:#5a6b80">&#9660;</i>Segment</span>`);
    X.el.tbl = rb.querySelector(".tbl");
    rb = X.rb["Création de tableau"] = $("div", "rb", ribbon);
    grp(rb, "Propriétés", `<div style="font-size:13px;line-height:1.6">Nom du tableau :<br><span class="combo" style="width:120px;display:block">Tableau1</span></div>`);
    grp(rb, "Options de style", `<div style="display:flex;flex-direction:column;gap:4px;font-size:13px"><span class="chk on"><i></i>Ligne d’en-tête</span><span class="chk"><i></i>Ligne Total</span><span class="chk on"><i></i>Lignes à bandes</span></div>`);
    const STY = [["#107c41", "#e2efda"], ["#4472c4", "#d9e1f2"], ["#ed7d31", "#fce4d6"], ["#7030a0", "#e4dfec"], ["#a5a5a5", "#ededed"], ["#ffc000", "#fff2cc"]];
    const gs = grp(rb, "Styles de tableau", `<div class="sty" style="gap:6px">${STY.map(([a, b], i) => `<div class="ts${i}" style="width:74px;height:66px;padding:4px"><div style="height:12px;background:${a};margin-bottom:3px"></div>${[0, 1, 2, 3].map(r => `<div style="height:10px;margin-bottom:2px;background:${r % 2 ? "#fff" : b}"></div>`).join("")}</div>`).join("")}</div>`);
    X.el.styles = [...gs.querySelectorAll(".sty > div")]; X.STY = STY;
    const fb = $("div", "fbar", root);
    fb.innerHTML = `<div class="nbox">A1</div><span style="color:#888">&#10005; &#10003; <i>fx</i></span><div class="fx"></div>`;
    X.nbox = fb.querySelector(".nbox"); X.fx = fb.querySelector(".fx");
    const g = $("div", "grid", root);
    const COLS = "ABCDEFGHIJKL".split("");
    let html = `<table><tr><th class="r"></th>${COLS.map(c => `<th class="c" data-c="${c}">${c}</th>`).join("")}</tr>`;
    for (let r = 1; r <= 20; r++) html += `<tr><th class="r" data-r="${r}">${r}</th>${COLS.map(c => `<td data-k="${c}${r}"></td>`).join("")}</tr>`;
    g.innerHTML = html + "</table>";
    X.grid = g;
    X.curs = $("div", "curs", g);
    $("div", "sheets", root).innerHTML = `<span class="on">Feuil1</span><span style="color:#888">+</span>`;
    X.status = $("div", "status", root); X.status.innerHTML = "<span>Prêt</span>";
    X.layer = $("div", "abs", root, { inset: "0" });
    X.over = $("div", "abs", root, { inset: "0" });
    X.cursor = $("div", "cursor", X.over); X.cursor.innerHTML = CROSS; X.cursor.style.margin = "-20px 0 0 -20px";
    root.style.transform = `scale(${w / 1600}, ${h / 900})`;
    host.appendChild(root);
    X._tabs = [[0, "Accueil"]];
    /** Onglet actif selon le temps : [[t, "Insertion"], ...] (Accueil par défaut). */
    X.tabAt = list => { X._tabs = list; };
    E.track(tt => {
      let n = "Accueil"; for (const [a, v] of X._tabs) if (tt >= a) n = v;
      if (X._tab === n) return; X._tab = n;
      for (const k in X.tabs) X.tabs[k].classList.toggle("on", k === n);
      for (const k in X.rb) X.rb[k].classList.toggle("on", k === n);
    });
    X.cell = k => g.querySelector(`td[data-k="${k}"]`);
    X.at = k => pos(X.cell(k), root);
    X.pos = (el, dx, dy) => pos(el, root, dx, dy);
    const box = k => { const c = X.cell(k); return [c.offsetLeft, c.offsetTop, c.offsetWidth, c.offsetHeight]; };
    /** Case active selon le temps : [[t, "B3"], ...] (cadre vert, zone Nom, en-têtes). */
    X.selectAt = list => E.track(tt => {
      let k = list[0][1]; for (const [a, v] of list) if (tt >= a) k = v;
      if (X._k === k) return; X._k = k;
      const [x, y, ww, hh] = box(k); Object.assign(X.curs.style, { left: x + "px", top: y + "px", width: ww + "px", height: hh + "px" });
      X.nbox.textContent = k;
      g.querySelectorAll("th.hl").forEach(th => th.classList.remove("hl"));
      const m = /^([A-L])(\d+)$/.exec(k); g.querySelector(`th[data-c="${m[1]}"]`).classList.add("hl"); g.querySelector(`th[data-r="${m[2]}"]`).classList.add("hl");
    });
    /** Plage visible entre a et b ; progressive de a à a + grow (cliquer-glisser). */
    X.range = (k1, k2, a, b, grow) => {
      const rb2 = $("div", "rngbox", g);
      const [x1, y1] = box(k1), m2 = box(k2);
      E.track(tt => {
        const on = tt >= a && tt <= b; rb2.style.display = on ? "block" : "none"; if (!on) return;
        const p = grow ? Math.min(1, (tt - a) / grow) : 1;
        Object.assign(rb2.style, { left: x1 + "px", top: y1 + "px", width: (m2[0] + m2[2] - x1) * Math.max(p, .02) + "px", height: (m2[1] + m2[3] - y1) * Math.max(p, .02) + "px" });
      });
      return rb2;
    };
    /** Valeur tapée dans la case k : « text » apparaît lettre par lettre de a à b (et dans la barre de formule). */
    X.type = (k, text, a, b, cls) => {
      const c = X.cell(k); if (cls) c.classList.add(cls);
      E.track(tt => {
        const n = tt < a ? 0 : tt >= b ? text.length : Math.round(text.length * (tt - a) / (b - a));
        const v = text.slice(0, n); if (c._v !== v) { c.textContent = v; c._v = v; }
        if (tt >= a && tt <= b + 0.4) X.fx.textContent = v;
      });
      if (/^-?\d+([.,]\d+)?$/.test(text)) c.classList.add("num");
    };
    return X;
  }

  // ------------------------------------------------------------------ PowerPoint
  /** Fenêtre PowerPoint (1600 x 900) : onglets et rubans, miniatures, diapositive, commentaires, diaporama. */
  function ppt(E, host, w, h, title) {
    const $ = E.$;
    const root = $("div", "win word ppt");
    const P = { root, el: {} };
    const t = $("div", "wt", root);
    t.innerHTML = `<span class="logo">P</span><span style="color:#555">Enregistrement automatique</span><span class="q sv">&#128190;</span><span class="q">&#8630;</span><span class="q">&#8631;</span><span class="ttl" style="margin-left:60px">${title || "Présentation1"} - PowerPoint</span><span class="search">&#128269;&nbsp; Rechercher</span>`;
    P.el.save = t.querySelector(".sv");
    const tabs = $("div", "tabs", root); P.tabs = {};
    ["Fichier", "Accueil", "Insertion", "Création", "Transitions", "Animations", "Diaporama", "Révision", "Affichage"].forEach(n => { P.tabs[n] = $("span", "", tabs); P.tabs[n].textContent = n; });
    const ribbon = $("div", "ribbon", root); P.rb = {};
    const mk = (tab, groups) => { const rb = P.rb[tab] = $("div", "rb", ribbon); groups.forEach(([l, h]) => { const g = $("div", "grp", rb); $("div", "gc", g).innerHTML = h; $("div", "gl", g).textContent = l; }); return rb; };
    const big = (txt, c, ic) => `<span class="b big"><i style="background:${c}">${ic}</i>${txt}</span>`;
    const gal = items => `<div class="sty" style="gap:6px">${items.map(n => `<div style="width:84px;height:70px;text-align:center;padding-top:8px"><b style="font-size:22px;color:#c43e1c">&#9654;</b>${n}</div>`).join("")}</div>`;
    mk("Accueil", [["Presse-papiers", big("Coller", "#c9a227", "&#128203;")], ["Diapositives", big("Nouvelle diapositive", "#c43e1c", "+") + `<div style="display:flex;flex-direction:column;gap:2px"><span class="b" style="font-size:14px">Disposition &#9662;</span><span class="b" style="font-size:14px">Réinitialiser</span><span class="b" style="font-size:14px">Section &#9662;</span></div>`],
      ["Police", `<div style="display:flex;gap:4px"><span class="combo" style="width:150px">Calibri Light</span><span class="combo" style="width:56px">44</span></div><div style="display:flex;gap:1px"><span class="b" style="font-weight:800">G</span><span class="b" style="font-style:italic">I</span><span class="b" style="text-decoration:underline">S</span><span class="b" style="color:#c00000;font-weight:700">A</span></div>`],
      ["Paragraphe", `<div style="display:flex;gap:1px"><span class="b">&#8226;&#8801;</span><span class="b">1&#8801;</span><span class="b">&#8676;&#8801;</span><span class="b">&#8801;</span></div>`], ["Dessin", big("Formes", "#7a5cd6", "&#9650;")]]);
    mk("Insertion", [["Diapositives", big("Nouvelle diapositive", "#c43e1c", "+")], ["Tableaux", big("Tableau", "#1d6f42", "&#9638;")], ["Images", big("Image", "#3aa0f5", "&#128444;")], ["Illustrations", big("Formes", "#7a5cd6", "&#9650;") + big("Graphique", "#21a366", "&#9636;")], ["Texte", big("Zone de texte", "#5a6b80", "A")], ["Média", big("Vidéo", "#c43e1c", "&#9654;") + big("Audio", "#7a5cd6", "&#9835;")]]);
    mk("Création", [["Thèmes", `<div class="sty th6" style="gap:6px">${["#fff", "#1f3864", "#c43e1c", "#21a366", "#f4b83a", "#7a5cd6"].map(c => `<div style="width:92px;height:70px;background:${c};border:1px solid #ccc"><b style="color:${c === "#fff" ? "#333" : "#fff"};font-size:20px">Aa</b></div>`).join("")}</div>`], ["Variantes", `<div class="sty" style="gap:6px">${["#2b7cd3", "#21a366", "#c43e1c"].map(c => `<div style="width:56px;height:70px;background:${c}"></div>`).join("")}</div>`], ["Personnaliser", big("Taille des diapositives", "#5a6b80", "&#9645;") + big("Format de l’arrière-plan", "#5a6b80", "&#9641;")]]);
    mk("Transitions", [["Aperçu", big("Aperçu", "#c43e1c", "&#9654;")], ["Transition vers cette diapositive", gal(["Aucune", "Fondu", "Balayer", "Pousser", "Cube", "Révéler"])], ["Minutage", `<div style="font-size:14px;line-height:2">Durée : 01,00 s<br>&#10003; Manuellement</div>` + big("Appliquer partout", "#5a6b80", "&#8801;")]]);
    mk("Animations", [["Aperçu", big("Aperçu", "#c43e1c", "&#9654;")], ["Animation", gal(["Aucune", "Apparaître", "Estompé", "Entrée brusque", "Zoom"])], ["Animation avancée", big("Volet Animation", "#5a6b80", "&#9776;") + big("Ajouter une animation", "#5a6b80", "+")], ["Minutage", `<div style="font-size:14px;line-height:2">Démarrer : Au clic &#9662;<br>Durée : 00,50</div>`]]);
    mk("Diaporama", [["Démarrage du diaporama", big("À partir du début", "#c43e1c", "&#9654;") + big("À partir de la diapositive actuelle", "#c43e1c", "&#9654;")], ["Configuration", big("Configurer le diaporama", "#5a6b80", "&#9881;") + big("Masquer la diapositive", "#5a6b80", "&#9645;") + big("Répéter les minutages", "#5a6b80", "&#9201;")]]);
    mk("Révision", [["Vérification", big("Orthographe", "#5a6b80", "&#10003;")], ["Commentaires", big("Nouveau commentaire", "#5a6b80", "&#128172;")]]);
    mk("Affichage", [["Modes Présentation", big("Normal", "#c43e1c", "&#9645;") + big("Trieuse de diapositives", "#5a6b80", "&#9638;") + big("Page de commentaires", "#5a6b80", "&#128221;")], ["Modes Masques", big("Masque des diapositives", "#5a6b80", "&#9636;")]]);
    const th = $("div", "thumbs", root); P.thumbs = [];
    for (let i = 0; i < 6; i++) { const d = $("div", "th", th); d.innerHTML = `<i>${i + 1}</i>`; P.thumbs.push(d); }
    const st = $("div", "stage2", root); P.slide = $("div", "slide", st);
    P.notes = $("div", "notes", root); P.notes.textContent = "Cliquez pour ajouter des commentaires";
    $("div", "status", root).innerHTML = `<span>Diapositive 1 de 1</span><span>Français (France)</span><span style="margin-left:auto">Commentaires &nbsp; &#9645; &#9638; <b class="slsh">&#9654; Diaporama</b> &nbsp; ─────●──── 70 %</span>`;
    P.el.showBtn = root.querySelector(".slsh");
    P.showLayer = $("div", "show", root); P.showLayer.style.display = "none";
    P.layer = $("div", "abs", root, { inset: "0" });
    P.over = $("div", "abs", root, { inset: "0" });
    P.cursor = $("div", "cursor", P.over); P.cursor.innerHTML = E.ARROW;
    root.style.transform = `scale(${w / 1600}, ${h / 900})`;
    host.appendChild(root);
    P._tabs = [[0, "Accueil"]];
    P.tabAt = list => { P._tabs = list; };
    E.track(tt => { let n = "Accueil"; for (const [a, v] of P._tabs) if (tt >= a) n = v; if (P._tab === n) return; P._tab = n; for (const k in P.tabs) P.tabs[k].classList.toggle("on", k === n); for (const k in P.rb) P.rb[k].classList.toggle("on", k === n); });
    for (const k in P.rb) P.rb[k].classList.toggle("on", k === "Accueil");
    P.pos = (el, dx, dy) => pos(el, root, dx, dy);
    return P;
  }

  // ------------------------------------------------------------------ leçon écrite « étape par étape »
  const nrm = s => (s || "").replace(/\s+/g, " ").trim().toLowerCase();
  /** Élément le plus précis contenant le texte, dans le ruban de l'onglet donné puis dans le reste de la fenêtre. */
  function findIn(app, text, tab) {
    const t = nrm(text);
    const scan = (scope, skipRb) => { let best = null, bl = 1e9; scope.querySelectorAll("*").forEach(el => { if (skipRb && el.closest(".rb")) return; if (el.offsetWidth === 0 && el.offsetHeight === 0) return; const s = nrm(el.textContent); if (s.includes(t) && s.length < bl) { best = el; bl = s.length; } }); return best; };
    return (tab && app.rb && app.rb[tab] && scan(app.rb[tab])) || scan(app.root, true) || (app.tabs && app.tabs[text]) || null;
  }
  /**
   * Déroule une leçon à partir d'une liste d'étapes liées aux phrases de la voix :
   * { s, f, tab, go (texte, élément ou [x, y]), clicks, menu, dialog, cam ([x, y, zoom] | "room" | "near"), card, keys, run(t, app) }.
   */
  function beats(E, app, list, opts) {
    opts = opts || {};
    const S = E.S, $ = E.$;
    const tabs = [[0, opts.tab || "Accueil"]], tour = [[0, opts.start || [1150, 650], 0]], cam = [[0, "room"], [S(0, 0.6), "room"], [S(1, 0), 800, 450, 1, 1.0]];
    let curTab = opts.tab || "Accueil";
    list.forEach((b, i) => {
      const t = S(b.s, b.f == null ? 0.3 : b.f);
      if (b.tab) { tabs.push([t - 0.05, b.tab]); curTab = b.tab; }
      let target = null;
      if (b.go != null) {
        target = typeof b.go === "function" ? b.go(app) : Array.isArray(b.go) ? b.go : findIn(app, b.go, b.tab || curTab);
        if (!target) console.error("cible introuvable : " + b.go);
        else tour.push([t, target, b.dur == null ? 0.8 : b.dur, b.clicks == null ? 1 : b.clicks]);
      }
      const until = b.until != null ? S(b.until, b.uf == null ? 0.1 : b.uf) : S(b.s, 1) + 0.3;
      if (b.menu) {
        const m = $("div", "dd", app.layer, { zIndex: 30, width: (b.menu.w || 320) + "px" });
        m.innerHTML = b.menu.items.map((it, k) => it === "-" ? `<div style="border-top:1px solid #ddd;padding:0;margin:4px 0"></div>` : `<div class="mi${k}">${it}</div>`).join("");
        const anchor = b.menu.at ? (typeof b.menu.at === "string" ? findIn(app, b.menu.at, b.tab || curTab) : b.menu.at(app)) : target;
        let x = b.menu.x, y = b.menu.y;
        if (Array.isArray(anchor) && x == null) { x = anchor[0] + 6; y = anchor[1] + 16; }
        else if (anchor && x == null) { const [ax, ay] = corner(anchor, app.root); x = ax + (b.menu.dx || 0); y = ay + anchor.offsetHeight + 4 + (b.menu.dy || 0); }
        Object.assign(m.style, { left: x + "px", top: y + "px" });
        E.show(m, t + 0.15, until, 0.12);
        if (b.menu.hl != null) { const it = m.querySelector(".mi" + b.menu.hl); E.cls(it, "hl", b.menu.hlAt != null ? S(b.menu.hlAt, b.menu.hlF || 0.3) - 0.2 : t + 0.5, until); if (b.menu.pick) tour.push([b.menu.hlAt != null ? S(b.menu.hlAt, b.menu.hlF || 0.3) : t + 0.8, it, 0.5, 1]); }
        b._menu = m;
      }
      if (b.dialog) {
        const d = $("div", "dlg", app.layer, { left: (b.dialog.x || 540) + "px", top: (b.dialog.y || 230) + "px", width: (b.dialog.w || 520) + "px", zIndex: 35 });
        d.innerHTML = `<div class="dt">${b.dialog.title}</div><div class="dbd">${b.dialog.html}${b.dialog.buttons === false ? "" : `<div style="text-align:right;margin-top:14px"><span class="btn pri ok">${b.dialog.ok || "OK"}</span><span class="btn">Annuler</span></div>`}</div>`;
        E.show(d, t + 0.1, until, 0.2);
        const ok = d.querySelector(".ok");
        if (ok && b.dialog.okAt != null) { const to = S(b.dialog.okAt, b.dialog.okF || 0.8); E.cls(ok, "hl", to - 0.3, to + 0.1); tour.push([to, ok, 0.6, 1]); }
        b._dialog = d;
      }
      if (b.cam) {
        if (b.cam === "room") cam.push([t, "room", 1.0]);
        else if (b.cam === "near" && target) { const p = Array.isArray(target) ? target : pos(target, app.root); cam.push([t - 0.1, p[0], p[1] + 60, b.z || 1.7, 0.8]); }
        else if (Array.isArray(b.cam)) cam.push([t - 0.1, b.cam[0], b.cam[1], b.cam[2], b.cam[3] || 0.8]);
      }
      if (b.card) E.card(b.card.html, t, b.card.until != null ? S(b.card.until, 1) + 0.2 : until, b.card.pos || { left: "40px", right: "auto", top: "640px", width: "460px" });
      if (b.keys) keysCard(E, b.keys[0], b.keys.slice(1), t, until, { left: "40px", right: "auto", top: "640px", width: "400px" });
      if (b.run) b.run(t, app, b);
    });
    // la caméra garde chaque cadrage jusqu'au suivant
    const camKeys = [];
    cam.forEach((k, i) => { if (i && camKeys.length) { const prev = camKeys[camKeys.length - 1]; camKeys.push(prev[1] === "room" ? [k[0] - (k[4] || 0.8), "room"] : [k[0] - (k[4] || 0.8), prev[1], prev[2], prev[3]]); } camKeys.push(k); });
    camKeys.push([E.S(opts.last || 0, 1) + 0.6, ...(camKeys[camKeys.length - 1].slice(1, 4))]);
    camKeys.push([E.S(opts.last || 0, 1) + 1.8, "room", 1.2]);
    screenCam(E, camKeys.filter(k => k[0] >= 0).sort((a, b) => a[0] - b[0]));
    app.tabAt(tabs);
    tour.sort((a, b) => a[0] - b[0]);
    tourFn(E, app.root, app.over, app.cursor, tour);
    return list;
  }

  // ------------------------------------------------------------------ Word : images, formes, en-têtes, zone de texte, lettrine, équations
  /** Scènes de la vidéo 1008 (phrases 0 à 71 de code2018). Les vidéos W007 et W008 en jouent une partie avec leur propre voix (voir remap). */
  function imgHdr(E, last) {
    const S = E.S, $ = E.$;
    const d = deskSet(E, {}); d.led.classList.add("on");
    const W = word(E, d.screen, 1076, 605, "Rapport d’activité");
    const P = W.page, el = W.el, R = W.root;
    const PX = 420, PY = 226;                       // coin de la page dans la fenêtre (sans défilement)
    // ---------------- document
    const hdr = $("div", "abs", P, { left: "60px", right: "60px", top: "14px", height: "44px", fontSize: "17px", color: "#2f5496", display: "flex", alignItems: "center", gap: "10px", padding: "0 30px" });
    const hTxt = $("span", "", hdr), hNum = $("span", "", hdr, { marginLeft: "auto", color: "#555" });
    const hLab = $("div", "abs", P, { left: "60px", top: "60px", fontSize: "13px", background: "#dbe6f6", color: "#185abd", padding: "1px 8px" }); hLab.textContent = "En-tête";
    $("p", "h1", P).textContent = "Rapport d’activité";
    const pA = $("p", "", P, { position: "relative" });
    const img = $("div", "", pA, { width: "200px", height: "130px", background: "linear-gradient(180deg,#ffb35c,#ffe3b0 52%,#3b82c4 53%,#2a6aa8)", position: "relative", boxSizing: "border-box" });
    $("div", "abs", img, { left: "130px", top: "18px", width: "34px", height: "34px", borderRadius: "50%", background: "#fff6c9" });
    const rot = $("div", "abs", img, { left: "88px", top: "-34px", width: "24px", height: "24px", fontSize: "20px", lineHeight: "24px", textAlign: "center", color: "#185abd" }); rot.innerHTML = "&#10227;";
    const txtA = $("span", "", pA); txtA.textContent = "Le centre HELP-ME accueille chaque semaine des jeunes et des adultes pour apprendre l’informatique. Les ateliers ont lieu le matin et l’après-midi, avec des exercices pratiques sur ordinateur et un suivi personnalisé.";
    const pB = $("p", "", P);
    const dc = $("span", "", pB); dc.textContent = "N";
    $("span", "", pB).textContent = "otre association forme aussi les femmes et les commerçants à Word, Excel et Internet, pour trouver un emploi ou gérer une activité.";
    const shape = $("div", "abs", P, { left: "470px", top: "300px", width: "190px", height: "110px", background: "#4472c4", border: "2px solid #2f528f", borderRadius: "6px", transformOrigin: "0 0", zIndex: 3 });
    const tbx = $("div", "abs", P, { border: "1.5px solid #333", background: "#fff", padding: "8px 12px", fontSize: "18px", zIndex: 3 });
    const tbT = $("span", "", tbx);
    const eq = $("div", "abs", P, { left: "90px", top: "700px", width: "580px", height: "60px", background: "#eef3fb", border: "1px solid #b9c9e6", display: "flex", alignItems: "center", justifyContent: "center", fontFamily: "Cambria Math, Cambria, serif", fontStyle: "italic", fontSize: "28px" });
    // ---------------- instants clés
    const tIns = S(6, 0.6), tShp = [S(11, 0.25), S(11, 0.85)], tDel = S(33, 0.45), tFx = S(37, 0.7), tRot = [S(38, 0.4), S(38, 0.85)];
    const tH = S(41, 0.75), tHtype = [S(42, 0.15), S(42, 0.85)], tHedit = [S(47, 0.45), S(47, 0.9)], tHnum = S(48, 0.55), tHclr = [S(52, 0.3), S(52, 0.85)], tHdel = S(53, 0.85);
    const tTb = S(56, 0.8), tTbT = [S(57, 0.15), S(57, 0.9)], tTbM = [S(58, 0.2), S(58, 0.75)], tDc = S(62, 0.7), tScroll = S(65, 0.4), tEq = S(68, 0.2), tPy = S(69, 0.65);
    const edit = t => (t >= tH && t < S(42, 1) + 0.3) || (t >= S(44, 0.55) && t < S(49, 0.6)) || (t >= S(51, 0.5) && t < tHdel);
    const selImg = t => (t >= S(13, 0.3) && t < S(30, 1) + 0.3) || (t >= S(36, 0.3) && t < S(38, 1) + 0.3) || (t >= S(28, 0.3) && t < S(30, 1));
    const lerp = (a, b, k) => a + (b - a) * Math.max(0, Math.min(1, k));
    const prog = (t, ab) => (t - ab[0]) / (ab[1] - ab[0]);
    /** Applique l'état du document à l'instant t (utilisé pour le rendu et pour viser les cibles). */
    const st = t => {
      // image et habillage
      img.style.display = t >= tIns ? "" : "none";
      let m = "inline";
      [[S(17, 0.2), "square"], [S(19, 0.2), "tight"], [S(21, 0.2), "front"], [S(23, 0.2), "tb"], [S(25, 0.2), "inline"], [S(30, 0.2), "left"], [S(30, 0.48), "center"], [S(30, 0.76), "right"]].forEach(([a, v]) => { if (t >= a) m = v; });
      Object.assign(img.style, { float: "none", position: "relative", left: "", top: "", margin: "0", display: t >= tIns ? "inline-block" : "none", shapeOutside: "none", borderRadius: "0", verticalAlign: "middle", zIndex: "" });
      if (m === "square") Object.assign(img.style, { float: "left", margin: "4px 18px 8px 0" });
      if (m === "tight") Object.assign(img.style, { float: "left", margin: "0 2px 0 0", shapeOutside: "ellipse(50% 50%)", borderRadius: "50%" });
      if (m === "front") Object.assign(img.style, { position: "absolute", left: "250px", top: "8px", zIndex: 2 });
      if (m === "tb") Object.assign(img.style, { display: t >= tIns ? "block" : "none", margin: "8px 0" });
      if (m === "inline") Object.assign(img.style, { margin: "0 8px 0 0" });
      if (m === "left" || m === "center" || m === "right") Object.assign(img.style, { display: "block", margin: m === "left" ? "8px 0" : m === "center" ? "8px auto" : "8px 0 8px auto" });
      img.style.outline = selImg(t) ? "2px solid #7a9cd6" : "none";
      rot.style.display = selImg(t) && m !== "tight" ? "block" : "none";
      img.style.boxShadow = t >= tFx ? "8px 8px 14px rgba(0,0,0,.45)" : "none";
      img.style.transform = `rotate(${lerp(0, 12, prog(t, tRot))}deg)`;
      // forme dessinée puis supprimée
      const k = Math.max(0.02, Math.min(1, prog(t, tShp)));
      shape.style.display = t >= tShp[0] && t < tDel ? "block" : "none";
      shape.style.transform = `scale(${k})`;
      shape.style.outline = t >= S(32, 0.3) && t < tDel ? "2px solid #7a9cd6" : (t >= tShp[0] && t < S(11, 1) + 0.3 ? "2px solid #7a9cd6" : "none");
      // en-tête
      let h = "";
      if (t >= tH) h = "[Tapez ici]";
      if (t >= tHtype[0]) { const s = "Association HELP-ME · Rapport 2026"; h = s.slice(0, Math.round(s.length * Math.min(1, prog(t, tHtype)))); }
      if (t >= tHedit[0]) { const s = "Association HELP-ME · Rapport d’activité 2026"; h = s.slice(0, Math.max(34, Math.round(s.length * Math.min(1, prog(t, tHedit))))); }
      if (t >= tHclr[0]) { const s = "Association HELP-ME · Rapport d’activité 2026"; h = s.slice(0, Math.round(s.length * (1 - Math.min(1, prog(t, tHclr))))); }
      if (t >= tHdel) h = "";
      if (hTxt.textContent !== h) hTxt.textContent = h;
      hNum.textContent = t >= tHnum && t < tHclr[0] ? "Page 1" : "";
      hdr.style.display = t >= tH && t < tHdel ? "flex" : "none";
      hdr.style.borderBottom = edit(t) ? "1.5px dashed #185abd" : "2px solid #2f5496";
      hLab.style.display = edit(t) ? "block" : "none";
      [pA, pB].forEach(p => p.style.opacity = edit(t) ? 0.45 : 1);
      P.querySelector(".h1").style.opacity = edit(t) ? 0.45 : 1;
      // zone de texte
      const mv = Math.max(0, Math.min(1, prog(t, tTbM)));
      Object.assign(tbx.style, { display: t >= tTb ? "block" : "none", left: lerp(90, 330, mv) + "px", top: lerp(590, 560, mv) + "px", width: lerp(250, 330, mv) + "px", outline: t >= tTb && t < S(58, 1) + 0.3 ? "1.5px dashed #7a9cd6" : "none" });
      const tx = "À retenir : enregistrez souvent votre travail !"; const n = t < tTbT[0] ? 0 : Math.round(tx.length * Math.min(1, prog(t, tTbT)));
      if (tbT.textContent !== tx.slice(0, n)) tbT.textContent = tx.slice(0, n);
      // lettrine
      Object.assign(dc.style, t >= tDc ? { float: "left", fontSize: "66px", lineHeight: "58px", margin: "6px 8px 0 0", color: "#2f5496", background: "" } : { float: "none", fontSize: "", lineHeight: "", margin: "0", color: "", background: t >= S(60, 0.4) && t < tDc ? "#b4cdf0" : "" });
      // équation (la page défile)
      P.style.top = lerp(30, -150, (t - tScroll) / 0.8) + "px";
      eq.style.display = t >= tEq ? "flex" : "none";
      const e = t < tPy ? `<span style="color:#888;font-style:normal;font-size:20px">Tapez une équation ici.</span>` : t < S(71, 0.15) ? "a² + b² = c²" : t < S(71, 0.7) ? "a² + b² = c² &nbsp; x^2" : "a² + b² = c² &nbsp; x²";
      if (eq._h !== e) { eq.innerHTML = e; eq._h = e; }
    };
    E.track(st);
    const at = (t, el, dx, dy) => { st(t); return pos(typeof el === "function" ? el() : el, R, dx, dy); };
    // onglets contextuels
    E.track(t => { W.tabs["Format de l’image"].style.display = (t >= S(14, 0) && t < S(31, 0)) || (t >= S(36, 0.3) && t < S(39, 0)) ? "" : "none"; W.tabs["En-tête et pied de page"].style.display = edit(t) ? "" : "none"; });
    // ---------------- menus et boîtes
    const IMG = ["#ffb35c,#3b82c4", "#9ad17a,#2a7d5f", "#d8b4fe,#5b3fa0", "#ffd27a,#c43e1c"];
    const thumbs = `<div style="display:flex;gap:16px;margin:6px 0 10px">${["Fleuve.jpg", "Marché.jpg", "Classe.jpg", "Coucher.jpg"].map((n, i) => `<div class="th${i}" style="text-align:center;font-size:13px;padding:4px;${i === 0 ? "background:#dbe6f6" : ""}"><div style="width:96px;height:66px;background:linear-gradient(180deg,${IMG[i]})"></div>${n}</div>`).join("")}</div>Nom de fichier : <span class="fld" style="min-width:200px">Fleuve.jpg</span>`;
    const shapes = `<div style="font-size:13px;color:#666;padding:4px 8px">Rectangles · Formes de base · Flèches</div><div style="display:grid;grid-template-columns:repeat(6,40px);gap:6px;padding:6px 8px;font-size:28px;text-align:center">${["&#9645;", "&#9634;", "&#9711;", "&#9651;", "&#10140;", "&#9734;", "&#9671;", "&#11040;", "&#8680;", "&#9825;", "&#9729;", "&#9728;"].map((c, i) => `<div style="${i === 0 ? "outline:2px solid #326fbf;background:#eef4fc" : ""}">${c}</div>`).join("")}</div>`;
    const WRAP = ["Aligné sur le texte", "Carré", "Rapproché", "Au travers", "Haut et bas", "Derrière le texte", "Devant le texte"];
    const hdrGal = `<div style="font-size:13px;color:#666;padding:2px 8px">Intégré</div>${["Vide", "Vide (trois colonnes)", "Bande", "Austin"].map((n, i) => `<div style="padding:6px 8px"><div style="height:34px;border:1px solid #ddd;${i === 2 ? "background:#2f5496;" : ""}"></div><span style="font-size:13px">${n}</span></div>`).join("")}`;
    const L = [];
    const add = b => { L.push(b); return b; };
    // images
    add({ s: 1, f: 0.2, cam: [800, 450, 1.0] });
    add({ s: 2, f: 0.4, tab: "Insertion", go: () => W.tabs.Insertion, cam: [520, 200, 1.8] });
    add({ s: 3, f: 0.4, go: "Images", menu: { items: ["&#128187; Ce périphérique…", "&#128444; Images de stock…", "&#127760; Images en ligne…"], hl: 0, w: 280 }, until: 5, uf: 0.95 });
    const mImg = L[L.length - 1];
    add({ s: 4, f: 0.3, go: () => mImg._menu.querySelector(".mi0"), clicks: 0, dur: 0.5 });
    add({ s: 5, f: 0.35, go: () => mImg._menu.querySelector(".mi2"), clicks: 0, dur: 0.5 });
    add({ s: 5, f: 0.85, go: () => mImg._menu.querySelector(".mi0"), dur: 0.4 });
    add({ s: 6, f: 0.0, dialog: { title: "Insérer une image", x: 470, y: 240, w: 600, html: thumbs, ok: "Insérer", okAt: 6, okF: 0.5 }, until: 6, uf: 0.58, cam: [780, 400, 1.4] });
    add({ s: 6, f: 0.75, go: () => at(tIns + 0.3, img), clicks: 0, cam: [780, 420, 1.3] });
    // formes
    add({ s: 8, f: 0.4, tab: "Insertion", go: () => W.tabs.Insertion, cam: [520, 200, 1.8] });
    const mF = add({ s: 9, f: 0.4, go: "Formes", menu: { items: [shapes], w: 300 }, until: 10, uf: 0.9 });
    add({ s: 10, f: 0.6, go: () => mF._menu.querySelector(".mi0 div div"), dur: 0.6 });
    add({ s: 11, f: 0.22, go: [PX + 470, PY + 300], clicks: 0, cam: [880, 520, 1.3] });
    add({ s: 11, f: 0.85, go: [PX + 660, PY + 410], clicks: 0, dur: 1.2 });
    // habillage
    add({ s: 13, f: 0.3, go: () => at(S(13, 0.5), img), cam: [820, 430, 1.25] });
    add({ s: 15, f: 0.2, tab: "Format de l’image", go: () => el.wrap, cam: [700, 300, 1.2], menu: { items: WRAP, x: 1190, y: 230, w: 260 }, until: 25, uf: 1,
      run: (t, app, b) => { [[1, 17], [2, 19], [6, 21], [4, 23], [0, 25]].forEach(([i, s], k, a) => E.cls(b._menu.querySelector(".mi" + i), "hl", S(s, 0.05), k + 1 < a.length ? S(a[k + 1][1], 0.05) : S(25, 1))); } });
    [[1, 17], [2, 19], [6, 21], [4, 23], [0, 25]].forEach(([i, s], k) => add({ s, f: 0.12, go: () => L.find(b => b.s === 15 && b._menu)._menu.querySelector(".mi" + i), dur: 0.5, cam: k ? undefined : [880, 420, 1.15] }));
    // aligner
    add({ s: 28, f: 0.35, go: () => at(S(28, 0.4), img), cam: [820, 430, 1.25] });
    add({ s: 29, f: 0.4, tab: "Format de l’image", go: () => W.tabs["Format de l’image"], cam: [900, 200, 1.8] });
    const mA = add({ s: 30, f: 0.1, go: () => el.algn, cam: [880, 420, 1.15], menu: { items: ["Aligner à gauche", "Centrer", "Aligner à droite", "-", "Aligner en haut", "Aligner au milieu", "Aligner en bas"], x: 1190, y: 230, w: 240 }, until: 30, uf: 0.95,
      run: (t, app, b) => { E.cls(b._menu.querySelector(".mi0"), "hl", S(30, 0.15), S(30, 0.45)); E.cls(b._menu.querySelector(".mi1"), "hl", S(30, 0.45), S(30, 0.72)); E.cls(b._menu.querySelector(".mi2"), "hl", S(30, 0.72), S(30, 1)); } });
    add({ s: 30, f: 0.42, go: () => mA._menu.querySelector(".mi1"), dur: 0.4 });
    add({ s: 30, f: 0.7, go: () => mA._menu.querySelector(".mi2"), dur: 0.4 });
    // supprimer la forme
    add({ s: 32, f: 0.3, go: () => at(S(32, 0.5), shape, 0, 0), cam: [880, 520, 1.3] });
    add({ s: 33, f: 0.25, keys: ["Supprimer", "Suppr"] });
    // effets et rotation
    add({ s: 36, f: 0.3, go: () => at(S(36, 0.5), img), cam: [880, 430, 1.25] });
    add({ s: 37, f: 0.2, tab: "Format de l’image", go: () => el.fx, cam: [700, 300, 1.2], menu: { items: ["Prédéfini ›", "Ombre ›", "Réflexion ›", "Lumière ›", "Bordures adoucies ›", "Biseau ›", "Rotation 3D ›"], hl: 1, hlAt: 37, hlF: 0.5, pick: true, w: 260, x: 1190, y: 230 }, until: 37, uf: 0.68 });
    add({ s: 38, f: 0.3, go: () => at(S(38, 0.35), rot), clicks: 0, cam: [880, 430, 1.3] });
    add({ s: 38, f: 0.85, go: () => { const [x, y] = at(S(38, 0.35), rot); return [x + 70, y + 14]; }, clicks: 0, dur: 1.6 });
    // en-tête et pied de page
    add({ s: 40, f: 0.4, tab: "Insertion", go: () => W.tabs.Insertion, cam: [700, 200, 1.7] });
    const mH = add({ s: 41, f: 0.2, go: "En-tête", menu: { items: [hdrGal, "-", "Modifier l’en-tête", "Supprimer l’en-tête"], w: 280 }, until: 41, uf: 0.72 });
    add({ s: 41, f: 0.6, go: () => mH._menu.querySelector(".mi0 div:nth-child(4)"), dur: 0.4 });
    add({ s: 42, f: 0.1, go: [PX + 200, PY + 36], cam: [800, 300, 1.6] });
    add({ s: 44, f: 0.3, go: [PX + 380, PY + 130], clicks: 0 });
    add({ s: 44, f: 0.55, go: [PX + 380, PY + 36], clicks: 2 });
    add({ s: 45, f: 0.3, tab: "En-tête et pied de page", go: () => W.tabs["En-tête et pied de page"], cam: [900, 200, 1.6] });
    add({ s: 47, f: 0.4, go: [PX + 420, PY + 36], cam: [800, 300, 1.6] });
    add({ s: 48, f: 0.4, go: () => el.hpgnum, cam: [500, 200, 1.8], menu: { items: ["Haut de page ›", "Bas de page ›", "Position actuelle ›", "-", "Format des numéros de page…"], hl: 0, w: 260 }, until: 48, uf: 0.6 });
    add({ s: 49, f: 0.5, go: [PX + 380, PY + 300], clicks: 2, cam: [800, 380, 1.35] });
    add({ s: 51, f: 0.4, go: [PX + 380, PY + 36], clicks: 2, cam: [800, 300, 1.6] });
    add({ s: 52, f: 0.25, keys: ["Effacer", "&#9003; Retour arrière"] });
    add({ s: 53, f: 0.35, tab: "Insertion", go: "En-tête", cam: [700, 200, 1.7], menu: { items: [hdrGal, "-", "Modifier l’en-tête", "Supprimer l’en-tête"], hl: 3, hlAt: 53, hlF: 0.75, pick: true, w: 280 }, until: 53, uf: 0.85 });
    // zone de texte
    add({ s: 55, f: 0.3, tab: "Insertion", go: () => W.tabs.Insertion, cam: [900, 200, 1.7] });
    add({ s: 56, f: 0.2, go: () => el.tbox, menu: { items: [`<div style="display:flex;gap:10px;padding:4px">${["Zone de texte simple", "Encadré", "Citation"].map(n => `<div style="width:92px;text-align:center;font-size:12px"><div style="height:60px;border:1px solid #999;margin-bottom:3px"></div>${n}</div>`).join("")}</div>`, "-", "Dessiner une zone de texte"], hl: 2, hlAt: 56, hlF: 0.6, pick: true, w: 330 }, until: 56, uf: 0.75 });
    add({ s: 57, f: 0.1, go: [PX + 110, PY + 610], cam: [700, 700, 1.4] });
    add({ s: 58, f: 0.18, go: [PX + 150, PY + 592], clicks: 0, dur: 0.5 });
    add({ s: 58, f: 0.75, go: [PX + 390, PY + 562], clicks: 0, dur: 1.2 });
    // lettrine
    add({ s: 60, f: 0.3, go: () => at(S(60, 0.4), dc), cam: [760, 500, 1.4] });
    add({ s: 61, f: 0.3, tab: "Insertion", go: () => W.tabs.Insertion, cam: [900, 200, 1.7] });
    add({ s: 62, f: 0.2, go: () => el.drop, menu: { items: ["&#8801; Aucune", "<b style='font-size:20px'>A</b>&#8801; Dans le texte", "<b style='font-size:20px'>A</b> &#8801; Dans la marge", "-", "Options de lettrine…"], hl: 1, hlAt: 62, hlF: 0.55, pick: true, w: 260 }, until: 62, uf: 0.68 });
    add({ s: 62, f: 0.85, go: () => at(tDc + 0.2, dc), clicks: 0, cam: [760, 500, 1.4] });
    add({ s: 64, f: 0.15, dialog: { title: "Lettrine", x: 560, y: 240, w: 420, html: `Position :<div style="display:flex;gap:14px;margin:8px 0 12px">${["Aucune", "Dans le texte", "Dans la marge"].map((n, i) => `<div style="text-align:center;font-size:13px;padding:6px;${i === 1 ? "outline:2px solid #326fbf" : ""}"><div style="width:70px;height:56px;border:1px solid #bbb;font-size:30px;font-weight:700">${i ? "A" : ""}</div>${n}</div>`).join("")}</div>Police : <span class="fld">Calibri</span><br>Hauteur (lignes) : <span class="fld" style="min-width:60px">3</span><br>Distance du texte : <span class="fld" style="min-width:60px">0 cm</span>`, okAt: 64, okF: 0.9 }, until: 64, uf: 0.95, cam: [780, 420, 1.4] });
    // équations
    add({ s: 66, f: 0.3, tab: "Insertion", go: () => W.tabs.Insertion, cam: [1000, 200, 1.7] });
    add({ s: 67, f: 0.3, go: () => el.eq });
    add({ s: 68, f: 0.4, go: () => at(tEq + 0.5, eq), cam: [760, 640, 1.35] });
    add({ s: 69, f: 0.1, go: () => el.eq, cam: [1000, 330, 1.4], menu: { items: ["<b>Aire d’un cercle</b><br><i style='font-family:serif;font-size:20px'>A = πr²</i>", "<b>Théorème de Pythagore</b><br><i style='font-family:serif;font-size:20px'>a² + b² = c²</i>", "<b>Formule quadratique</b><br><i style='font-family:serif;font-size:20px'>x = (−b ± √(b² − 4ac)) / 2a</i>", "-", "&pi; Insérer une nouvelle équation"], hl: 1, hlAt: 69, hlF: 0.55, pick: true, w: 340, dx: -200 }, until: 69, uf: 0.65 });
    add({ s: 69, f: 0.85, go: () => at(tPy + 0.3, eq), clicks: 0, cam: [760, 640, 1.35] });
    add({ s: 71, f: 0.1, keys: ["Puissance", "x", "^", "2"] });
    beats(E, W, L, { last: last == null ? 71 : last });
    st(0);
    cursorModes(E, W.cursor, [[0, "arrow"], [S(11, 0.1), "cross"], [S(11, 1) + 0.2, "arrow"], [S(57, 0.0), "cross"], [S(57, 0.4), "arrow"]]);
    // ---------------- cartes
    const cpos = { left: "40px", right: "auto", top: "700px", width: "460px" }, posR = { left: "auto", right: "40px", top: "60px", width: "460px" };
    E.card(`Insertion › Images<small>« Ce périphérique » : une image de l’ordinateur. « Images en ligne » : depuis Internet.</small>`, S(3, 0.3), S(5, 1) + 0.2, posR);
    E.card(`Insertion › Formes<small>Choisissez la forme, puis cliquez-glissez dans le document.</small>`, S(9, 0.3), S(11, 1) + 0.2, posR);
    E.card(`Format de l’image<small>Cet onglet apparaît quand l’image est sélectionnée.</small>`, S(14, 0), S(14, 1) + 0.2, posR);
    [[17, "Carré", "Le texte entoure l’image en carré."], [19, "Rapproché", "Le texte suit au plus près la forme de l’image."], [21, "Devant le texte (sans habillage)", "Le texte ne s’adapte pas : l’image passe par-dessus."], [23, "Haut et bas", "Le texte seulement au-dessus et en dessous."], [25, "Aligné sur le texte", "L’image se déplace avec le texte, comme une lettre."]]
      .forEach(([s, a, b], i, arr) => E.card(`${a}<small>${b}</small>`, S(s, 0), i + 1 < arr.length ? S(arr[i + 1][0], 0) - 0.1 : S(26, 1) + 0.2, cpos));
    E.card(`Format › Aligner<small>À gauche, centré ou à droite de la page.</small>`, S(30, 0.1), S(30, 1) + 0.2, cpos);
    E.card(`Ombre, bordure, rotation<small>Format › Effets ; pour pivoter, faites tourner la poignée &#10227; au-dessus de l’image.</small>`, S(37, 0.1), S(38, 1) + 0.2, cpos);
    E.card(`Insertion › En-tête ou Pied de page<small>Choisissez un style, puis tapez votre texte.</small>`, S(41, 0), S(42, 1) + 0.2, posR);
    E.card(`Double-clic<small>Double-cliquez en haut de la page (en-tête) ou en bas (pied de page) pour les modifier.</small>`, S(43, 0), S(45, 1), posR);
    E.card(`Numéros de page, date, image<small>Dans l’onglet En-tête et pied de page.</small>`, S(48, 0), S(48, 1) + 0.2, posR);
    E.card(`Quitter<small>Double-cliquez dans le corps du document.</small>`, S(49, 0.3), S(49, 1) + 0.2, posR);
    E.card(`Supprimer l’en-tête<small>Insertion › En-tête › Supprimer l’en-tête (de même pour le pied de page).</small>`, S(53, 0.1), S(53, 1) + 0.2, posR);
    E.card(`Insertion › Zone de texte<small>Un cadre de texte que l’on peut déplacer et redimensionner.</small>`, S(56, 0), S(58, 1) + 0.2, posR);
    E.card(`Insertion › Lettrine<small>Une grande première lettre, dans le texte ou dans la marge.</small>`, S(62, 0), S(64, 1) + 0.2, posR);
    E.card(`Insertion › Équation<small>Une équation prédéfinie ou la vôtre.</small>`, S(67, 0), S(69, 1) + 0.2, posR);
    E.card(`Astuce<div style="margin-top:10px;font-size:24px;line-height:1.6">x<b>^</b>2 → x²<br><b>\\frac</b> → fraction</div>`, S(70, 0), 999, posR);
  }
  /** Copie de E dont S(i, f) suit une autre numérotation des phrases : fn(i, f) -> [i2, f2] ou null (jamais). */
  function remap(E, fn) {
    const S0 = E.S, E2 = Object.create(E);
    E2.S = (i, f) => { f = f == null ? 0 : f; if (f > 1 || f < 0) { const m = fn(i, 0); return m ? S0(m[0], 0) + f : 1e6; } const m = fn(i, f); return m ? S0(m[0], m[1]) : 1e6; };
    return E2;
  }

  return { board, ppt, beats, imgHdr, remap, findIn, backstage, excel, CROSS, deskSet, laptopSet, mouseCard, touchCard, mouseSVG, pos, corner, screenCam, IBEAM, cursorModes, typeText, keysCard, word, words, selectRange, tour };
})();
