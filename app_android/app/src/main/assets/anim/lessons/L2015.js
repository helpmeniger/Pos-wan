/* Leçon animée « Faire une combinaison de touches » (code-barres 2015, vidéo combinaisonvid). */
(function () {
  const T = window.T["2015"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Combinaison de touches"], [1, "Les touches"], [2, "Maintenir"], [3, "Appuyer"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {}); d.led.classList.add("on");
      const W = SC.word(E, d.screen, 1076, 605, "Notes");
      W.tabAt([[0, "Accueil"]]);
      const P = W.page;
      $("p", "h1", P).textContent = "Copier et coller";
      const p1 = $("p", "", P), ws = SC.words(E, p1, "Bienvenue à la formation HELP-ME.");
      const p2 = $("p", "", P);
      // C : copie (sélection + bulle) ; V : collage dans le 2e paragraphe
      const tCtrl = S(2, 0.25), tC = S(3, 0.2), tV = S(3, 0.62), tUp = S(3, 0.95);
      SC.selectRange(E, ws, 0, ws.length - 1, S(1, 0.85), S(2, 0.1), tV);
      const tip = $("div", "abs", W.layer, { left: "560px", top: "330px", background: "#1b2330", color: "#fff", padding: "8px 16px", borderRadius: "8px", fontSize: "20px", zIndex: 30 });
      tip.textContent = "Copié !";
      E.show(tip, tC + 0.2, tV - 0.2, 0.2);
      E.track(t => { const v = t >= tV + 0.15 ? "Bienvenue à la formation HELP-ME." : ""; if (p2.textContent !== v) { p2.textContent = v; p2.style.background = v ? "#fff4d6" : ""; } });
      // grand clavier
      const K = SC.board(E, E.hud, { unit: 58 });
      Object.assign(K.root.style, { left: "330px", top: "700px" });
      E.show(K.root, S(1, 0.05), 999, 0.4);
      ["ctrl", "alt", "shift"].forEach((k, i) => K.hl(k, S(1, 0.3 + i * 0.1), S(1, 0.62)));
      ["C", "V"].forEach((k, i) => K.hl(k, S(1, 0.68 + i * 0.1), S(1, 1)));
      K.hl("ctrl", tCtrl - 0.3, tUp);
      K.press("ctrl", tCtrl, tUp);
      K.press("C", tC, tC + 0.6); K.hl("C", tC - 0.2, tC + 0.8);
      K.press("V", tV, tV + 0.6); K.hl("V", tV - 0.2, tV + 0.8);
      // cartes
      const pos = { left: "auto", right: "40px", top: "60px", width: "470px" };
      E.card(`Touche principale + touche secondaire<small>Ctrl, Alt ou Maj (Shift), avec une lettre : C, V…</small>`, S(1, 0.2), S(1, 1) + 0.2, pos);
      E.card(`1. Maintenez Ctrl<small>Gardez le doigt appuyé sur la touche principale.</small>`, tCtrl, S(2, 1) + 0.2, pos);
      E.card(`2. Appuyez sur C, puis V<div style="margin-top:12px;font-size:24px;line-height:1.6"><span class="kbd" style="font-size:22px">Ctrl</span> + <span class="kbd" style="font-size:22px">C</span> copier<br><span class="kbd" style="font-size:22px">Ctrl</span> + <span class="kbd" style="font-size:22px">V</span> coller</div>`, S(3, 0.05), 999, pos);
      // curseur : sélection du texte à la souris
      SC.tour(E, W.root, W.over, W.cursor, [[0, [1150, 650], 0], [S(1, 0.8), ws[0], 0.8, 0], [S(2, 0.1), ws[ws.length - 1], 0.6, 0], [tV - 0.3, [1100, 470], 0.6, 1]]);
      SC.cursorModes(E, W.cursor, [[0, "arrow"], [S(1, 0.6), "ibeam"]]);
      SC.screenCam(E, [[0, "room"], [S(0, 0.6), "room"], [S(1, 0), 760, 440, 1.9, 1.0], [S(3, 1) + 0.6, 760, 440, 1.9], [S(3, 1) + 1.8, "room", 1.2]]);
    }
  });
})();
