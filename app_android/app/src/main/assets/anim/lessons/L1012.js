/* Leçon animée « Vérifier et imprimer un document Word » (code-barres 1012, vidéo impression). */
(function () {
  const T = window.T["1012"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Vérifier et imprimer"], [1, "Enregistrer"], [3, "Mise en page"], [6, "Aperçu"], [8, "Orthographe"], [11, "Paramètres d’impression"], [22, "Aperçu et test"], [26, "Impression finale"], [28, "Astuce"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {}); d.led.classList.add("on");
      const W = SC.word(E, d.screen, 1076, 605, "Compte rendu");
      const P = W.page;
      $("p", "h1", P).textContent = "Compte rendu de la réunion";
      const p1 = $("p", "", P);
      const tFix = S(10, 0.85);
      E.track(t => { const h = `La ${t >= tFix ? "formation" : '<span style="text-decoration:underline wavy #e00">fromation</span>'} des animateurs aura lieu le samedi 14 décembre au centre HELP-ME.`; if (p1._h !== h) { p1.innerHTML = h; p1._h = h; } });
      ["Ordre du jour : accueil, ateliers Word et Excel, questions diverses.", "Chaque participant apporte un cahier et un stylo.", "Merci de confirmer votre présence avant vendredi."].forEach(t => { $("p", "lorem", P).textContent = t; });
      // enregistré
      E.cls(W.el.save, "hl", S(2, 0.3), S(2, 0.7));
      // ---------------- mode Fichier › Imprimer
      const preview = n => `<div style="width:300px;height:424px;background:#fff;box-shadow:0 2px 10px rgba(0,0,0,.25);padding:30px 34px;font-size:10px;line-height:1.5;color:#333"><div style="font-size:16px;color:#2f5496;margin-bottom:8px">Compte rendu de la réunion</div>${n === 1 ? "La formation des animateurs aura lieu le samedi 14 décembre au centre HELP-ME.<br><br>Ordre du jour : accueil, ateliers Word et Excel, questions diverses.<br><br>Chaque participant apporte un cahier et un stylo." : "Merci de confirmer votre présence avant vendredi."}</div>`;
      const panel = `<div style="display:flex;gap:40px"><div style="width:420px"><h3>Imprimer</h3>
        <div style="display:flex;align-items:center;gap:16px;margin-bottom:18px"><span class="b big prn" style="width:90px;height:90px;border:1px solid #ccc"><i style="background:#326fbf">&#128424;</i>Imprimer</span>Copies : <span class="fld cp" style="min-width:60px">1</span></div>
        <div style="font-weight:600;margin-bottom:4px">Imprimante</div><div class="combo pr" style="height:46px;line-height:20px;padding:3px 8px;margin-bottom:14px">&#128424; Imprimante du bureau<br><small style="color:#1e7a3c">Prête</small></div>
        <div style="font-weight:600;margin-bottom:4px">Paramètres</div>
        <div class="combo pg" style="margin-bottom:6px">Imprimer toutes les pages</div><div style="margin-bottom:8px">Pages : <span class="fld pf" style="min-width:120px"></span></div>
        <div class="combo rv" style="margin-bottom:6px">Impression recto</div><div class="combo" style="margin-bottom:6px">Portrait</div><div class="combo" style="margin-bottom:6px">A4 · 21 × 29,7 cm</div><div class="combo">Marges normales</div></div>
        <div class="prev" style="background:#f3f3f3;padding:26px 60px;border-radius:6px;text-align:center">${preview(1)}<div class="nav" style="margin-top:12px;font-size:15px">&#9664; &nbsp;1 sur 2&nbsp; &#9654;</div></div></div>`;
      const B1 = SC.backstage(E, W, S(7, 0.3), S(7, 1) + 0.4); B1.main.innerHTML = panel; E.cls(B1.item("Imprimer"), "hl", S(7, 0.5), 1e9);
      const tPrint = S(12, 0.55);
      const B2 = SC.backstage(E, W, tPrint, S(27, 1) + 0.6); B2.main.innerHTML = panel; B2.item("Imprimer").classList.add("hl");
      const q = s => B2.main.querySelector(s);
      // valeurs qui changent
      E.track(t => {
        const pf = t >= S(25, 0.2) && t < S(27, 0.1) ? "1" : t >= S(17, 0.4) && t < S(25, 0.2) ? "1-2" : "";
        if (q(".pf").textContent !== pf) q(".pf").textContent = pf;
        const pg = t >= S(25, 0.2) && t < S(27, 0.1) ? "Pages personnalisées" : "Imprimer toutes les pages"; if (q(".pg").textContent !== pg) q(".pg").textContent = pg;
        const cp = t >= S(19, 0.5) && t < S(25, 0.2) ? "2" : "1"; if (q(".cp").textContent !== cp) q(".cp").textContent = cp;
        const rv = t >= S(21, 0.6) ? "Impression recto verso" : "Impression recto"; if (q(".rv").textContent !== rv) q(".rv").textContent = rv;
      });
      [[".pr", 15], [".pg", 17], [".cp", 19], [".rv", 21], [".prev", 23]].forEach(([c, s]) => E.track(t => { q(c).style.boxShadow = t >= S(s, 0) && t < S(s, 1) + 0.2 ? "0 0 0 3px #d9822b" : ""; }));
      E.track(t => { const n = t >= S(23, 0.55) && t < S(23, 1) ? 2 : 1; const v = q(".prev"); if (v._n !== n) { v._n = n; v.firstChild.outerHTML = preview(n); v.querySelector(".nav").innerHTML = `&#9664; &nbsp;${n} sur 2&nbsp; &#9654;`; } });
      E.cls(q(".prn"), "hl", S(25, 0.75), S(25, 0.95)); E.cls(q(".prn"), "hl", S(27, 0.6), S(27, 0.8));
      // notifications d'impression
      const toast = (txt, a, b) => { const e = $("div", "abs", W.layer, { right: "30px", bottom: "40px", width: "440px", background: "#fff", borderRadius: "8px", boxShadow: "0 8px 24px rgba(0,0,0,.3)", padding: "16px 20px", fontSize: "17px", zIndex: 40 }); e.innerHTML = txt; E.show(e, a, b, 0.25); };
      toast(`&#128424; <b>Impression de la page 1</b><br><small style="color:#666">Vérifiez la qualité, l’alignement et les marges.</small>`, S(25, 0.95), S(26, 0.3));
      toast(`&#128424; <b>Impression en cours</b><br><small style="color:#666">2 pages · Imprimante du bureau</small>`, S(27, 0.8), S(28, 1));
      // ---------------- étapes
      const L = [];
      const add = b => (L.push(b), b);
      add({ s: 1, f: 0.3, cam: [800, 450, 1.0] });
      add({ s: 2, f: 0.3, go: () => W.el.save, cam: [300, 120, 2.0], keys: ["Enregistrer", "Ctrl", "S"] });
      add({ s: 5, f: 0.1, tab: "Mise en page", go: "Marges", cam: [500, 220, 1.6], menu: { items: ["Normales · 2,5 cm", "Étroites · 1,27 cm", "Larges · 5,08 cm", "-", "Marges personnalisées…"], hl: 0, w: 260 }, until: 5, uf: 0.4 });
      add({ s: 5, f: 0.45, go: "Orientation", menu: { items: ["&#128196; Portrait", "&#128462; Paysage"], hl: 0, w: 200 }, until: 5, uf: 0.68 });
      add({ s: 5, f: 0.72, go: "Taille", menu: { items: ["A4 · 21 × 29,7 cm", "Lettre · 21,59 × 27,94 cm", "A5 · 14,8 × 21 cm"], hl: 0, w: 260 }, until: 5, uf: 0.98 });
      add({ s: 7, f: 0.1, go: () => W.tabs.Fichier, cam: [300, 120, 2.0] });
      add({ s: 7, f: 0.5, go: () => B1.item("Imprimer"), cam: [800, 450, 1.0] });
      add({ s: 10, f: 0.2, tab: "Révision", go: "Orthographe", cam: [300, 220, 1.8] });
      const dO = add({ s: 10, f: 0.4, dialog: { title: "Grammaire et orthographe", x: 900, y: 230, w: 440, html: `Faute d’orthographe : <b style="color:#c00">fromation</b><div style="margin:10px 0 4px">Suggestions :</div><div class="fld" style="display:block;background:#dbe6f6">formation</div><div style="margin-top:10px"><span class="btn">Ignorer</span><span class="btn pri ch">Modifier</span></div>`, buttons: false }, until: 10, uf: 0.95, cam: [900, 380, 1.3],
        run: (t, app, b) => E.cls(b._dialog.querySelector(".ch"), "hl", S(10, 0.75), S(10, 0.9)) });
      add({ s: 10, f: 0.78, go: () => dO._dialog.querySelector(".ch"), dur: 0.5 });
      add({ s: 12, f: 0.2, keys: ["Imprimer", "Ctrl", "P"], cam: [800, 450, 1.0] });
      add({ s: 13, f: 0.2, cam: [640, 450, 1.25] });
      add({ s: 15, f: 0.2, go: () => q(".pr"), menu: { items: ["&#128424; Imprimante du bureau · Prête", "&#128424; Imprimante couleur · Hors connexion", "&#128196; Microsoft Print to PDF"], hl: 0, w: 380 }, until: 15, uf: 0.95 });
      add({ s: 17, f: 0.2, go: () => q(".pg"), menu: { items: ["Imprimer toutes les pages", "Imprimer la sélection", "Imprimer la page actuelle", "Impression personnalisée"], hl: 0, w: 300 }, until: 17, uf: 0.38 });
      add({ s: 17, f: 0.42, go: () => q(".pf") });
      add({ s: 19, f: 0.3, go: () => q(".cp") });
      add({ s: 21, f: 0.2, go: () => q(".rv"), menu: { items: ["Impression recto", "Impression recto verso", "Impression recto verso manuelle"], hl: 1, hlAt: 21, hlF: 0.5, pick: true, w: 320 }, until: 21, uf: 0.62 });
      add({ s: 23, f: 0.2, go: () => q(".prev"), clicks: 0, cam: [900, 450, 1.2] });
      add({ s: 23, f: 0.5, go: () => q(".nav") });
      add({ s: 25, f: 0.15, go: () => q(".pf"), cam: [640, 450, 1.25] });
      add({ s: 25, f: 0.85, go: () => q(".prn") });
      add({ s: 27, f: 0.05, go: () => q(".pg") });
      add({ s: 27, f: 0.7, go: () => q(".prn") });
      add({ s: 28, f: 0.5, go: [1300, 700], clicks: 0, cam: [800, 450, 1.0] });
      SC.beats(E, W, L, { last: 29 });
      const pos = { left: "auto", right: "40px", top: "60px", width: "460px" }, posL = { left: "40px", right: "auto", top: "700px", width: "460px" };
      E.card(`Document enregistré<small>Vérifiez que toutes les modifications sont faites.</small>`, S(2, 0.5), S(2, 1) + 0.2, posL);
      E.card(`Mise en page (Disposition)<small>Marges, orientation portrait ou paysage, taille du papier.</small>`, S(4, 0), S(5, 1) + 0.2, posL);
      E.card(`Fichier › Imprimer<small>L’aperçu montre le document tel qu’il sera imprimé.</small>`, S(7, 0.6), S(7, 1) + 0.3, posL);
      E.card(`Révision › Grammaire et orthographe<small>Corrigez les erreurs avant d’imprimer.</small>`, S(9, 0), S(10, 0.3), pos);
      [[14, "Imprimante", "Choisissez la bonne imprimante."], [16, "Pages", "Tout le document, une sélection ou certaines pages (ex. 1-2)."], [18, "Copies", "Le nombre d’exemplaires."], [20, "Recto ou recto verso", "Selon ce que permet l’imprimante."], [22, "Aperçu", "À droite : vérifiez l’alignement et la lisibilité."], [24, "Testez une page", "Pages : 1 — vérifiez la qualité, l’alignement, les marges."], [26, "Impression finale", "Tout le document, avec le bouton Imprimer."]]
        .forEach(([s, a, b], i, arr) => E.card(`${a}<small>${b}</small>`, S(s, 0), (i + 1 < arr.length ? S(arr[i + 1][0], 0) - 0.2 : S(27, 1) + 0.2), posL));
      E.card(`Astuce<small>Avant un document important, relisez chaque page ou faites-le relire par une autre personne.</small>`, S(28, 0.1), 999, pos);
    }
  });
})();
