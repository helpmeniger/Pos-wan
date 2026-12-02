/* Leçon animée « Bordures et motifs dans Word » (code-barres 1004, vidéo bordure). */
(function () {
  const T = window.T["1004"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Bordures et motifs"], [1, "Bordure du texte"], [7, "Motif du texte"], [13, "Bordure de page"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {}); d.led.classList.add("on");
      const W = SC.word(E, d.screen, 1076, 605, "Invitation");
      const P = W.page, el = W.el;
      $("p", "h1", P).textContent = "Invitation";
      const p1 = $("p", "", P, { padding: "6px 10px" }), w1 = SC.words(E, p1, "Atelier informatique gratuit samedi à 9 h.");
      const p2 = $("p", "", P, { padding: "6px 10px" }), w2 = SC.words(E, p2, "Lieu : centre HELP-ME, Niamey.");
      const p3 = $("p", "lorem", P); p3.textContent = "Venez apprendre Word, Excel et Internet avec nos formateurs. Inscription gratuite à l’accueil du centre.";
      SC.selectRange(E, w1, 0, w1.length - 1, S(2, 0.3), S(3, 0.4), S(6, 1));
      SC.selectRange(E, w2, 0, w2.length - 1, S(8, 0.3), S(9, 0.5), S(12, 1));
      const tB1 = S(6, 0.25), tB2 = S(6, 0.97), tPat = S(12, 0.92), tPage = S(16, 0.5);
      E.track(t => { const v = t >= tB2 ? "3px solid #2f5496" : t >= tB1 ? "1.5px solid #333" : "1.5px solid transparent"; if (p1.style.border !== v) p1.style.border = v; });
      E.track(t => { const v = t >= tPat ? "repeating-linear-gradient(45deg,#f6c89f 0 3px,#fff7ef 3px 9px)" : ""; if (p2.style.background !== v) p2.style.background = v; });
      const frame = $("div", "abs", P, { inset: "34px", border: "6px double #2f5496", pointerEvents: "none" });
      E.show(frame, tPage, 999, 0.3);
      // boîte « Bordure et trame » : onglet actif et contenu
      const LINES = ["<span style='display:block;width:100%;border-top:1.5px solid #222'></span>", "<span style='display:block;width:100%;border-top:2px dotted #222'></span>", "<span style='display:block;width:100%;border-top:2px dashed #222'></span>", "<span style='display:block;width:100%;border-top:6px double #222'></span>", "<span style='display:block;width:100%;border-top:4px solid #222'></span>"];
      const dlg = (tab, body) => `<div class="dtabs">${["Bordures", "Bordure de page", "Trame de fond"].map((n, i) => `<span class="dtab t${i}${i === tab ? " on" : ""}">${n}</span>`).join("")}</div>${body}`;
      const bord = (pageType) => `<div style="display:flex;gap:16px"><div style="width:120px">Type :<div class="lst" style="height:auto;margin-top:6px">${["Aucun", "Encadré", "Ombre", "3D"].map((n, i) => `<div class="${i === 1 ? "on" : ""}">${n}</div>`).join("")}</div></div>
        <div style="flex:1">Style :<div class="lst st" style="margin-top:6px">${LINES.map((l, i) => `<div class="l${i}${i === 0 ? " on" : ""}">${l}</div>`).join("")}</div>
        <div style="margin-top:8px">Couleur : <span class="combo" style="display:inline-block;width:120px"><i style="display:inline-block;width:60px;height:12px;background:#2f5496"></i></span></div><div>Largeur : <span class="combo" style="display:inline-block;width:120px">${pageType ? "3 pt" : "2¼ pt"}</span></div></div>
        <div style="width:150px">Aperçu<div style="height:150px;margin-top:6px;background:#fff;border:1px solid #ccc;display:flex;align-items:center;justify-content:center"><div style="width:90px;height:110px;border:${pageType ? "4px double" : "3px solid"} #2f5496;font-size:9px;padding:6px;color:#999">Texte Texte Texte Texte</div></div></div></div>`;
      const trame = `<div style="display:flex;gap:16px"><div style="flex:1">Remplissage : <span class="combo" style="display:inline-block;width:150px">Aucune couleur</span><div class="sec" style="margin:12px 0 6px;font-weight:600">Motifs</div>Style : <span class="combo mot" style="display:inline-block;width:150px">Diagonale</span><br><br>Couleur : <span class="combo coul" style="display:inline-block;width:150px"><i style="display:inline-block;width:60px;height:12px;background:#f6c89f"></i></span></div>
        <div style="width:150px">Aperçu<div style="height:120px;margin-top:6px;background:repeating-linear-gradient(45deg,#f6c89f 0 3px,#fff7ef 3px 9px);border:1px solid #ccc"></div></div></div>`;
      const menu = ["Bordure inférieure", "Bordure supérieure", "Bordure gauche", "Bordure droite", "-", "Aucune bordure", "Toutes les bordures", "Bordures extérieures", "-", "Bordure et trame…"];
      const L = [
        { s: 2, f: 0.2, go: () => w1[0], clicks: 0, cam: [760, 420, 1.5] },
        { s: 3, f: 0.4, go: () => w1[w1.length - 1], clicks: 0, dur: 0.9 },
        { s: 4, f: 0.3, tab: "Accueil", go: () => W.tabs.Accueil, cam: [420, 200, 1.8] },
        { s: 5, f: 0.4, go: () => el.brd, cam: "near", z: 1.8, menu: { items: menu, hl: 7, hlAt: 6, hlF: 0.1, pick: true, w: 280 }, until: 6, uf: 0.2 },
        { s: 6, f: 0.45, dialog: { title: "Bordure et trame", w: 640, x: 480, y: 250, html: dlg(0, bord(false)) }, until: 6, uf: 0.98, cam: [800, 440, 1.4] },
        { s: 8, f: 0.2, go: () => w2[0], clicks: 0, cam: [760, 440, 1.5] },
        { s: 9, f: 0.5, go: () => w2[w2.length - 1], clicks: 0, dur: 0.9 },
        { s: 10, f: 0.2, go: () => el.brd, cam: "near", z: 1.8, menu: { items: menu, hl: 9, hlAt: 10, hlF: 0.5, pick: true, w: 280 }, until: 10, uf: 0.65 },
        { s: 10, f: 0.75, dialog: { title: "Bordure et trame", w: 640, x: 480, y: 250, html: dlg(0, `<div class="cb">${bord(false)}</div><div class="ct">${trame}</div>`), okAt: 12, okF: 0.88 }, until: 12, uf: 0.95, cam: [800, 440, 1.4],
          run: (t, app, b) => { const D = b._dialog, a = S(11, 0.45); E.cls(D.querySelector(".t0"), "on", 0, a); E.cls(D.querySelector(".t2"), "on", a, 1e9); E.only(D.querySelector(".cb"), 0, a); E.only(D.querySelector(".ct"), a, 1e9); } },
        { s: 11, f: 0.4, go: () => L[8]._dialog.querySelector(".t2") },
        { s: 12, f: 0.25, go: () => L[8]._dialog.querySelector(".mot"), dur: 0.6 },
        { s: 12, f: 0.6, go: () => L[8]._dialog.querySelector(".coul"), dur: 0.5 },
        { s: 13, f: 0.3, cam: [800, 450, 1.0] },
        { s: 14, f: 0.35, tab: "Conception", go: () => el.pgb, cam: [700, 200, 1.8] },
        { s: 14, f: 0.85, dialog: { title: "Bordure et trame", w: 640, x: 480, y: 250, html: dlg(1, bord(true)), okAt: 16, okF: 0.42 }, until: 16, uf: 0.48, cam: [800, 440, 1.4],
          run: (t, app, b) => { const D = b._dialog; E.cls(D.querySelector(".l0"), "on", 0, S(15, 0.5)); E.cls(D.querySelector(".l3"), "on", S(15, 0.5), 1e9); } },
        { s: 15, f: 0.5, go: () => L[14]._dialog.querySelector(".l3") },
        { s: 16, f: 0.7, go: [1300, 760], clicks: 0, cam: [800, 450, 1.0] },
      ];
      SC.beats(E, W, L, { last: 16 });
      SC.cursorModes(E, W.cursor, [[0, "arrow"], [S(2, 0.1), "ibeam"], [S(3, 0.9), "arrow"], [S(8, 0.1), "ibeam"], [S(9, 0.9), "arrow"]]);
      const pos = { left: "auto", right: "40px", top: "60px", width: "470px" };
      E.card(`Accueil › Paragraphe › Bordure<div style="font-size:52px;text-align:center;margin-top:6px">&#8862;</div><small>Un carré avec des lignes autour.</small>`, S(5, 0.1), S(5, 1) + 0.2, pos);
      E.card(`Bordure personnalisée<small>Style, couleur et épaisseur dans « Bordure et trame ».</small>`, S(6, 0.3), S(6, 1) + 0.2, { left: "40px", right: "auto", top: "720px", width: "460px" });
      E.card(`Trame de fond › Motifs<small>Un motif (rayures, points…) et sa couleur derrière le texte.</small>`, S(11, 0.6), S(12, 1) + 0.2, { left: "40px", right: "auto", top: "720px", width: "460px" });
      E.card(`Conception › Bordures de page<small>Un cadre autour de toute la page.</small>`, S(14, 0.1), S(14, 0.8), pos);
    }
  });
})();
