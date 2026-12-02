/* Leçon animée « Symboles et caractères spéciaux » (code-barres 2005, vidéo caracterevid). */
(function () {
  const T = window.T["2005"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Caractères spéciaux"], [1, "Alt + code"], [6, "Exemple : @"], [8, "Table des caractères"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {}); d.led.classList.add("on");
      const W = SC.word(E, d.screen, 1076, 605, "Contacts");
      W.tabAt([[0, "Accueil"]]);
      const P = W.page;
      $("p", "h1", P).textContent = "Mes contacts";
      const p1 = $("p", "", P), p2 = $("p", "", P);
      const tAt = S(5, 0.45), tCopy = S(12, 0.6), tPaste = S(12, 0.85);
      E.track(t => { const v = t >= tAt ? 'E-mail : awa.moussa<b style="background:#fff0b3">@</b>gmail.com' : "E-mail : awa.moussa" + (Math.floor(t * 2.2) % 2 ? '<span class="caret"></span>' : ""); if (p1._h !== v) { p1.innerHTML = v; p1._h = v; } });
      E.track(t => { const v = t >= tPaste ? "© HELP-ME 2026" : ""; if (p2.textContent !== v) p2.textContent = v; });

      // ---------------- grand clavier avec pavé numérique
      const K = SC.board(E, E.hud, { unit: 54, num: true });
      Object.assign(K.root.style, { left: "200px", top: "720px" });
      const tKbOff = S(8, 0.1);
      E.show(K.root, S(1, 0.1), tKbOff, 0.4);
      K.hl("nlock", S(2, 0.1), S(2, 1)); K.press("nlock", S(2, 0.4), S(2, 0.6));
      E.cls(K.root.led, "on", S(2, 0.5), 1e9);
      K.hl("alt", S(3, 0.1), S(5, 0.5)); K.press("alt", S(3, 0.35), S(5, 0.4));
      K.press("n6", S(4, 0.35), S(4, 0.5)); K.hl("n6", S(4, 0.25), S(4, 0.6));
      K.press("n4", S(4, 0.65), S(4, 0.8)); K.hl("n4", S(4, 0.55), S(4, 0.9));
      // bulle « Alt + 64 »
      const code = $("div", "card", E.hud, { left: "1440px", top: "740px", width: "380px", textAlign: "center", fontSize: "34px" });
      E.track(t => {
        const v = t < S(4, 0.35) ? "Alt + …" : t < S(4, 0.65) ? "Alt + 6" : t < tAt ? "Alt + 64" : "Alt + 64 = @";
        if (code._v !== v) { code._v = v; code.innerHTML = `<span style="font-size:22px;color:#667386">Code tapé</span><br><b>${v}</b>`; }
      });
      E.show(code, S(3, 0.3), tKbOff, 0.3);

      // ---------------- Exécuter (Win + R) puis Table des caractères
      const run = $("div", "dlg", W.layer, { left: "24px", top: "600px", width: "560px", zIndex: 35 });
      run.innerHTML = `<div class="dt">&#9654; Exécuter</div><div class="dbd"><div style="margin-bottom:10px">Entrez le nom d’un programme, dossier, document ou ressource Internet.</div>Ouvrir : <span class="fld rf" style="min-width:380px"></span><div style="text-align:right;margin-top:10px"><span class="btn pri rok">OK</span><span class="btn">Annuler</span></div></div>`;
      E.show(run, S(9, 0.6), S(10, 0.9), 0.15);
      SC.typeText(E, run.querySelector(".rf"), "charmap", S(10, 0.1), S(10, 0.55));
      E.cls(run.querySelector(".rok"), "hl", S(10, 0.7), S(10, 0.9));
      const CH = "!\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~¡¢£¤¥¦§¨©ª«¬®¯°±²³´µ¶·¸¹º»¼½¾¿ÀÁÂÃÄÅÆÇÈÉÊËÌÍÎÏÐÑÒÓÔÕÖ×ØÙÚÛÜÝÞßàáâãäåæçèéêëìíîïðñòóôõö÷øùúûüýþÿ€™";
      const cm = $("div", "dlg", W.layer, { left: "330px", top: "210px", width: "940px", zIndex: 36 });
      cm.innerHTML = `<div class="dt">Table des caractères</div><div class="dbd">Police : <span class="combo" style="display:inline-block;width:260px">Arial</span>
        <div class="cg" style="display:grid;grid-template-columns:repeat(24,34px);gap:2px;margin:12px 0;font-size:19px;text-align:center">${[...CH].slice(0, 192).map(c => `<div style="height:34px;line-height:34px;border:1px solid #ccc;background:#fff">${c.replace("&", "&amp;").replace("<", "&lt;")}</div>`).join("")}</div>
        Caractères à copier : <span class="fld cf" style="min-width:260px;font-size:20px"></span><span class="btn sel">Sélectionner</span><span class="btn cp">Copier</span></div>`;
      const tCm = S(11, 0.1);
      E.show(cm, tCm, tPaste - 0.15, 0.25);
      const cells = [...cm.querySelectorAll(".cg div")], copy = cells[CH.indexOf("©")];
      E.track(t => { const on = t >= S(12, 0.15); copy.style.background = on ? "#326fbf" : "#fff"; copy.style.color = on ? "#fff" : ""; copy.style.transform = on && t < S(12, 0.4) ? "scale(2)" : ""; copy.style.position = "relative"; copy.style.zIndex = on ? 2 : ""; });
      E.track(t => { const v = t >= S(12, 0.38) ? "©" : ""; const f = cm.querySelector(".cf"); if (f.textContent !== v) f.textContent = v; });
      E.cls(cm.querySelector(".sel"), "hl", S(12, 0.3), S(12, 0.45)); E.cls(cm.querySelector(".cp"), "hl", S(12, 0.5), tCopy + 0.1);

      // ---------------- curseur et caméra
      SC.tour(E, W.root, W.over, W.cursor, [[0, [1150, 650], 0], [S(10, 0.75), run.querySelector(".rok"), 0.6, 1], [S(12, 0.15), copy, 0.8, 1],
        [S(12, 0.35), cm.querySelector(".sel"), 0.4, 1], [S(12, 0.55), cm.querySelector(".cp"), 0.3, 1], [S(12, 0.78), [560, 400], 0.4, 1]]);
      SC.screenCam(E, [[0, "room"], [S(0, 0.6), "room"], [S(1, 0), 760, 440, 1.9, 1.0], [S(7, 1), 760, 440, 1.9],
        [S(8, 0.4), 800, 450, 1.0, 0.8], [S(9, 0.4), 800, 450, 1.0], [S(9, 0.7), 400, 640, 1.8, 0.7], [S(10, 1), 400, 640, 1.8],
        [S(11, 0.2), 800, 430, 1.25, 0.7], [S(12, 0.8), 800, 430, 1.25], [S(12, 0.95), 760, 400, 1.7, 0.5], [S(12, 1) + 0.8, 760, 400, 1.7], [S(12, 1) + 2.0, "room", 1.2]]);

      // ---------------- cartes
      const pos = { left: "auto", right: "40px", top: "60px", width: "470px" };
      E.card(`Verr. Num allumé<small>Le pavé numérique doit être actif : son voyant s’allume.</small>`, S(2, 0.2), S(2, 1) + 0.2, pos);
      E.card(`Alt + code<small>Maintenez Alt, tapez le code sur le pavé numérique (à droite), puis relâchez Alt.</small>`, S(3, 0.2), S(5, 1), pos);
      E.card(`Quelques codes<div style="margin-top:12px;font-size:26px;line-height:1.7">Alt + 64 &nbsp;→ <b>@</b><br>Alt + 0128 → <b>€</b><br>Alt + 0169 → <b>©</b></div>`, S(6, 0), S(7, 1) + 0.3, pos);
      SC.keysCard(E, "Exécuter", ["&#8862; Win", "R"], S(9, 0.1), S(9, 1) + 0.2, pos);
      SC.keysCard(E, "Tapez charmap", ["Entrée"], S(10, 0.5), S(10, 1) + 0.2, pos);
      E.card(`Choisir · Copier · Coller<small>Cliquez sur le caractère, « Sélectionner », « Copier », puis Ctrl + V dans votre document.</small>`, S(12, 0.05), 999, { left: "auto", right: "40px", top: "40px", width: "460px" });
    }
  });
})();
