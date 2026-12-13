/* Leçon animée « Formules et fonctions dans Excel » (code-barres 1015, vidéo formuleexcel). */
(function () {
  const T = window.T["1015"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Formules et fonctions"], [1, "Construire une formule"], [11, "Addition simple"], [16, "Pourcentage"], [25, "SOMME"], [35, "MIN"], [46, "MAX"], [56, "SI"], [73, "Conseils"], [80, "Afficher les formules"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {}); d.led.classList.add("on");
      const X = SC.excel(E, d.screen, 1076, 605, "Calculs");
      const t2 = S(25, 0), tShow = S(81, 0.6);
      // ---------------- contenu des cellules : valeurs et formules dans le temps
      const V = []; // [case, texte, début, fin, durée de frappe]
      const F = {}; // formules actives : case -> [[formule, début, fin]]
      const v = (k, txt, a, b, typ) => V.push([k, txt, a, b == null ? 1e9 : b, typ || 0]);
      /** formule tapée de a à a+typ, valeur affichée à partir de tv (jusqu'à fin). */
      const f = (k, fo, val, a, typ, tv, end, refs) => {
        v(k, fo, a, tv, typ); v(k, val, tv, end);
        (F[k] = F[k] || []).push([fo, a, end == null ? 1e9 : end]);
        if (refs) refs.forEach((r, i) => R.push([r, a, tv, ["#2f6fdc", "#c0392b", "#7a3fb0"][i % 3]]));
      };
      const R = []; // cases citées pendant la frappe (cadres de couleur)
      // Feuille 1 : construire une formule, addition, pourcentage
      v("B1", "=", S(3, 0.3), S(5, 0.9));
      v("A1", "10", S(12, 0.35), t2, 0.2); v("A2", "20", S(12, 0.7), t2, 0.2);
      f("B1", "=A1+A2", "30", S(14, 0.05), 0.9, S(15, 0.1), t2, ["A1", "A2"]);
      v("C1", "200", S(17, 0.4), t2, 0.25); v("C2", "15%", S(17, 0.85), t2, 0.25);
      v("E1", "Remise", S(18, 0.2), t2); v("E2", "Prix après remise", S(22, 0.2), t2);
      f("D1", "=C1*C2", "30", S(19, 0.05), 0.9, S(20, 0.1), t2, ["C1", "C2"]);
      f("D2", "=C1-C1*C2", "170", S(23, 0.05), 1.3, S(24, 0.1), t2, ["C1", "C1", "C2"]);
      // Feuille 2 : fonctions
      [10, 20, 30, 40, 50].forEach((n, i) => v("A" + (i + 1), String(n), S(32, 0.15 + i * 0.15), S(76, 0.3)));
      v("A1", "60", S(76, 0.3));[20, 30, 40, 50].forEach((n, i) => v("A" + (i + 2), String(n), S(76, 0.3)));
      f("A8", "=SOMME(A1:A5)", "150", S(33, 0.05), 1.0, S(34, 0.1), S(76, 0.45), ["A1:A5"]);
      v("A8", "200", S(76, 0.45)); (F.A8 = F.A8 || []).push(["=SOMME(A1:A5)", S(76, 0.45), 1e9]);
      [15, 18, 12, 20, 16].forEach((n, i) => v("B" + (i + 1), String(n), S(43, 0.05 + i * 0.18)));
      f("B8", "=MIN(B1:B5)", "12", S(44, 0.05), 0.9, S(45, 0.1), null, ["B1:B5"]);
      [650, 820, 1000, 740, 910, 560].forEach((n, i) => v("C" + (i + 1), String(n), S(53, 0.1 + i * 0.14)));
      f("C8", "=MAX(C1:C6)", "1000", S(54, 0.05), 0.9, S(55, 0.1), null, ["C1:C6"]);
      v("D1", "15", S(64, 0.4), S(70, 0.3), 0.2); v("D1", "8", S(70, 0.3), null, 0.2);
      f("E1", '=SI(D1>=10;"Réussi";"Échoué")', "Réussi", S(65, 0.05), 1.8, S(68, 0.6), S(70, 0.4), ["D1"]);
      v("E1", "Échoué", S(70, 0.4)); (F.E1 = F.E1 || []).push(['=SI(D1>=10;"Réussi";"Échoué")', S(70, 0.4), 1e9]);
      f("E3", "=(A1+A2)*A3", "2400", S(79, 0.05), 1.2, S(79, 0.75), null, ["A1", "A2", "A3"]);
      v("A7", "", 0);
      // libellés des résultats
      [["A", "Somme"], ["B", "Min"], ["C", "Max"]].forEach(([c, n], i) => v(c + "7", n, [S(33, 0), S(44, 0), S(54, 0)][i]));
      v("D7", "Note", S(64, 0.2)); v("E7", "Résultat", S(65, 0));
      const keys = [...new Set(V.map(x => x[0]))];
      const fAt = (k, t) => { let r = null; (F[k] || []).forEach(([fo, a, b]) => { if (t >= a && t < b) r = fo; }); return r; };
      E.track(t => {
        keys.forEach(k => {
          let txt = "";
          V.forEach(([kk, x, a, b, ty]) => { if (kk === k && t >= a && t < b) { const n = ty && t < a + ty ? Math.round(x.length * (t - a) / ty) : x.length; txt = x.slice(0, n); } });
          const fo = fAt(k, t); if (t >= tShow && fo && txt && txt[0] !== "=") txt = fo;
          const c = X.cell(k); if (c._v !== txt) { c._v = txt; c.textContent = txt; c.classList.toggle("num", /^-?\d[\d %]*$/.test(txt)); c.style.overflow = txt[0] === "=" || txt.length > 12 ? "visible" : ""; c.style.position = "relative"; c.style.zIndex = txt[0] === "=" ? 2 : ""; }
        });
      });
      // cadres de couleur sur les cases citées
      const cellBox = r => { const [a, b] = r.split(":"); const c1 = X.cell(a), c2 = X.cell(b || a); return { left: c1.offsetLeft + "px", top: c1.offsetTop + "px", width: c2.offsetLeft + c2.offsetWidth - c1.offsetLeft + "px", height: c2.offsetTop + c2.offsetHeight - c1.offsetTop + "px" }; };
      R.forEach(([r, a, b, col]) => { const m = $("div", "abs", X.grid, Object.assign({ border: `2px solid ${col}`, background: col + "14", pointerEvents: "none", zIndex: 3 }, cellBox(r))); E.show(m, a + 0.15, b, 0.1); });
      // case active, barre de formule
      const SEL = [[0, "B1"], [S(12, 0.25), "A1"], [S(12, 0.6), "A2"], [S(13, 0.2), "B1"], [S(17, 0.3), "C1"], [S(17, 0.75), "C2"], [S(19, 0), "D1"], [S(23, 0), "D2"],
        [t2, "A1"], [S(33, 0), "A8"], [S(43, 0), "B1"], [S(44, 0), "B8"], [S(53, 0), "C1"], [S(54, 0), "C8"], [S(64, 0.3), "D1"], [S(65, 0), "E1"], [S(70, 0.2), "D1"], [S(76, 0.2), "A1"], [S(79, 0), "E3"]];
      X.selectAt(SEL);
      E.track(t => {
        let k = SEL[0][1]; for (const [a, kk] of SEL) if (t >= a) k = kk;
        const fo = fAt(k, t); const val = X.cell(k)._v || "";
        const s = fo && val && (val[0] !== "=") ? fo : val;
        if (X.fx.textContent !== s) X.fx.textContent = s;
      });
      // feuilles
      const sh = X.root.querySelector(".sheets");
      E.track(t => { const n = t >= t2 ? 2 : 1; if (sh._n !== n) { sh._n = n; sh.innerHTML = `<span${n === 1 ? ' class="on"' : ""}>Calculs</span><span${n === 2 ? ' class="on"' : ""}>Fonctions</span><span style="color:#888">+</span>`; } });
      // recalcul visible (références)
      const flash = $("div", "abs", X.grid, Object.assign({ border: "4px solid #d9822b", borderRadius: "4px", pointerEvents: "none", zIndex: 4 }, cellBox("A8")));
      E.show(flash, S(76, 0.45), S(76, 1) + 0.4, 0.15);
      // ---------------- opérateurs et syntaxes
      const ops = $("div", "abs", X.layer, { left: "560px", top: "330px", display: "flex", gap: "26px", zIndex: 20 });
      [["+", "Addition"], ["−", "Soustraction"], ["*", "Multiplication"], ["/", "Division"]].forEach(([o, n], i) => {
        const b = $("div", "", ops, { width: "150px", height: "150px", background: "#fff", borderRadius: "16px", boxShadow: "0 6px 20px rgba(0,0,0,.2)", textAlign: "center", fontSize: "17px", color: "#333", paddingTop: "14px" });
        b.innerHTML = `<div style="font-size:70px;line-height:84px;color:#107c41;font-weight:700">${o}</div>${n}`;
        E.track(t => { const on = t >= S(7 + i, 0) && t < S(7 + i, 1) + 0.3; b.style.transform = on ? "scale(1.12)" : ""; b.style.boxShadow = on ? "0 0 0 4px #d9822b, 0 6px 20px rgba(0,0,0,.2)" : "0 6px 20px rgba(0,0,0,.2)"; });
      });
      E.show(ops, S(6, 0.1), S(10, 1) + 0.4, 0.3);
      const syn = (html, a, b) => { const e = $("div", "abs", X.layer, { left: "760px", top: "560px", background: "#fff", border: "2px solid #107c41", borderRadius: "12px", padding: "16px 24px", fontSize: "26px", fontFamily: "Consolas, monospace", boxShadow: "0 6px 20px rgba(0,0,0,.18)", zIndex: 20 }); e.innerHTML = html; E.show(e, a, b, 0.25); };
      syn(`=SOMME(<i style="color:#2f6fdc">valeur1</i>; <i style="color:#c0392b">valeur2</i>; …)`, S(29, 0.2), S(31, 1));
      syn(`=MIN(<i style="color:#2f6fdc">valeur1</i>; <i style="color:#c0392b">valeur2</i>; …)`, S(39, 0.2), S(41, 1));
      syn(`=MAX(<i style="color:#2f6fdc">valeur1</i>; <i style="color:#c0392b">valeur2</i>; …)`, S(50, 0.2), S(52, 1));
      syn(`=SI(<i style="color:#2f6fdc">test logique</i>; <i style="color:#1e7a3c">valeur si vrai</i>; <i style="color:#c0392b">valeur si faux</i>)`, S(60, 0.2), S(63, 1));
      syn(`=(A1+A2)*A3<div style="font-family:Segoe UI,sans-serif;font-size:17px;margin-top:6px">D’abord A1 + A2, puis × A3</div>`, S(78, 0.1), S(79, 1) + 0.3);
      // ---------------- étapes du curseur
      const L = [];
      const add = b => (L.push(b), b);
      const at = k => () => X.at(k);
      add({ s: 2, f: 0.2, go: at("B1"), cam: [450, 380, 1.6] });
      add({ s: 3, f: 0.1, keys: ["Signe égal", "="] });
      add({ s: 6, f: 0.05, go: [1100, 700], clicks: 0, cam: [900, 450, 1.1] });
      add({ s: 12, f: 0.25, go: at("A1"), cam: [450, 380, 1.6] });
      add({ s: 12, f: 0.6, go: at("A2") });
      add({ s: 13, f: 0.2, go: at("B1") });
      add({ s: 14, f: 0.0, keys: ["Formule", "=", "A1", "+", "A2", "Entrée"] });
      add({ s: 17, f: 0.3, go: at("C1"), cam: [600, 380, 1.5] });
      add({ s: 17, f: 0.75, go: at("C2") });
      add({ s: 19, f: 0.0, go: at("D1") });
      add({ s: 23, f: 0.0, go: at("D2") });
      add({ s: 25, f: 0.2, go: [1100, 700], clicks: 0, cam: [800, 450, 1.0] });
      add({ s: 32, f: 0.1, go: at("A1"), cam: [450, 420, 1.45] });
      add({ s: 33, f: 0.0, go: at("A8") });
      add({ s: 43, f: 0.0, go: at("B1") });
      add({ s: 44, f: 0.0, go: at("B8") });
      add({ s: 53, f: 0.05, go: at("C1") });
      add({ s: 54, f: 0.0, go: at("C8") });
      add({ s: 64, f: 0.3, go: at("D1"), cam: [650, 400, 1.35] });
      add({ s: 65, f: 0.0, go: at("E1") });
      add({ s: 70, f: 0.2, go: at("D1") });
      add({ s: 76, f: 0.2, go: at("A1"), cam: [450, 420, 1.45] });
      add({ s: 79, f: 0.0, go: at("E3"), cam: [650, 400, 1.35] });
      add({ s: 81, f: 0.4, keys: ["Afficher les formules", "Ctrl", "`"], go: [1100, 700], clicks: 0, cam: [650, 420, 1.3] });
      SC.beats(E, X, L, { last: 82 });
      // ---------------- cartes
      const pos = { left: "auto", right: "40px", top: "60px", width: "470px" };
      const C = (h, a, af, b, bf) => E.card(h, S(a, af), S(b, bf), pos);
      C(`Construire une formule<small>Cliquez sur la cellule du résultat, puis tapez = .</small>`, 1, 0.2, 5, 1);
      C(`=A1+A2<small>10 + 20 = 30</small>`, 14, 0.3, 15, 1);
      C(`Montant de la remise<small>=C1*C2 → 200 × 15 % = 30</small>`, 19, 0.3, 21, 1);
      C(`Prix après remise<small>=C1-C1*C2 → 200 − 30 = 170</small>`, 22, 0.3, 24, 1);
      C(`SOMME<small>Additionne une plage : =SOMME(A1:A5) → 150</small>`, 25, 0.2, 28, 1);
      C(`=SOMME(A1:A5)<small>10 + 20 + 30 + 40 + 50 = 150</small>`, 33, 0.3, 34, 1);
      C(`MIN<small>La plus petite valeur d’une plage.</small>`, 35, 0.1, 38, 1);
      C(`=MIN(B1:B5)<small>Notes 15, 18, 12, 20, 16 → 12</small>`, 44, 0.3, 45, 1);
      C(`MAX<small>La plus grande valeur d’une plage.</small>`, 46, 0.1, 49, 1);
      C(`=MAX(C1:C6)<small>Ventes du mois → 1000</small>`, 54, 0.3, 55, 1);
      C(`SI<small>Teste une condition : VRAI ou FAUX.</small>`, 56, 0.1, 59, 1);
      C(`Note ≥ 10 ?<small>D1 = 15 → « Réussi »</small>`, 66, 0.1, 69, 1);
      C(`Note ≥ 10 ?<small>D1 = 8 → « Échoué »</small>`, 70, 0.4, 72, 1);
      C(`Références de cellules<small>A1 passe de 10 à 60 : la SOMME devient 200 toute seule.</small>`, 73, 0.1, 76, 1);
      C(`Utilisez des parenthèses<small>Pour choisir l’ordre des calculs.</small>`, 77, 0.1, 79, 1);
      E.card(`Ctrl + \` (accent grave)<small>Affiche les formules dans les cellules pour vérifier vos calculs.</small>`, S(81, 0.6), 999, pos);
    }
  });
})();
