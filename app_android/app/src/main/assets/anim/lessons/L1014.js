/* Leçon animée « Poignée de recopie et mise en forme dans Excel » (code-barres 1014, vidéo copieexcel). */
(function () {
  const T = window.T["1014"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "La poignée de recopie"], [5, "Une liste de 1 à 10"], [13, "Multiplier une valeur"], [19, "Gras, italique, couleur"], [23, "Bordures"], [27, "Alignement"], [31, "Fusionner"], [35, "Nombres et dates"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {}); d.led.classList.add("on");
      const X = SC.excel(E, d.screen, 1076, 605, "Poignée de recopie");
      const bs = [...X.rb.Accueil.querySelectorAll(".b")];
      const btn = txt => bs.find(b => b.textContent.trim() === txt);
      const bG = btn("G"), bI = btn("I"), bBrd = btn("▦"), bFill = btn("▩"), bC = btn("≡"), bV = btn("⇅"), bF = btn("Fusionner");
      const nCombo = X.rb.Accueil.querySelectorAll(".combo")[2];
      const t2 = S(19, 0); // passage à la deuxième feuille (mise en forme)
      // ---------------- valeurs des cellules dans le temps : [case, texte, début, fin, durée de frappe]
      const V = [];
      const v = (k, txt, a, b, typ) => V.push([k, txt, a, b == null ? 1e9 : b, typ || 0]);
      // Feuille 1
      v("E1", "lundi", S(1, 0.05), t2, 0.5);
      v("E2", "mardi", S(4, 0.6), t2); v("E3", "mercredi", S(4, 0.72), t2);
      v("A1", "1", S(6, 0.45), t2, 0.2); v("A2", "2", S(7, 0.45), t2, 0.2);
      const dA = [S(10, 0.15), S(10, 0.85)];
      for (let r = 3; r <= 10; r++) v("A" + r, String(r), dA[0] + (dA[1] - dA[0]) * (r - 2) / 8, t2);
      v("C1", "2", S(14, 0.45), t2, 0.2);
      v("C2", "=C1*2", S(15, 0.35), S(15, 0.85), 0.5); v("C2", "4", S(15, 0.85), t2);
      const dC = [S(16, 0.3), S(16, 0.85)];
      [8, 16, 32].forEach((n, i) => v("C" + (i + 3), String(n), dC[0] + (dC[1] - dC[0]) * (i + 1) / 3, t2));
      // Feuille 2
      const tD = S(38, 0.8), tDate = S(39, 0.88);
      v("A1", "Ventes de la semaine", t2, S(34, 0.75));
      [["A2", "Produit"], ["B2", "Quantité"], ["C2", "Prix"], ["A3", "Riz"], ["B3", "2"], ["A4", "Huile"], ["B4", "1"], ["A5", "Sucre"], ["B5", "3"], ["A7", "Date"]].forEach(([k, x]) => v(k, x, t2));
      v("C4", "7500", t2, tD); v("C5", "3000", t2, tD);
      v("C3", "19000", S(38, 0.1), tD, 0.5);
      v("C3", "19 000 FCFA", tD); v("C4", "7 500 FCFA", tD); v("C5", "3 000 FCFA", tD);
      v("B7", "04/12/2024", S(39, 0.08), tDate, 0.6); v("B7", "mercredi 4 décembre 2024", tDate);
      const keys = [...new Set(V.map(x => x[0]))];
      E.track(t => {
        keys.forEach(k => {
          let txt = "", typing = null;
          V.forEach(([kk, x, a, b, ty]) => { if (kk === k && t >= a && t < b) { const n = ty && t < a + ty ? Math.round(x.length * (t - a) / ty) : x.length; txt = x.slice(0, n); if (ty && t < a + ty + 0.4) typing = txt; } });
          const c = X.cell(k); if (c._v !== txt) { c._v = txt; c.textContent = txt; c.classList.toggle("num", /^[=\d]/.test(txt) && !/^=/.test(txt) || /FCFA$/.test(txt)); }
          if (typing != null) X.fx.textContent = typing;
        });
      });
      E.track(t => { const f = t >= S(15, 0.85) && t < S(16, 0.2) ? "=C1*2" : null; if (f && X.fx.textContent !== f) X.fx.textContent = f; });
      // onglets de feuilles
      const sh = X.root.querySelector(".sheets");
      E.track(t => { const n = t >= t2 ? 2 : 1; if (sh._n !== n) { sh._n = n; sh.innerHTML = `<span${n === 1 ? ' class="on"' : ""}>Feuil1</span><span${n === 2 ? ' class="on"' : ""}>Feuil2</span><span style="color:#888">+</span>`; } });
      // ---------------- mise en forme (feuille 2)
      const tBold = S(22, 0.42), tIt = S(22, 0.6), tFill = S(22, 0.92), tIn = S(26, 0.55), tOut = S(26, 0.86), tH = S(30, 0.55), tVv = S(30, 0.82), tM = S(34, 0.75);
      X.cell("A1").style.fontWeight = "700"; X.cell("A1").style.fontSize = "18px";
      X.cell("B7").style.overflow = "visible";
      const hdr = ["A2", "B2", "C2"].map(X.cell), tbl = [];
      ["A", "B", "C"].forEach(c => { for (let r = 2; r <= 5; r++) tbl.push(X.cell(c + r)); });
      E.track(t => {
        const k = [t >= t2, t >= tBold, t >= tIt, t >= tFill, t >= tIn, t >= tH, t >= tVv].join();
        if (X._fk === k) return; X._fk = k;
        hdr.forEach(c => Object.assign(c.style, { height: t >= t2 ? "44px" : "", fontWeight: t >= tBold ? "700" : "", fontStyle: t >= tIt ? "italic" : "", background: t >= tFill ? "#ddebf7" : "", textAlign: t >= tH ? "center" : "", verticalAlign: t >= tVv ? "middle" : t >= t2 ? "bottom" : "" }));
        tbl.forEach(c => { c.style.border = t >= tIn ? "1px solid #333" : ""; });
      });
      // bordure extérieure épaisse et titre fusionné (calques posés sur la grille)
      const box = (k1, k2) => { const a = X.cell(k1), b = X.cell(k2); return { left: a.offsetLeft + "px", top: a.offsetTop + "px", width: b.offsetLeft + b.offsetWidth - a.offsetLeft + "px", height: b.offsetTop + b.offsetHeight - a.offsetTop + "px" }; };
      const outer = $("div", "abs", X.grid, { border: "3px solid #111", boxSizing: "border-box", pointerEvents: "none" });
      const merged = $("div", "abs", X.grid, { background: "#fff", border: "1px solid #e2e2e2", boxSizing: "border-box", display: "flex", alignItems: "center", justifyContent: "center", fontWeight: "700", fontSize: "18px", fontFamily: "Calibri, Carlito, Arial, sans-serif" });
      merged.textContent = "Ventes de la semaine";
      E.track(t => { if (t >= t2 && !outer._p) { outer._p = 1; Object.assign(outer.style, box("A2", "C5")); Object.assign(merged.style, box("A1", "C1")); } });
      E.show(outer, tOut, 1e9, 0.15); E.show(merged, tM, 1e9, 0.2);
      // la hauteur de la ligne 2 change à t2 : on pose les calques une fois la ligne agrandie
      hdr.forEach(c => { c.style.height = "44px"; });
      Object.assign(outer.style, box("A2", "C5")); Object.assign(merged.style, box("A1", "C1"));
      const at2 = { A2: X.at("A2"), C5: X.at("C5"), B7: X.at("B7"), C3: X.at("C3") };
      hdr.forEach(c => { c.style.height = ""; });
      // boutons qui s'allument
      [[bG, tBold], [bI, tIt], [bC, tH], [bV, tVv], [bF, tM]].forEach(([b, a]) => E.cls(b, "on", a - 0.1, a + 0.5));
      E.track(t => { const n = t >= tD && t < S(39, 0) ? "Monétaire" : t >= tDate ? "Date" : "Standard"; if (nCombo.textContent !== n) nCombo.textContent = n; });
      // ---------------- case active et plages
      X.selectAt([[0, "E1"], [S(5, 0), "A1"], [S(7, 0.2), "A2"], [S(8, 0.2), "A1"], [S(13, 0.5), "C1"], [S(15, 0.2), "C2"], [t2, "A1"], [S(22, 0.15), "A2"], [S(26, 0.1), "A2"], [S(30, 0.1), "A2"], [S(34, 0.2), "A1"], [S(38, 0.05), "C3"], [S(39, 0.05), "B7"]]);
      X.range("E1", "E3", S(4, 0.45), S(4, 1) + 0.3, 0.3);
      X.range("A1", "A2", S(8, 0.3), S(10, 0.15));
      X.range("A1", "A10", S(10, 0.15), S(12, 1), dA[1] - dA[0]);
      X.range("C2", "C5", S(16, 0.3), S(18, 1), dC[1] - dC[0]);
      hdr.forEach(c => { c.style.height = "44px"; });
      X.range("A2", "C2", S(22, 0.2), S(22, 1) + 0.3, 0.2);
      X.range("A2", "C5", S(26, 0.15), S(26, 1) + 0.3, 0.25);
      X.range("A2", "C2", S(30, 0.15), S(30, 1) + 0.3, 0.2);
      X.range("A1", "C1", S(34, 0.3), S(34, 0.75), 0.25);
      X.range("C3", "C5", S(38, 0.45), S(38, 1) + 0.2, 0.2);
      hdr.forEach(c => { c.style.height = ""; });
      // repère sur la poignée
      const ring = $("div", "abs", X.grid, { width: "34px", height: "34px", border: "3px solid #d9822b", borderRadius: "50%", pointerEvents: "none" });
      const e1 = X.cell("E1"); Object.assign(ring.style, { left: e1.offsetLeft + e1.offsetWidth - 17 + "px", top: e1.offsetTop + e1.offsetHeight - 17 + "px" });
      E.show(ring, S(1, 0.4), S(2, 1), 0.2);
      // ---------------- curseur
      const corner = (k, k2) => () => { const c = X.cell(k), p = X.at(k); return [p[0] + c.offsetWidth / 2 - 2, p[1] + (k2 || 0) + c.offsetHeight / 2 - 2]; };
      const mid = k => () => X.at(k);
      const L = [];
      const add = b => (L.push(b), b);
      add({ s: 1, f: 0.3, go: corner("E1"), clicks: 0, cam: [700, 300, 2.2] });
      add({ s: 4, f: 0.3, go: corner("E1"), clicks: 0, cam: [700, 330, 1.9] });
      add({ s: 4, f: 0.5, go: corner("E3"), clicks: 0, dur: 0.35 });
      add({ s: 6, f: 0.2, go: mid("A1"), cam: [300, 330, 1.8] });
      add({ s: 7, f: 0.2, go: mid("A2") });
      add({ s: 8, f: 0.2, go: mid("A1"), dur: 0.5 });
      add({ s: 8, f: 0.6, go: mid("A2"), clicks: 0, dur: 0.4 });
      add({ s: 9, f: 0.4, go: corner("A2"), clicks: 0, cam: [300, 400, 1.6] });
      add({ s: 10, f: 0.15, go: corner("A10"), clicks: 0, dur: dA[1] - dA[0] });
      add({ s: 14, f: 0.2, go: mid("C1"), cam: [500, 330, 1.8] });
      add({ s: 15, f: 0.15, go: mid("C2") });
      add({ s: 16, f: 0.15, go: corner("C2"), clicks: 0 });
      add({ s: 16, f: 0.3, go: corner("C5"), clicks: 0, dur: dC[1] - dC[0] });
      add({ s: 18, f: 0.2, go: [1100, 600], clicks: 0 });
      add({ s: 22, f: 0.1, go: () => at2.A2, cam: [520, 300, 1.25] });
      add({ s: 22, f: 0.35, go: () => bG, clicks: 1, dur: 0.4 });
      add({ s: 22, f: 0.55, go: () => bI, dur: 0.3 });
      add({ s: 22, f: 0.68, go: () => bFill, menu: { items: [`<div style="display:grid;grid-template-columns:repeat(6,26px);gap:4px;padding:4px">${["#fff", "#ddebf7", "#e2efda", "#fff2cc", "#fce4d6", "#ededed", "#9bc2e6", "#a9d08e", "#ffd966", "#f4b084", "#c9c9c9", "#5b9bd5"].map(c => `<i style="display:block;width:26px;height:22px;border:1px solid #bbb;background:${c}"></i>`).join("")}</div>`, "Aucun remplissage"], w: 220 }, until: 22, uf: 0.92, run: (t, a, b) => { const sw = b._menu.querySelectorAll("i")[1]; E.cls(sw, "hl", S(22, 0.82), S(22, 0.92)); sw.style.outline = "3px solid #d9822b"; } });
      add({ s: 26, f: 0.3, go: () => bBrd, menu: { items: ["Bordure inférieure", "Bordure supérieure", "-", "Aucune bordure", "Toutes les bordures", "Bordures extérieures", "Bordure épaisse en encadré"], hl: 4, hlAt: 26, hlF: 0.5, pick: true, w: 300 }, until: 26, uf: 0.58, cam: [520, 300, 1.25] });
      add({ s: 26, f: 0.66, go: () => bBrd, menu: { items: ["Bordure inférieure", "Bordure supérieure", "-", "Aucune bordure", "Toutes les bordures", "Bordures extérieures", "Bordure épaisse en encadré"], hl: 6, hlAt: 26, hlF: 0.82, pick: true, w: 300 }, until: 26, uf: 0.88 });
      add({ s: 30, f: 0.1, go: () => at2.A2 });
      add({ s: 30, f: 0.45, go: () => bC, dur: 0.5 });
      add({ s: 30, f: 0.72, go: () => bV, dur: 0.4 });
      add({ s: 34, f: 0.25, go: mid("A1"), clicks: 0 });
      add({ s: 34, f: 0.4, go: mid("C1"), clicks: 0, dur: 0.4 });
      add({ s: 34, f: 0.62, go: () => bF, dur: 0.5 });
      add({ s: 38, f: 0.05, go: () => at2.C3 });
      add({ s: 38, f: 0.5, go: () => nCombo, menu: { items: ["Standard", "Nombre", "Monétaire · 19 000 FCFA", "Comptabilité", "Date courte", "Date longue", "Pourcentage"], hl: 2, hlAt: 38, hlF: 0.72, pick: true, w: 280 }, until: 38, uf: 0.8 });
      add({ s: 39, f: 0.02, go: () => at2.B7 });
      add({ s: 39, f: 0.25, go: () => at2.B7, clicks: 0, menu: { items: ["Couper", "Copier", "Coller", "-", "Insérer…", "Supprimer…", "-", "Format de cellule…"], hl: 7, hlAt: 39, hlF: 0.36, pick: true, w: 260 }, until: 39, uf: 0.4 });
      const dF = add({ s: 39, f: 0.42, dialog: { title: "Format de cellule", x: 560, y: 160, w: 600, okAt: 39, okF: 0.85, html: `<div class="dtabs"><span class="dtab on">Nombre</span><span class="dtab">Alignement</span><span class="dtab">Police</span><span class="dtab">Bordure</span><span class="dtab">Remplissage</span></div><div style="display:flex;gap:16px"><div style="width:170px">Catégorie :<div class="lst">${["Standard", "Nombre", "Monétaire", "Comptabilité", "Date", "Heure"].map(n => `<div${n === "Date" ? ' class="on"' : ""}>${n}</div>`).join("")}</div></div><div style="flex:1">Exemple : <b>mercredi 4 décembre 2024</b><div style="margin-top:6px">Type :</div><div class="lst">${["04/12/2024", "4 déc. 2024", "mercredi 4 décembre 2024", "4 décembre 2024", "déc-24"].map((n, i) => `<div class="ty${i}">${n}</div>`).join("")}</div></div></div>` }, until: 39, uf: 0.88, cam: [800, 420, 1.2], run: (t, a, b) => E.cls(b._dialog.querySelector(".ty2"), "on", S(39, 0.62), 1e9) });
      add({ s: 39, f: 0.62, go: () => dF._dialog.querySelector(".ty2"), dur: 0.4 });
      SC.beats(E, X, L, { last: 39 });
      // ---------------- cartes
      const pos = { left: "auto", right: "40px", top: "60px", width: "470px" };
      E.card(`La poignée de recopie<small>Le petit carré en bas à droite de la cellule sélectionnée.</small>`, S(1, 0.4), S(2, 1) + 0.2, pos);
      E.card(`lundi → mardi, mercredi…<small>Faites glisser la poignée : Excel remplit la suite.</small>`, S(3, 0), S(4, 1) + 0.3, pos);
      E.card(`Série de 1 à 10<small>Sélectionnez 1 et 2, puis glissez la poignée jusqu’à la ligne 10.</small>`, S(11, 0), S(12, 1) + 0.3, pos);
      E.card(`=C1*2 recopiée<small>Chaque cellule double la précédente : 4, 8, 16, 32.</small>`, S(17, 0), S(18, 1) + 0.3, pos);
      E.card(`Accueil › Police<small>Gras (Ctrl + B), Italique, Couleur de remplissage.</small>`, S(20, 0.3), S(22, 1) + 0.3, pos);
      E.card(`Accueil › Bordures<small>Toutes les bordures, puis bordure épaisse en encadré.</small>`, S(24, 0), S(26, 1) + 0.3, pos);
      E.card(`Accueil › Alignement<small>Centrer à l’horizontale et à la verticale.</small>`, S(28, 0), S(30, 1) + 0.3, pos);
      E.card(`Fusionner et centrer<small>A1 à C1 deviennent une seule cellule : le titre est centré.</small>`, S(32, 0), S(34, 1) + 0.3, pos);
      E.card(`Format Monétaire<small>19000 s’affiche 19 000 FCFA.</small>`, S(36, 0.3), S(38, 1) + 0.2, pos);
      E.card(`Format de cellule › Date<small>04/12/2024 devient mercredi 4 décembre 2024.</small>`, S(39, 0.9), 999, { left: "40px", right: "auto", top: "640px", width: "470px" });
    }
  });
})();
