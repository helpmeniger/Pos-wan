/* Leçon animée « Créer un graphique dans Excel » (code-barres 1017, vidéo graphiqueexcel). */
(function () {
  const T = window.T["1017"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Créer un graphique"], [1, "Les données"], [4, "Insertion › Graphique"], [9, "Titre, style, étiquettes"], [12, "Lire le graphique"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {}); d.led.classList.add("on");
      const X = SC.excel(E, d.screen, 1076, 605, "Ventes");
      // ---------------- onglet contextuel « Création de graphique »
      const tabsEl = X.root.querySelector(".tabs"), ribbon = X.root.querySelector(".ribbon");
      X.tabs["Création de graphique"] = $("span", "ctx", tabsEl); X.tabs["Création de graphique"].textContent = "Création de graphique";
      const rbC = X.rb["Création de graphique"] = $("div", "rb", ribbon);
      const grp = (label, html) => { const g = $("div", "grp", rbC); $("div", "gc", g).innerHTML = html; $("div", "gl", g).textContent = label; return g; };
      grp("Dispositions du graphique", `<span class="b big addel"><i style="background:#5a6b80">+</i>Ajouter un élément</span>`);
      const COLS = ["#4472c4", "#ed7d31", "#21a366", "#7030a0", "#c43e1c"];
      const gS = grp("Styles du graphique", `<div class="sty" style="gap:6px">${COLS.map(c => `<div style="width:74px;height:62px;display:flex;align-items:flex-end;gap:4px;padding:6px">${[30, 18, 40, 28].map(h => `<i style="display:block;width:11px;height:${h}px;background:${c}"></i>`).join("")}</div>`).join("")}</div>`);
      const styles = [...gS.querySelectorAll(".sty > div")];
      const tChart = S(8, 0.55), tCtx = tChart;
      E.track(t => { const on = t >= tCtx; X.tabs["Création de graphique"].style.display = on ? "" : "none"; });
      // bouton « Graphique en colonnes » dans Insertion › Graphiques
      const gGraph = [...X.rb.Insertion.querySelectorAll(".grp")].find(g => g.textContent.includes("Graphiques"));
      const bCol = $("span", "b big", gGraph.querySelector(".gc")); bCol.innerHTML = `<i style="background:#4472c4">&#9612;&#9612;</i>Colonnes`;
      gGraph.querySelector(".gc").insertBefore(bCol, gGraph.querySelector(".gc").children[1]);
      // ---------------- données
      const DATA = [["Janvier", 150000], ["Février", 120000], ["Mars", 180000], ["Avril", 160000], ["Mai", 210000], ["Juin", 240000]];
      const fmt = n => String(n).replace(/\B(?=(\d{3})+(?!\d))/g, " ");
      const a0 = S(2, 0.1), a1 = S(3, 1);
      const items = [["A1", "Mois"], ["B1", "Ventes"]].concat(DATA.flatMap(([m, v], i) => [["A" + (i + 2), m], ["B" + (i + 2), String(v)]]));
      items.forEach(([k, v], i) => { const s = a0 + (a1 - a0) * i / items.length; X.type(k, v, s, s + (a1 - a0) / items.length * 0.8, i < 2 ? "hd" : null); });
      X.selectAt([[0, "A1"], [a0, "A1"], [S(2, 0.5), "A4"], [S(3, 0.5), "B7"], [S(4, 0.1), "A1"]]);
      X.range("A1", "B7", S(4, 0.2), tChart + 0.6, 0.6);
      // ---------------- graphique
      const ch = $("div", "abs", X.layer, { left: "560px", top: "260px", width: "760px", height: "470px", background: "#fff", border: "1px solid #bbb", boxShadow: "0 3px 12px rgba(0,0,0,.18)", zIndex: 10, fontFamily: "Calibri, Carlito, Arial, sans-serif" });
      const ttl = $("div", "abs", ch, { left: "0", right: "0", top: "14px", textAlign: "center", fontSize: "26px", color: "#404040" });
      const plot = $("div", "abs", ch, { left: "110px", right: "30px", top: "70px", bottom: "60px", borderLeft: "1px solid #999", borderBottom: "1px solid #999" });
      for (let i = 1; i <= 5; i++) { const g = $("div", "abs", plot, { left: "0", right: "0", bottom: i * 20 + "%", borderTop: "1px solid #e5e5e5" }); const lb = $("div", "abs", ch, { left: "20px", width: "80px", textAlign: "right", fontSize: "15px", color: "#595959" }); lb.textContent = fmt(i * 50000); lb.style.top = 70 + (340 * (1 - i / 5)) - 9 + "px"; void g; }
      const bars = DATA.map(([m, v], i) => {
        const w = 100 / DATA.length;
        const b = $("div", "abs", plot, { left: (i * w + w * 0.2) + "%", width: w * 0.6 + "%", bottom: "0", height: "0", background: COLS[0] });
        const lab = $("div", "abs", b, { left: "-20px", right: "-20px", top: "-26px", textAlign: "center", fontSize: "15px", color: "#333" }); lab.textContent = fmt(v);
        const xl = $("div", "abs", ch, { width: 620 / DATA.length + "px", left: 110 + i * 620 / DATA.length + "px", bottom: "30px", textAlign: "center", fontSize: "16px", color: "#595959" }); xl.textContent = m;
        b._v = v; b._lab = lab; return b;
      });
      E.show(ch, tChart, 1e9, 0.3);
      E.track(t => { const p = Math.max(0, Math.min(1, (t - tChart - 0.2) / 0.9)); bars.forEach((b, i) => { const h = (b._v / 250000) * 100 * Math.min(1, Math.max(0, p * 1.4 - i * 0.08)); b.style.height = h + "%"; }); });
      // titre tapé, style changé, étiquettes affichées
      const tTit = S(9, 0.55), tSty = S(10, 0.7), tLab = S(11, 0.82);
      const nTit = "Ventes par mois";
      E.track(t => { const v = t < tTit ? "Titre du graphique" : nTit.slice(0, Math.round(nTit.length * Math.min(1, (t - tTit) / 0.9))); if (ttl._v !== v) { ttl._v = v; ttl.textContent = v; ttl.style.fontWeight = t >= tTit ? "700" : ""; } });
      E.track(t => { const c = t >= tSty ? COLS[2] : COLS[0]; bars.forEach(b => { if (b.style.background !== c) b.style.background = c; b._lab.style.display = t >= tLab ? "" : "none"; }); });
      const plus = $("div", "abs", X.layer, { left: "1330px", top: "270px", width: "36px", height: "36px", background: "#fff", border: "1px solid #999", fontSize: "28px", lineHeight: "32px", textAlign: "center", color: "#107c41", zIndex: 11 }); plus.textContent = "+";
      E.show(plus, S(11, 0.1), S(11, 1) + 0.5, 0.2);
      // repères axes X et Y, flèche de tendance
      const mark = (css, a, b) => { const m = $("div", "abs", ch, Object.assign({ border: "4px solid #d9822b", borderRadius: "8px", pointerEvents: "none" }, css)); E.show(m, a, b, 0.25); return m; };
      mark({ left: "100px", right: "20px", bottom: "20px", height: "40px" }, S(14, 0.3), S(14, 1) + 0.2);
      mark({ left: "10px", width: "96px", top: "56px", bottom: "56px" }, S(15, 0.45), S(15, 1) + 0.2);
      mark({ left: "106px", right: "26px", top: "66px", bottom: "56px" }, S(15, 0.2), S(15, 1) + 0.2);
      const tr = $("div", "abs", ch, { left: "0", top: "0", width: "760px", height: "470px", pointerEvents: "none" });
      tr.innerHTML = `<svg width="760" height="470"><defs><marker id="ah" markerWidth="10" markerHeight="10" refX="6" refY="5" orient="auto"><path d="M0,0 L10,5 L0,10 z" fill="#c43e1c"/></marker></defs><path d="M170 250 Q 450 260 690 90" stroke="#c43e1c" stroke-width="5" fill="none" stroke-dasharray="12 8" marker-end="url(#ah)"/></svg>`;
      E.show(tr, S(16, 0.3), 1e9, 0.4);
      // ---------------- étapes
      const L = [];
      const add = b => (L.push(b), b);
      add({ s: 1, f: 0.2, go: () => X.cell("A1"), cam: [420, 420, 1.5] });
      add({ s: 4, f: 0.15, go: () => X.at("A1"), clicks: 0 });
      add({ s: 4, f: 0.35, go: () => X.at("B7"), clicks: 0, dur: 0.6 });
      add({ s: 5, f: 0.2, tab: "Insertion", go: () => X.tabs.Insertion, cam: [700, 260, 1.3] });
      add({ s: 6, f: 0.3, go: () => bCol, menu: { items: [`<b>Histogramme 2D</b>`, "&#9612;&#9612; Histogramme groupé", "&#9612;&#9612; Histogramme empilé", "-", `<b>Courbes 2D</b>`, "&#8613; Courbe", "&#8613; Courbe avec marques"], hl: 1, w: 300 }, until: 7, uf: 0.45 });
      add({ s: 7, f: 0.5, go: () => [...X.rb.Insertion.querySelectorAll(".b")].find(b => b.textContent.includes("Courbes")), menu: { items: [`<b>Courbes 2D</b>`, "&#8613; Courbe", "&#8613; Courbe avec marques", "&#8613; Courbe empilée"], hl: 1, w: 280 }, until: 7, uf: 0.98 });
      add({ s: 8, f: 0.1, go: () => bCol, menu: { items: [`<b>Histogramme 2D</b>`, "&#9612;&#9612; Histogramme groupé", "&#9612;&#9612; Histogramme empilé"], hl: 1, hlAt: 8, hlF: 0.4, pick: true, w: 300 }, until: 8, uf: 0.5 });
      add({ s: 8, f: 0.8, tab: "Création de graphique", go: [940, 560], clicks: 0, cam: [900, 470, 1.1] });
      add({ s: 9, f: 0.4, go: () => ttl, cam: [940, 380, 1.5] });
      add({ s: 10, f: 0.2, go: () => X.tabs["Création de graphique"], cam: [700, 300, 1.2] });
      add({ s: 10, f: 0.55, go: () => styles[2] });
      add({ s: 11, f: 0.2, go: () => plus, cam: [1000, 420, 1.3], menu: { items: ["<b>Éléments de graphique</b>", "&#9745; Axes", "&#9744; Titres des axes", "&#9745; Titre du graphique", "<span class=el>&#9744;</span> Étiquettes de données", "&#9744; Quadrillage", "&#9744; Légende"], hl: 4, hlAt: 11, hlF: 0.75, pick: true, w: 280, dx: -240 }, until: 11, uf: 0.98, run: (t, app, b) => E.track(tt => { const e = b._menu.querySelector(".el"); const v = tt >= tLab ? "☑" : "☐"; if (e.textContent !== v) e.textContent = v; }) });
      add({ s: 13, f: 0.2, go: [1250, 820], clicks: 0, cam: [940, 500, 1.3] });
      add({ s: 14, f: 0.4, go: () => bars[0], clicks: 0 });
      add({ s: 15, f: 0.3, go: () => bars[4], clicks: 0 });
      SC.beats(E, X, L, { last: 17 });
      // ---------------- cartes
      const pos = { left: "40px", right: "auto", top: "640px", width: "460px" }, posR = { left: "auto", right: "40px", top: "60px", width: "460px" };
      E.card(`Les données<small>Mois et ventes, dans un tableau.</small>`, S(2, 0.2), S(3, 1) + 0.2, posR);
      E.card(`Insertion › Graphiques<small>En colonnes ou en courbe (linéaire).</small>`, S(5, 0.3), S(8, 1), posR);
      E.card(`Titre du graphique<small>Cliquez dessus et tapez votre titre.</small>`, S(9, 0.2), S(9, 1) + 0.2, posR);
      E.card(`Création de graphique<small>Couleurs et style.</small>`, S(10, 0.2), S(10, 1) + 0.2, posR);
      E.card(`Bouton + › Étiquettes de données<small>Les montants s’affichent sur les colonnes.</small>`, S(11, 0.2), S(11, 1) + 0.3, posR);
      E.card(`Axe X (horizontal)<small>Les mois.</small>`, S(14, 0.3), S(14, 1) + 0.2, pos);
      E.card(`Axe Y (vertical)<small>Les ventes, en colonnes.</small>`, S(15, 0.2), S(15, 1) + 0.2, pos);
      E.card(`Les ventes augmentent<small>Le graphique montre l’évolution mois par mois : facile à analyser.</small>`, S(16, 0.3), 999, pos);
    }
  });
})();
