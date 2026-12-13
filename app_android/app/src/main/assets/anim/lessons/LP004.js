/* Leçon animée « L’interface de PowerPoint » (code P004, vidéo interfacepoint). */
(function () {
  const T = window.T["P004"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "L’interface de PowerPoint"], [1, "Barre de titre"], [7, "Ruban et onglets"], [23, "Volet des diapositives"], [27, "Zone principale"], [30, "Volet des notes"], [33, "Barre d’état"], [41, "Accès rapide"], [45, "Modes d’affichage"], [56, "Thèmes"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {}); d.led.classList.add("on");
      const P = SC.ppt(E, d.screen, 1076, 605, "Journée portes ouvertes");
      const R = P.root;
      // ---------------- contenu de la présentation
      const tTheme = S(58, 0.45);
      const sl = P.slide;
      sl.innerHTML = `<div class="ttl" style="position:absolute;left:80px;right:80px;top:170px;text-align:center;font-size:60px;font-family:'Calibri Light',Carlito,sans-serif">Journée portes ouvertes</div><div class="sub" style="position:absolute;left:80px;right:80px;top:290px;text-align:center;font-size:30px;color:#595959">Centre de formation HELP-ME</div><div class="img" style="position:absolute;right:70px;bottom:50px;width:150px;height:100px;border-radius:8px;background:linear-gradient(160deg,#f4b83a,#c43e1c)"></div>`;
      E.track(t => { const on = t >= tTheme; if (sl._th === on) return; sl._th = on; sl.style.background = on ? "linear-gradient(135deg,#1f3864,#2f5496)" : "#fff"; sl.querySelector(".ttl").style.color = on ? "#fff" : "#1b1b1b"; sl.querySelector(".sub").style.color = on ? "#dbe6f6" : "#595959"; P.thumbs[0].style.background = on ? "#1f3864" : "#fff"; });
      const mini = ["Journée portes ouvertes", "Programme", "Les ateliers", "Word et Excel", "Internet", "Merci !"];
      P.thumbs.forEach((th, i) => { th.innerHTML = `<i>${i + 1}</i><div style="text-align:center;margin-top:${i ? 6 : 30}px;font-size:${i ? 11 : 13}px;font-weight:600">${mini[i]}</div>${i ? '<div style="margin:6px 10px;height:4px;background:#ddd"></div><div style="margin:0 10px;height:4px;background:#ddd"></div>' : ""}`; });
      P.thumbs[0].classList.add("on");
      // notes
      const nTxt = "Saluer le public, puis présenter le programme de la journée.";
      E.track(t => { const a = S(32, 0.35), b = S(32, 0.9); const n = t < a ? -1 : Math.round(nTxt.length * Math.min(1, (t - a) / (b - a))); const v = n < 0 ? "Cliquez pour ajouter des commentaires" : nTxt.slice(0, n); if (P.notes._v !== v) { P.notes._v = v; P.notes.textContent = v; P.notes.style.color = n < 0 ? "#888" : "#1b1b1b"; } });
      // barre d'état détaillée
      const st = R.querySelector(".status");
      st.innerHTML = `<span class="sn">Diapositive 1 sur 10</span><span>Français (France)</span><span style="margin-left:auto">Commentaires &nbsp; <span class="vw"><b class="v1">&#9645;</b> <b class="v2">&#9638;</b> <b class="v3">&#128214;</b> <b class="slsh">&#9654;</b></span> &nbsp; <span class="zm">&#8722; ─────●──── + 70 %</span></span>`;
      const q = s => R.querySelector(s);
      // ---------------- cadres de repérage
      const frame = (el, a, b, pad) => {
        const f = $("div", "abs", P.layer, { border: "4px solid #d9822b", borderRadius: "8px", boxShadow: "0 0 0 4000px rgba(0,0,0,.18)", pointerEvents: "none", zIndex: 20 });
        const p = pad == null ? 4 : pad; const [x, y] = SC.corner(el, R);
        Object.assign(f.style, { left: x - p + "px", top: y - p + "px", width: el.offsetWidth + 2 * p + "px", height: el.offsetHeight + 2 * p + "px" });
        E.show(f, a, b, 0.25); return f;
      };
      const wt = q(".wt"), tabs = q(".tabs"), rib = q(".ribbon"), thumbs = q(".thumbs"), stage = q(".stage2");
      const qs = [...wt.querySelectorAll(".q")];
      const [qx, qy] = SC.corner(qs[0], R), qr = SC.corner(qs[2], R);
      const qaBox = $("div", "abs", R, { left: qx - 4 + "px", top: qy - 2 + "px", width: qr[0] + qs[2].offsetWidth - qx + 8 + "px", height: qs[0].offsetHeight + 4 + "px", pointerEvents: "none" });
      frame(wt, S(1, 0), S(6, 1) + 0.3, 2);
      frame(q(".ttl"), S(3, 0.2), S(4, 1));
      frame(qaBox, S(5, 0), S(5, 1) + 0.2);
      frame(q(".logo"), S(6, 0), S(6, 1) + 0.3);
      const rbAll = $("div", "abs", R, { left: "0", top: tabs.offsetTop + "px", width: "1600px", height: rib.offsetTop + rib.offsetHeight - tabs.offsetTop + "px", pointerEvents: "none" });
      frame(rbAll, S(7, 0), S(8, 1) + 0.3, 0);
      frame(tabs, S(9, 0), S(9, 1) + 0.3, 0);
      frame(thumbs, S(23, 0), S(26, 1) + 0.3, 0);
      frame(stage, S(27, 0), S(29, 1) + 0.3, 0);
      frame(P.notes, S(30, 0), S(32, 1) + 0.3, 0);
      frame(st, S(33, 0), S(35, 1) + 0.3, 0);
      frame(q(".sn"), S(36, 0), S(37, 1) + 0.3);
      frame(q(".vw"), S(38, 0), S(38, 1) + 0.3);
      frame(q(".zm"), S(39, 0), S(40, 1) + 0.3);
      frame(qaBox, S(41, 0), S(44, 1) + 0.3);
      frame(q(".vw"), S(45, 0), S(47, 1) + 0.3);
      // onglets présentés un par un
      const TABS = [[10, "Accueil"], [11, "Insertion"], [13, "Création"], [14, "Transitions"], [16, "Animations"], [18, "Diaporama"], [20, "Révision"], [22, "Affichage"]];
      TABS.forEach(([s, n], i) => { const end = i + 1 < TABS.length ? S(TABS[i + 1][0], 0) : S(22, 1) + 0.3; frame(rib, S(s, 0.05), end, 0); E.cls(P.tabs[n], "hl", S(s, 0.05), end); });
      // bouton accès rapide personnalisable
      const cust = $("span", "q", wt); cust.innerHTML = "&#9662;"; cust.style.marginLeft = "-6px";
      // ---------------- modes d'affichage
      const sorter = $("div", "abs", R, { left: "0", right: "0", top: "196px", bottom: "26px", background: "#f3f3f3", zIndex: 15, display: "grid", gridTemplateColumns: "repeat(5,260px)", gap: "30px", padding: "40px 60px", alignContent: "start" });
      sorter.innerHTML = Array.from({ length: 10 }, (_, i) => `<div style="height:146px;background:#fff;border:2px solid ${i ? "#d4d4d4" : "#c43e1c"};position:relative;font-size:14px;text-align:center;padding-top:${i ? 20 : 50}px;font-weight:600">${mini[i] || "Diapositive " + (i + 1)}<i style="position:absolute;left:4px;bottom:-24px;font-style:normal;color:#666;font-weight:400">${i + 1}</i></div>`).join("");
      E.show(sorter, S(50, 0.2), S(51, 1) + 0.2, 0.25);
      const reading = $("div", "abs", R, { left: "0", right: "0", top: "40px", bottom: "26px", background: "#2b2b2b", zIndex: 15, display: "flex", alignItems: "center", justifyContent: "center" });
      reading.innerHTML = `<div style="width:1300px;height:731px;background:#fff;display:flex;flex-direction:column;align-items:center;justify-content:center;font-family:Carlito,sans-serif"><div style="font-size:78px">Journée portes ouvertes</div><div style="font-size:38px;color:#595959;margin-top:20px">Centre de formation HELP-ME</div></div>`;
      E.show(reading, S(52, 0.2), S(53, 1) + 0.2, 0.25);
      const show = $("div", "abs", R, { inset: "0", background: "#000", zIndex: 45, display: "flex", alignItems: "center", justifyContent: "center" });
      show.innerHTML = `<div style="width:1600px;height:900px;background:#fff;display:flex;flex-direction:column;align-items:center;justify-content:center;font-family:Carlito,sans-serif"><div style="font-size:96px">Journée portes ouvertes</div><div style="font-size:46px;color:#595959;margin-top:24px">Centre de formation HELP-ME</div></div>`;
      E.show(show, S(54, 0.4), S(55, 1) + 0.2, 0.3);
      [[q(".v1"), 48], [q(".v2"), 50], [q(".v3"), 52], [q(".slsh"), 54]].forEach(([b, s]) => { b.style.borderRadius = "4px"; b.style.padding = "0 4px"; E.track(t => { b.style.background = t >= S(s, 0) && t < S(s + 1, 1) + 0.2 ? "#fbe3dc" : ""; }); });
      // ---------------- curseur, onglets, caméra
      const L = [];
      const add = b => (L.push(b), b);
      add({ s: 1, f: 0.2, go: () => q(".ttl"), clicks: 0, cam: [800, 250, 1.25] });
      add({ s: 5, f: 0.1, go: () => qs[0], clicks: 0 });
      add({ s: 5, f: 0.4, go: () => qs[1], clicks: 0, dur: 0.4 });
      add({ s: 5, f: 0.7, go: () => qs[2], clicks: 0, dur: 0.4 });
      add({ s: 6, f: 0.2, go: () => q(".logo"), clicks: 0 });
      add({ s: 7, f: 0.2, go: [800, 150], clicks: 0, cam: [800, 260, 1.3] });
      TABS.forEach(([s, n]) => add({ s, f: 0.05, tab: n, go: () => P.tabs[n] }));
      add({ s: 23, f: 0.1, tab: "Accueil", go: () => P.thumbs[1], clicks: 0, cam: [500, 470, 1.4] });
      add({ s: 26, f: 0.3, go: () => P.thumbs[2], clicks: 0 });
      add({ s: 27, f: 0.2, go: () => sl.querySelector(".ttl"), clicks: 0, cam: [800, 470, 1.1] });
      add({ s: 30, f: 0.2, go: () => P.notes, cam: [900, 660, 1.35] });
      add({ s: 33, f: 0.2, go: () => q(".sn"), clicks: 0, cam: [520, 690, 1.3] });
      add({ s: 38, f: 0.2, go: () => q(".vw"), clicks: 0, cam: [1100, 690, 1.3] });
      add({ s: 39, f: 0.2, go: () => q(".zm"), clicks: 0 });
      add({ s: 41, f: 0.2, go: () => qs[0], clicks: 0, cam: [520, 230, 1.5] });
      add({ s: 44, f: 0.2, go: () => cust, menu: { items: ["Personnaliser la barre d’outils Accès rapide", "-", "&#10003; Enregistrer", "&#10003; Annuler", "&#10003; Rétablir", "Nouveau", "Ouvrir", "Impression rapide", "Démarrer à partir du début"], hl: 8, w: 360 }, until: 44, uf: 0.95 });
      add({ s: 45, f: 0.2, go: () => q(".vw"), clicks: 0, cam: [1100, 690, 1.35] });
      add({ s: 48, f: 0.2, go: () => q(".v1") });
      add({ s: 50, f: 0.1, go: () => q(".v2"), cam: [800, 450, 1.0] });
      add({ s: 52, f: 0.1, go: () => q(".v3") });
      add({ s: 54, f: 0.2, go: () => q(".slsh") });
      add({ s: 56, f: 0.2, tab: "Création", go: () => P.rb["Création"].querySelector(".th6"), clicks: 0, cam: [600, 240, 1.4] });
      add({ s: 58, f: 0.3, go: () => P.rb["Création"].querySelectorAll(".th6 > div")[1], cam: [800, 400, 1.05] });
      SC.beats(E, P, L, { last: 58 });
      // ---------------- cartes
      const pos = { left: "auto", right: "40px", top: "330px", width: "440px" }, posL = { left: "40px", right: "auto", top: "330px", width: "440px" };
      const C = (h, a, b, p) => E.card(h, S(a, 0.1), S(b, 1) + 0.2, p || pos);
      C(`Barre de titre<small>Le nom du fichier et l’application, en haut de l’écran.</small>`, 1, 4);
      C(`Enregistrer · Annuler · Répéter<small>Icônes en haut à gauche.</small>`, 5, 6);
      C(`Le ruban<small>Les outils principaux, regroupés en onglets.</small>`, 7, 9);
      const TT = { 10: "Accueil<small>Police, paragraphe, diapositives.</small>", 11: "Insertion<small>Images, graphiques, tableaux, formes, vidéos.</small>", 13: "Création<small>Thèmes et arrière-plan.</small>", 14: "Transitions<small>Effets entre les diapositives.</small>", 16: "Animations<small>Faire bouger les objets.</small>", 18: "Diaporama<small>Lancer et régler la présentation.</small>", 20: "Révision<small>Orthographe, commentaires, comparaison.</small>", 22: "Affichage<small>Normal, trieuse, lecture.</small>" };
      TABS.forEach(([s], i) => C(TT[s], s, i + 1 < TABS.length ? TABS[i + 1][0] - 1 : 22));
      C(`Volet des diapositives<small>Miniatures : naviguer, ajouter, supprimer, déplacer.</small>`, 23, 26);
      C(`Zone principale<small>Modifiez la diapositive active : texte, images, vidéos…</small>`, 27, 29, { left: "auto", right: "40px", top: "60px", width: "440px" });
      C(`Volet des notes<small>Vos notes : visibles seulement en mode présentateur.</small>`, 30, 32, { left: "auto", right: "40px", top: "60px", width: "440px" });
      C(`Barre d’état<small>Numéro de diapositive, modes d’affichage, zoom.</small>`, 33, 40, { left: "auto", right: "40px", top: "60px", width: "440px" });
      C(`Accès rapide<small>Personnalisable : ajoutez vos outils préférés.</small>`, 41, 44, posL);
      C(`Normal<small>Pour modifier les diapositives.</small>`, 48, 49, { left: "auto", right: "40px", top: "60px", width: "440px" });
      C(`Trieuse de diapositives<small>Toutes les diapositives en miniature.</small>`, 50, 51, { left: "auto", right: "40px", top: "60px", width: "440px" });
      C(`Mode lecture<small>La présentation en plein écran.</small>`, 52, 53, { left: "auto", right: "40px", top: "60px", width: "440px" });
      C(`Diaporama<small>Lance la présentation.</small>`, 54, 55, { left: "auto", right: "40px", top: "60px", width: "440px" });
      E.card(`Création › Thèmes<small>Des thèmes tout prêts pour harmoniser vos diapositives.</small>`, S(56, 0.2), 999, { left: "40px", right: "auto", top: "640px", width: "440px" });
    }
  });
})();
