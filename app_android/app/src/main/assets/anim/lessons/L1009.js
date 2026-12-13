/* Leçon animée « Filigrane et couleur de page » (code-barres 1009, vidéo filigranevid). */
(function () {
  const T = window.T["1009"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Filigrane et couleur de page"], [2, "Filigrane prédéfini"], [5, "Filigrane personnalisé"], [10, "Couleur de page"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {}); d.led.classList.add("on");
      const W = SC.word(E, d.screen, 1076, 605, "Contrat de stage");
      const P = W.page;
      $("p", "h1", P).textContent = "Contrat de stage";
      ["Entre le centre HELP-ME et le stagiaire, il est convenu ce qui suit.", "Article 1 : le stage dure trois mois, du lundi au vendredi.", "Article 2 : le stagiaire suit les ateliers Word, Excel et Internet.", "Article 3 : une attestation est remise à la fin du stage."].forEach(t => { $("p", "lorem", P).textContent = t; });
      // filigrane : prédéfini (CONFIDENTIEL) puis personnalisé (texte), puis image
      const wm = $("div", "abs", P, { left: "0", right: "0", top: "260px", textAlign: "center", fontSize: "92px", fontWeight: "700", transform: "rotate(-35deg)", pointerEvents: "none", fontFamily: "Calibri, Carlito, sans-serif" });
      const wmImg = $("div", "abs", P, { left: "230px", top: "300px", width: "300px", height: "300px", borderRadius: "50%", background: "radial-gradient(circle,#ffe3b0 0 40%,#ffb35c 41% 60%,transparent 61%)", opacity: 0.25, pointerEvents: "none" });
      const tPre = S(4, 0.7), tCus = S(9, 0.55), tImg = S(9, 0.55), tCol = S(13, 0.75), tCol2 = S(15, 0.6);
      E.track(t => {
        const v = t >= tCus ? "HELP-ME 2026" : t >= tPre ? "CONFIDENTIEL" : "";
        if (wm.textContent !== v) wm.textContent = v;
        wm.style.color = t >= tCus ? "rgba(47,84,150,.22)" : "rgba(120,120,120,.28)";
        wmImg.style.display = t >= tImg ? "block" : "none";
        P.style.background = t >= tCol2 ? "#eaf4ea" : t >= tCol ? "#fdf3d8" : "#fff";
      });
      // boîtes
      const gal = `<div style="font-size:13px;color:#666;padding:2px 8px">Confidentialité</div><div style="display:flex;gap:10px;padding:6px 8px">${["CONFIDENTIEL", "NE PAS COPIER", "BROUILLON"].map((n, i) => `<div class="g${i}" style="width:90px;height:112px;border:1px solid #ccc;position:relative;overflow:hidden;${i === 0 ? "outline:2px solid #326fbf" : ""}"><span style="position:absolute;left:-10px;top:44px;transform:rotate(-35deg);font-size:12px;color:#999;font-weight:700;white-space:nowrap">${n}</span></div>`).join("")}</div>`;
      const dlg = `<div class="rad r0"><i></i>Pas de filigrane</div><div class="rad r1"><i></i>Image en filigrane</div><div style="margin:4px 0 10px 24px">Sélectionner l’image… <span class="fld" style="min-width:180px">logo-helpme.png</span></div>
        <div class="rad r2 on"><i></i>Texte en filigrane</div><div style="margin:4px 0 0 24px">Texte : <span class="fld tx" style="min-width:220px"></span><br>Police : <span class="fld" style="min-width:120px">Calibri</span> Taille : <span class="fld" style="min-width:60px">Auto</span><br>Couleur : <span class="fld" style="min-width:80px"><i style="display:inline-block;width:60px;height:12px;background:#9bb3d9"></i></span> <span class="chk on"><i></i>Semi-transparent</span></div>`;
      const sw = `<div style="font-size:13px;color:#666;padding:2px 8px">Couleurs du thème</div><div class="sw">${["#ffffff", "#f2f2f2", "#fdf3d8", "#eaf4ea", "#e3ecf8", "#fbe4dc", "#efe6f7", "#fff0b3", "#d9d9d9", "#ffe599", "#c6e0b4", "#bdd7ee", "#f8cbad", "#d9c3e9", "#ffd966", "#a9d08e"].map((c, i) => `<i class="c${i}" style="background:${c}"></i>`).join("")}</div>`;
      const L = [];
      const add = b => (L.push(b), b);
      add({ s: 1, f: 0.3, cam: [800, 450, 1.0] });
      add({ s: 2, f: 0.4, tab: "Conception", go: () => W.tabs.Conception, cam: [700, 200, 1.7] });
      const mW = add({ s: 3, f: 0.3, go: "Filigrane", menu: { items: [gal, "-", "Filigrane personnalisé…", "Supprimer le filigrane"], w: 340 }, until: 4, uf: 0.7 });
      add({ s: 4, f: 0.55, go: () => mW._menu.querySelector(".g0"), dur: 0.5, cam: [800, 300, 1.35] });
      add({ s: 5, f: 0.2, go: "Filigrane", cam: [700, 250, 1.5], menu: { items: [gal, "-", "Filigrane personnalisé…", "Supprimer le filigrane"], hl: 2, hlAt: 5, hlF: 0.65, pick: true, w: 340 }, until: 5, uf: 0.75 });
      const dW = add({ s: 5, f: 0.8, dialog: { title: "Filigrane imprimé", x: 520, y: 240, w: 560, html: dlg, okAt: 9, okF: 0.5 }, until: 9, uf: 0.55, cam: [800, 430, 1.4],
        run: (t, app, b) => { const D = b._dialog; SC.typeText(E, D.querySelector(".tx"), "HELP-ME 2026", S(6, 0.15), S(6, 0.55)); E.cls(D.querySelector(".r1"), "on", S(8, 0.3), 1e9); } });
      add({ s: 6, f: 0.1, go: () => dW._dialog.querySelector(".tx") });
      add({ s: 8, f: 0.25, go: () => dW._dialog.querySelector(".r1 i") });
      add({ s: 10, f: 0.2, cam: [800, 450, 1.0] });
      const mC = add({ s: 12, f: 0.3, tab: "Conception", go: "Couleur de page", cam: [700, 250, 1.5], menu: { items: [sw, "-", "Aucune couleur", "Autres couleurs…", "Motifs et textures…"], w: 300 }, until: 13, uf: 0.8 });
      add({ s: 13, f: 0.6, go: () => mC._menu.querySelector(".c2"), dur: 0.5 });
      add({ s: 14, f: 0.15, go: "Couleur de page", menu: { items: [sw, "-", "Aucune couleur", "Autres couleurs…", "Motifs et textures…"], hl: 3, hlAt: 14, hlF: 0.45, pick: true, w: 300 }, until: 14, uf: 0.55 });
      add({ s: 14, f: 0.6, dialog: { title: "Couleurs", x: 560, y: 240, w: 460, html: `<div class="dtabs"><span class="dtab">Standard</span><span class="dtab on">Personnalisées</span></div><div style="display:flex;gap:14px"><div style="width:220px;height:150px;background:linear-gradient(90deg,red,yellow,lime,cyan,blue,magenta,red);position:relative"><div style="position:absolute;inset:0;background:linear-gradient(transparent,#888)"></div><i style="position:absolute;left:84px;top:40px;width:12px;height:12px;border:2px solid #000;border-radius:50%"></i></div><div>Rouge : <span class="fld" style="min-width:50px">234</span><br>Vert : <span class="fld" style="min-width:50px">244</span><br>Bleu : <span class="fld" style="min-width:50px">234</span><div style="width:80px;height:40px;background:#eaf4ea;border:1px solid #999;margin-top:6px"></div></div></div>`, okAt: 15, okF: 0.5 }, until: 15, uf: 0.55, cam: [800, 420, 1.4] });
      add({ s: 15, f: 0.8, go: [1300, 760], clicks: 0, cam: [800, 450, 1.0] });
      SC.beats(E, W, L, { last: 15 });
      E.track(t => { const r0 = dW._dialog.querySelector(".r2"); r0.classList.toggle("on", t < S(8, 0.3)); });
      const pos = { left: "auto", right: "40px", top: "60px", width: "460px" }, posL = { left: "40px", right: "auto", top: "700px", width: "460px" };
      E.card(`Conception › Filigrane<small>Selon la version : onglet Conception ou Mise en page.</small>`, S(2, 0.3), S(3, 1) + 0.2, pos);
      E.card(`Filigrane prédéfini<small>Confidentiel, Brouillon, Ne pas copier…</small>`, S(4, 0.2), S(4, 1) + 0.3, posL);
      E.card(`Filigrane personnalisé<small>Votre texte (police, taille, couleur) ou une image.</small>`, S(6, 0), S(8, 1) + 0.2, posL);
      E.card(`Conception › Couleur de page<small>Une couleur de la liste, ou « Autres couleurs » pour une teinte précise.</small>`, S(12, 0.3), S(14, 0.5), posL);
    }
  });
})();
