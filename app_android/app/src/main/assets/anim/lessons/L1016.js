/* Leçon animée « Tableau croisé dynamique » (code-barres 1016, vidéo croiseexcel). */
(function () {
  const T = window.T["1016"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Tableau croisé dynamique"], [1, "Préparer les données"], [6, "Insérer"], [13, "Placer les champs"], [22, "Analyser"], [25, "Personnaliser"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {}); d.led.classList.add("on");
      const X = SC.excel(E, d.screen, 1076, 605, "Ventes 2026");
      const HEAD = ["Nom", "Région", "Produit", "Vente", "Date"];
      const ROWS = [["Awa", "Niamey", "Riz", 120000, "03/01/2026"], ["Ali", "Maradi", "Mil", 80000, "05/01/2026"], ["Fati", "Zinder", "Huile", 45000, "08/01/2026"], ["Moussa", "Niamey", "Mil", 60000, "12/01/2026"],
        ["Hadiza", "Maradi", "Riz", 95000, "02/02/2026"], ["Issa", "Zinder", "Riz", 70000, "06/02/2026"], ["Zara", "Niamey", "Huile", 30000, "10/02/2026"], ["Omar", "Maradi", "Huile", 50000, "14/02/2026"]];
      const C = "ABCDE", fmt = n => Math.round(n).toLocaleString("fr-FR").replace(/\s/g, " ");
      // ---------------- données (feuille 1)
      const cells = [];
      for (let r = 0; r <= ROWS.length; r++) for (let c = 0; c < 5; c++) cells.push([r, c, X.cell(C[c] + (r + 1))]);
      const tFill = [S(1, 0.1), S(1, 0.9)];
      E.track(t => {
        const n = Math.floor(Math.max(0, Math.min(1, (t - tFill[0]) / (tFill[1] - tFill[0]))) * cells.length);
        cells.forEach(([r, c, td], i) => {
          const v = i < n ? (r === 0 ? HEAD[c] : c === 3 ? fmt(ROWS[r - 1][c]) : ROWS[r - 1][c]) : "";
          if (td._v !== v) { td.textContent = v; td._v = v; }
          td.classList.toggle("num", r > 0 && c === 3); td.classList.toggle("hd", r === 0);
          td.style.background = r === 0 && t >= S(2, 0.1) && t < S(2, 1) + 0.3 ? "#fff2cc" : "";
          td.style.boxShadow = r === 0 && t >= S(5, 0.05) && t < S(5, 1) && Math.floor((t - S(5, 0.05)) / ((S(5, 1) - S(5, 0.05)) / 5)) === c ? "inset 0 0 0 3px #d9822b" : "";
        });
      });
      X.selectAt([[0, "A1"]]);
      X.range("A1", "E9", S(6, 0.2), S(12, 0.9), S(6, 0.85) - S(6, 0.2));
      // ---------------- onglet contextuel « Analyse du tableau croisé dynamique »
      const tPv = S(12, 0.92);
      const tab = $("span", "ctx", X.tabs.Accueil.parentNode); tab.textContent = "Analyse du tableau croisé dynamique";
      E.only(tab, tPv, 1e9);
      X.tabs.Analyse = tab;
      const rb = X.rb.Analyse = $("div", "rb", X.rb.Accueil.parentNode);
      rb.innerHTML = `<div class="grp"><div class="gc"><div style="font-size:13px;line-height:1.6">Nom :<br><span class="combo" style="width:160px;display:block">TCD1</span></div></div><div class="gl">Tableau croisé dynamique</div></div>
        <div class="grp"><div class="gc"><div style="font-size:13px;line-height:1.6">Champ actif :<br><span class="combo" style="width:160px;display:block">Somme de Vente</span></div><span class="b big"><i style="background:#5a6b80">&#9881;</i>Paramètres de champs</span></div><div class="gl">Champ actif</div></div>
        <div class="grp"><div class="gc"><span class="b big"><i style="background:#5a6b80">&#9660;</i>Insérer un segment</span></div><div class="gl">Filtrer</div></div>
        <div class="grp"><div class="gc"><span class="b big act"><i style="background:#107c41">&#10227;</i>Actualiser</span><span class="b big"><i style="background:#5a6b80">&#9636;</i>Changer la source</span></div><div class="gl">Données</div></div>`;
      // ---------------- feuille 2 : tableau croisé + volet des champs
      const pv = $("div", "abs", X.root, { left: "0", right: "380px", top: "230px", bottom: "54px", background: "#fff", zIndex: 6, padding: "30px 40px", fontFamily: "Calibri, Carlito, Arial, sans-serif", fontSize: "19px" });
      E.only(pv, tPv, 1e9);
      const sheets = X.root.querySelector(".sheets");
      E.track(t => { const v = t >= tPv ? `<span>Feuil1</span><span class="on">Feuil2</span><span style="color:#888">+</span>` : `<span class="on">Feuil1</span><span style="color:#888">+</span>`; if (sheets._h !== v) { sheets.innerHTML = v; sheets._h = v; } });
      const pane = $("div", "pane", X.root, { width: "380px" });
      E.only(pane, tPv, 1e9);
      const FIELDS = ["Nom", "Région", "Produit", "Vente", "Date"];
      pane.innerHTML = `<h4>Champs de tableau croisé dynamique</h4><div style="color:#555;margin-bottom:8px">Choisissez les champs à inclure dans le rapport :</div>
        ${FIELDS.map((f, i) => `<div style="margin:4px 0"><span class="chk f${i}"><i></i><span class="fn">${f}</span></span></div>`).join("")}
        <div style="color:#555;margin:14px 0 8px">Faites glisser les champs dans les zones voulues :</div>
        <div style="display:grid;grid-template-columns:1fr 1fr;gap:10px">${["&#9660; Filtres", "&#9776; Colonnes", "&#9776; Lignes", "&Sigma; Valeurs"].map((z, i) => `<div><div style="font-size:14px;margin-bottom:4px">${z}</div><div class="z z${i}" style="height:84px;border:1px solid #c8c8c8;padding:6px;background:#fafafa"></div></div>`).join("")}</div>`;
      const fld = i => pane.querySelector(".f" + i + " .fn"), zone = i => pane.querySelector(".z" + i);
      const chip = (z, txt) => { const c = $("div", "", zone(z), { background: "#fff", border: "1px solid #b9b9b9", padding: "5px 8px", fontSize: "14px", borderRadius: "3px" }); c.textContent = txt; return c; };
      const tRow = S(16, 0.65), tCol = S(18, 0.65), tVal = S(20, 0.65), tFz = S(26, 0.32), tFilt = S(26, 0.8), tAvg = S(27, 0.72);
      const cRow = chip(2, "Région ▾"), cCol = chip(1, "Produit ▾"), cVal = chip(3, "Somme de Vente ▾"), cDate = chip(0, "Date ▾");
      E.show(cRow, tRow, 1e9, 0.15); E.show(cCol, tCol, 1e9, 0.15); E.show(cVal, tVal, 1e9, 0.15); E.show(cDate, tFz, 1e9, 0.15);
      E.track(t => { const v = t >= tAvg ? "Moyenne de Vente ▾" : "Somme de Vente ▾"; if (cVal.textContent !== v) cVal.textContent = v; });
      [[1, tRow], [2, tCol], [3, tVal], [4, tFz]].forEach(([i, a]) => E.cls(pane.querySelector(".f" + i), "on", a, 1e9));
      // tableau croisé selon le temps
      const REG = ["Maradi", "Niamey", "Zinder"], PRO = ["Huile", "Mil", "Riz"];
      const th = "padding:5px 12px;border-bottom:1px solid #9bc2e6;text-align:left;background:#ddebf7;font-weight:700";
      const td = "padding:5px 12px;text-align:right;border-bottom:1px solid #eee";
      E.track(t => {
        let h;
        if (t < tRow) h = `<div style="width:560px;height:330px;border:2px dashed #b9b9b9;display:flex;align-items:center;justify-content:center;text-align:center;color:#555;font-size:20px;padding:30px">Tableau croisé dynamique 1<br><br>Pour créer un rapport, choisissez des champs dans la liste des champs.</div>`;
        else {
          const jan = t >= tFilt, avg = t >= tAvg, cols = t >= tCol ? PRO : null, val = t >= tVal;
          const rows = ROWS.filter(r => !jan || r[4].slice(3, 5) === "01");
          const agg = (reg, pro) => { const v = rows.filter(r => (!reg || r[1] === reg) && (!pro || r[2] === pro)).map(r => r[3]); return v.length ? fmt(avg ? v.reduce((a, b) => a + b, 0) / v.length : v.reduce((a, b) => a + b, 0)) : ""; };
          const name = avg ? "Moyenne de Vente" : "Somme de Vente";
          const filt = t >= tFz ? `<div style="margin-bottom:16px;font-size:18px"><b>Date</b> <span class="fdd" style="display:inline-block;border:1px solid #b9b9b9;padding:2px 10px;min-width:120px">${jan ? "janv." : "(Tous)"} ▾</span></div>` : "";
          let tb = `<table style="border-collapse:collapse;font-size:19px">`;
          if (cols) tb += `<tr><th style="${th}">${val ? name : ""}</th><th colspan="4" style="${th}">Étiquettes de colonnes ▾</th></tr><tr><th style="${th}">Étiquettes de lignes ▾</th>${cols.map(p => `<th style="${th};text-align:right">${p}</th>`).join("")}<th style="${th};text-align:right">Total général</th></tr>`;
          else tb += `<tr><th style="${th}">Étiquettes de lignes ▾</th>${val ? `<th style="${th}">${name}</th>` : ""}</tr>`;
          const line = (lab, reg, bold) => `<tr style="${bold ? "font-weight:700;border-top:2px solid #9bc2e6" : ""}"><td style="${td};text-align:left">${lab}</td>${cols ? cols.map(p => `<td style="${td}" data-c="${reg}-${p}">${val ? agg(reg, p) : ""}</td>`).join("") : ""}${val || cols ? `<td style="${td}">${val ? agg(reg, null) : ""}</td>` : ""}</tr>`;
          tb += REG.map(r => line(r, r)).join("") + line("Total général", null, true) + "</table>";
          h = filt + tb;
        }
        if (pv._h !== h) { pv.innerHTML = h; pv._h = h; }
      });
      // repère sur une case (Maradi / Riz)
      const mark = $("div", "abs", X.root, { border: "3px solid #d9822b", borderRadius: "4px", zIndex: 7, display: "none" });
      E.track(t => { const on = t >= S(24, 0.45) && t < S(24, 1); const c = on && pv.querySelector('td[data-c="Maradi-Riz"]'); mark.style.display = c ? "block" : "none"; if (!c) return; const [x, y] = SC.corner(c, X.root); Object.assign(mark.style, { left: x - 4 + "px", top: y - 3 + "px", width: c.offsetWidth + 8 + "px", height: c.offsetHeight + 6 + "px" }); });
      X.root.insertBefore(pv, X.layer); X.root.insertBefore(pane, X.layer);
      // ---------------- boîtes de dialogue
      const dlgTCD = `<div style="font-weight:600;margin-bottom:6px">Choisissez les données à analyser</div><div class="rad on"><i></i>Sélectionner un tableau ou une plage</div>
        <div style="margin:6px 0 12px 24px">Tableau/Plage : <span class="fld plg" style="min-width:220px">Feuil1!$A$1:$E$9</span></div>
        <div style="font-weight:600;margin-bottom:6px">Choisissez l’emplacement de votre rapport</div><div class="rad r1 on"><i></i>Nouvelle feuille de calcul</div><div class="rad r2"><i></i>Feuille de calcul existante</div>`;
      const L = [
        { s: 1, f: 0.2, cam: [500, 400, 1.6] },
        { s: 6, f: 0.2, go: () => X.cell("A1"), clicks: 0, cam: [520, 420, 1.5] },
        { s: 6, f: 0.85, go: () => X.cell("E9"), clicks: 0, dur: 0.9 },
        { s: 7, f: 0.3, tab: "Insertion", go: "Tableau croisé dynamique", cam: [300, 200, 1.9] },
        { s: 8, f: 0.1, dialog: { title: "Créer un tableau croisé dynamique", x: 520, y: 260, w: 560, html: dlgTCD, okAt: 12, okF: 0.85 }, until: 12, uf: 0.92, cam: [800, 420, 1.5],
          run: (t, app, b) => { const D = b._dialog; E.track(tt => { D.querySelector(".plg").style.boxShadow = tt >= S(9, 0.1) && tt < S(10, 1) ? "0 0 0 3px #d9822b" : ""; }); E.track(tt => { const r1 = D.querySelector(".r1"), r2 = D.querySelector(".r2"); const hl = tt >= S(12, 0.1) && tt < S(12, 0.8); r1.style.background = hl ? "#fff2cc" : ""; r2.style.background = hl ? "#fff2cc" : ""; }); } },
        { s: 12, f: 0.4, go: () => L[4]._dialog.querySelector(".r1 i") },
        { s: 13, f: 0.3, go: [700, 500], clicks: 0, cam: [800, 450, 1.0] },
        { s: 14, f: 0.3, go: () => pane, clicks: 0, cam: [1200, 480, 1.6] },
        { s: 16, f: 0.15, go: () => fld(1), clicks: 0, dur: 0.6 },
        { s: 16, f: 0.6, go: () => zone(2), clicks: 1, dur: 0.6 },
        { s: 18, f: 0.15, go: () => fld(2), clicks: 0, dur: 0.6 },
        { s: 18, f: 0.6, go: () => zone(1), clicks: 1, dur: 0.6 },
        { s: 20, f: 0.15, go: () => fld(3), clicks: 0, dur: 0.6 },
        { s: 20, f: 0.6, go: () => zone(3), clicks: 1, dur: 0.6 },
        { s: 21, f: 0.3, go: () => cVal, clicks: 0, card: { html: `Somme des ventes<small>Par défaut, Excel additionne les valeurs.</small>`, until: 21 } },
        { s: 22, f: 0.3, go: [600, 420], clicks: 0, cam: [500, 420, 1.5] },
        { s: 26, f: 0.15, go: () => fld(4), clicks: 0, dur: 0.6, cam: [700, 430, 1.12] },
        { s: 26, f: 0.3, go: () => zone(0), clicks: 1, dur: 0.6 },
        { s: 26, f: 0.5, go: [150, 276], clicks: 1, dur: 0.6, menu: { items: ["(Tous)", "janv.", "févr."], hl: 1, w: 180, x: 110, y: 292 }, until: 26, uf: 0.78 },
        { s: 27, f: 0.15, go: () => cVal, clicks: 1, cam: [1000, 450, 1.3], menu: { items: ["Monter", "Descendre", "-", "Supprimer le champ", "Paramètres des champs de valeurs…"], hl: 4, hlAt: 27, hlF: 0.28, pick: true, w: 320, dx: -170 }, until: 27, uf: 0.35 },
        { s: 27, f: 0.38, dialog: { title: "Paramètres des champs de valeurs", x: 520, y: 250, w: 480, html: `Synthèse des valeurs par :<div class="lst" style="margin-top:8px;height:auto">${["Somme", "Nombre", "Moyenne", "Max", "Min", "Produit"].map((n, i) => `<div class="v${i}">${n}</div>`).join("")}</div>`, okAt: 27, okF: 0.68 }, until: 27, uf: 0.72,
          run: (t, app, b) => { const D = b._dialog; E.cls(D.querySelector(".v0"), "on", 0, S(27, 0.5)); E.cls(D.querySelector(".v2"), "on", S(27, 0.5), 1e9); } },
        { s: 27, f: 0.5, go: () => L[20]._dialog.querySelector(".v2"), dur: 0.4 },
        { s: 27, f: 0.85, go: [600, 450], clicks: 0, cam: [600, 420, 1.4] },
        { s: 28, f: 0.3, tab: "Analyse", go: "Actualiser", cam: [600, 200, 1.8], card: { html: `Actualiser<small>Après une modification des données, cliquez sur Actualiser pour mettre le tableau à jour.</small>`, until: 28 } },
        { s: 29, f: 0.1, go: [600, 450], clicks: 0, cam: [700, 450, 1.1] },
      ];
      SC.beats(E, X, L, { last: 29 });
      // cartes
      const pos = { left: "auto", right: "40px", top: "60px", width: "470px" };
      E.card(`Des données bien rangées<small>Un en-tête par colonne, aucune ligne ni colonne vide.</small>`, S(1, 0.2), S(3, 1) + 0.2, pos);
      E.card(`Exemple<div style="margin-top:12px;font-size:24px;font-weight:600">Nom · Région · Produit · Vente · Date</div>`, S(4, 0), S(5, 1) + 0.2, pos);
      E.card(`Insertion › Tableau croisé dynamique<small>Vérifiez la plage, puis choisissez une nouvelle feuille.</small>`, S(7, 0.6), S(9, 1), pos);
      E.card(`Lignes · Colonnes · Valeurs<div style="margin-top:12px;font-size:22px;line-height:1.6">Lignes : Région<br>Colonnes : Produit<br>Valeurs : Vente</div>`, S(15, 0), S(20, 1) + 0.2, { left: "40px", right: "auto", top: "640px", width: "420px" });
      E.card(`Lecture du tableau<small>Chaque case : la somme des ventes d’un produit dans une région (ici le riz à Maradi).</small>`, S(23, 0), S(24, 1) + 0.2, pos);
      E.card(`Filtrer<small>Le filtre Date garde seulement une période (ici janvier).</small>`, S(26, 0.4), S(26, 1) + 0.2, { left: "40px", right: "auto", top: "640px", width: "420px" });
    }
  });
})();
