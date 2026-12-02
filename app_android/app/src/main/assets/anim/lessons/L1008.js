/* Leçon animée « Images, formes, en-têtes, zone de texte, lettrine, équations » (code-barres 1008, vidéo code2018). */
(function () {
  const T = window.T["1008"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Images et formes"], [1, "Insérer une image"], [7, "Insérer une forme"], [12, "Habillage du texte"], [27, "Aligner"], [31, "Supprimer"], [34, "Effets et rotation"],
            [39, "En-tête et pied de page"], [54, "Zone de texte"], [59, "Lettrine"], [65, "Équations"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {}); d.led.classList.add("on");
      const W = SC.word(E, d.screen, 1076, 605, "Rapport d’activité");
      const P = W.page, el = W.el, R = W.root;
      const PX = 420, PY = 226;                       // coin de la page dans la fenêtre (sans défilement)
      // ---------------- document
      const hdr = $("div", "abs", P, { left: "60px", right: "60px", top: "14px", height: "44px", fontSize: "17px", color: "#2f5496", display: "flex", alignItems: "center", gap: "10px", padding: "0 30px" });
      const hTxt = $("span", "", hdr), hNum = $("span", "", hdr, { marginLeft: "auto", color: "#555" });
      const hLab = $("div", "abs", P, { left: "60px", top: "60px", fontSize: "13px", background: "#dbe6f6", color: "#185abd", padding: "1px 8px" }); hLab.textContent = "En-tête";
      $("p", "h1", P).textContent = "Rapport d’activité";
      const pA = $("p", "", P, { position: "relative" });
      const img = $("div", "", pA, { width: "200px", height: "130px", background: "linear-gradient(180deg,#ffb35c,#ffe3b0 52%,#3b82c4 53%,#2a6aa8)", position: "relative", boxSizing: "border-box" });
      $("div", "abs", img, { left: "130px", top: "18px", width: "34px", height: "34px", borderRadius: "50%", background: "#fff6c9" });
      const rot = $("div", "abs", img, { left: "88px", top: "-34px", width: "24px", height: "24px", fontSize: "20px", lineHeight: "24px", textAlign: "center", color: "#185abd" }); rot.innerHTML = "&#10227;";
      const txtA = $("span", "", pA); txtA.textContent = "Le centre HELP-ME accueille chaque semaine des jeunes et des adultes pour apprendre l’informatique. Les ateliers ont lieu le matin et l’après-midi, avec des exercices pratiques sur ordinateur et un suivi personnalisé.";
      const pB = $("p", "", P);
      const dc = $("span", "", pB); dc.textContent = "N";
      $("span", "", pB).textContent = "otre association forme aussi les femmes et les commerçants à Word, Excel et Internet, pour trouver un emploi ou gérer une activité.";
      const shape = $("div", "abs", P, { left: "470px", top: "300px", width: "190px", height: "110px", background: "#4472c4", border: "2px solid #2f528f", borderRadius: "6px", transformOrigin: "0 0", zIndex: 3 });
      const tbx = $("div", "abs", P, { border: "1.5px solid #333", background: "#fff", padding: "8px 12px", fontSize: "18px", zIndex: 3 });
      const tbT = $("span", "", tbx);
      const eq = $("div", "abs", P, { left: "90px", top: "700px", width: "580px", height: "60px", background: "#eef3fb", border: "1px solid #b9c9e6", display: "flex", alignItems: "center", justifyContent: "center", fontFamily: "Cambria Math, Cambria, serif", fontStyle: "italic", fontSize: "28px" });
      // ---------------- instants clés
      const tIns = S(6, 0.6), tShp = [S(11, 0.25), S(11, 0.85)], tDel = S(33, 0.45), tFx = S(37, 0.7), tRot = [S(38, 0.4), S(38, 0.85)];
      const tH = S(41, 0.75), tHtype = [S(42, 0.15), S(42, 0.85)], tHedit = [S(47, 0.45), S(47, 0.9)], tHnum = S(48, 0.55), tHclr = [S(52, 0.3), S(52, 0.85)], tHdel = S(53, 0.85);
      const tTb = S(56, 0.8), tTbT = [S(57, 0.15), S(57, 0.9)], tTbM = [S(58, 0.2), S(58, 0.75)], tDc = S(62, 0.7), tScroll = S(65, 0.4), tEq = S(68, 0.2), tPy = S(69, 0.65);
      const edit = t => (t >= tH && t < S(42, 1) + 0.3) || (t >= S(44, 0.55) && t < S(49, 0.6)) || (t >= S(51, 0.5) && t < tHdel);
      const selImg = t => (t >= S(13, 0.3) && t < S(30, 1) + 0.3) || (t >= S(36, 0.3) && t < S(38, 1) + 0.3) || (t >= S(28, 0.3) && t < S(30, 1));
      const lerp = (a, b, k) => a + (b - a) * Math.max(0, Math.min(1, k));
      const prog = (t, ab) => (t - ab[0]) / (ab[1] - ab[0]);
      /** Applique l'état du document à l'instant t (utilisé pour le rendu et pour viser les cibles). */
      const st = t => {
        // image et habillage
        img.style.display = t >= tIns ? "" : "none";
        let m = "inline";
        [[S(17, 0.2), "square"], [S(19, 0.2), "tight"], [S(21, 0.2), "front"], [S(23, 0.2), "tb"], [S(25, 0.2), "inline"], [S(30, 0.2), "left"], [S(30, 0.48), "center"], [S(30, 0.76), "right"]].forEach(([a, v]) => { if (t >= a) m = v; });
        Object.assign(img.style, { float: "none", position: "relative", left: "", top: "", margin: "0", display: t >= tIns ? "inline-block" : "none", shapeOutside: "none", borderRadius: "0", verticalAlign: "middle", zIndex: "" });
        if (m === "square") Object.assign(img.style, { float: "left", margin: "4px 18px 8px 0" });
        if (m === "tight") Object.assign(img.style, { float: "left", margin: "0 2px 0 0", shapeOutside: "ellipse(50% 50%)", borderRadius: "50%" });
        if (m === "front") Object.assign(img.style, { position: "absolute", left: "250px", top: "8px", zIndex: 2 });
        if (m === "tb") Object.assign(img.style, { display: t >= tIns ? "block" : "none", margin: "8px 0" });
        if (m === "inline") Object.assign(img.style, { margin: "0 8px 0 0" });
        if (m === "left" || m === "center" || m === "right") Object.assign(img.style, { display: "block", margin: m === "left" ? "8px 0" : m === "center" ? "8px auto" : "8px 0 8px auto" });
        img.style.outline = selImg(t) ? "2px solid #7a9cd6" : "none";
        rot.style.display = selImg(t) && m !== "tight" ? "block" : "none";
        img.style.boxShadow = t >= tFx ? "8px 8px 14px rgba(0,0,0,.45)" : "none";
        img.style.transform = `rotate(${lerp(0, 12, prog(t, tRot))}deg)`;
        // forme dessinée puis supprimée
        const k = Math.max(0.02, Math.min(1, prog(t, tShp)));
        shape.style.display = t >= tShp[0] && t < tDel ? "block" : "none";
        shape.style.transform = `scale(${k})`;
        shape.style.outline = t >= S(32, 0.3) && t < tDel ? "2px solid #7a9cd6" : (t >= tShp[0] && t < S(11, 1) + 0.3 ? "2px solid #7a9cd6" : "none");
        // en-tête
        let h = "";
        if (t >= tH) h = "[Tapez ici]";
        if (t >= tHtype[0]) { const s = "Association HELP-ME · Rapport 2026"; h = s.slice(0, Math.round(s.length * Math.min(1, prog(t, tHtype)))); }
        if (t >= tHedit[0]) { const s = "Association HELP-ME · Rapport d’activité 2026"; h = s.slice(0, Math.max(34, Math.round(s.length * Math.min(1, prog(t, tHedit))))); }
        if (t >= tHclr[0]) { const s = "Association HELP-ME · Rapport d’activité 2026"; h = s.slice(0, Math.round(s.length * (1 - Math.min(1, prog(t, tHclr))))); }
        if (t >= tHdel) h = "";
        if (hTxt.textContent !== h) hTxt.textContent = h;
        hNum.textContent = t >= tHnum && t < tHclr[0] ? "Page 1" : "";
        hdr.style.display = t >= tH && t < tHdel ? "flex" : "none";
        hdr.style.borderBottom = edit(t) ? "1.5px dashed #185abd" : "2px solid #2f5496";
        hLab.style.display = edit(t) ? "block" : "none";
        [pA, pB].forEach(p => p.style.opacity = edit(t) ? 0.45 : 1);
        P.querySelector(".h1").style.opacity = edit(t) ? 0.45 : 1;
        // zone de texte
        const mv = Math.max(0, Math.min(1, prog(t, tTbM)));
        Object.assign(tbx.style, { display: t >= tTb ? "block" : "none", left: lerp(90, 330, mv) + "px", top: lerp(590, 560, mv) + "px", width: lerp(250, 330, mv) + "px", outline: t >= tTb && t < S(58, 1) + 0.3 ? "1.5px dashed #7a9cd6" : "none" });
        const tx = "À retenir : enregistrez souvent votre travail !"; const n = t < tTbT[0] ? 0 : Math.round(tx.length * Math.min(1, prog(t, tTbT)));
        if (tbT.textContent !== tx.slice(0, n)) tbT.textContent = tx.slice(0, n);
        // lettrine
        Object.assign(dc.style, t >= tDc ? { float: "left", fontSize: "66px", lineHeight: "58px", margin: "6px 8px 0 0", color: "#2f5496", background: "" } : { float: "none", fontSize: "", lineHeight: "", margin: "0", color: "", background: t >= S(60, 0.4) && t < tDc ? "#b4cdf0" : "" });
        // équation (la page défile)
        P.style.top = lerp(30, -150, (t - tScroll) / 0.8) + "px";
        eq.style.display = t >= tEq ? "flex" : "none";
        const e = t < tPy ? `<span style="color:#888;font-style:normal;font-size:20px">Tapez une équation ici.</span>` : t < S(71, 0.15) ? "a² + b² = c²" : t < S(71, 0.7) ? "a² + b² = c² &nbsp; x^2" : "a² + b² = c² &nbsp; x²";
        if (eq._h !== e) { eq.innerHTML = e; eq._h = e; }
      };
      E.track(st);
      const at = (t, el, dx, dy) => { st(t); return SC.pos(typeof el === "function" ? el() : el, R, dx, dy); };
      // onglets contextuels
      E.track(t => { W.tabs["Format de l’image"].style.display = (t >= S(14, 0) && t < S(31, 0)) || (t >= S(36, 0.3) && t < S(39, 0)) ? "" : "none"; W.tabs["En-tête et pied de page"].style.display = edit(t) ? "" : "none"; });
      // ---------------- menus et boîtes
      const IMG = ["#ffb35c,#3b82c4", "#9ad17a,#2a7d5f", "#d8b4fe,#5b3fa0", "#ffd27a,#c43e1c"];
      const thumbs = `<div style="display:flex;gap:16px;margin:6px 0 10px">${["Fleuve.jpg", "Marché.jpg", "Classe.jpg", "Coucher.jpg"].map((n, i) => `<div class="th${i}" style="text-align:center;font-size:13px;padding:4px;${i === 0 ? "background:#dbe6f6" : ""}"><div style="width:96px;height:66px;background:linear-gradient(180deg,${IMG[i]})"></div>${n}</div>`).join("")}</div>Nom de fichier : <span class="fld" style="min-width:200px">Fleuve.jpg</span>`;
      const shapes = `<div style="font-size:13px;color:#666;padding:4px 8px">Rectangles · Formes de base · Flèches</div><div style="display:grid;grid-template-columns:repeat(6,40px);gap:6px;padding:6px 8px;font-size:28px;text-align:center">${["&#9645;", "&#9634;", "&#9711;", "&#9651;", "&#10140;", "&#9734;", "&#9671;", "&#11040;", "&#8680;", "&#9825;", "&#9729;", "&#9728;"].map((c, i) => `<div style="${i === 0 ? "outline:2px solid #326fbf;background:#eef4fc" : ""}">${c}</div>`).join("")}</div>`;
      const WRAP = ["Aligné sur le texte", "Carré", "Rapproché", "Au travers", "Haut et bas", "Derrière le texte", "Devant le texte"];
      const hdrGal = `<div style="font-size:13px;color:#666;padding:2px 8px">Intégré</div>${["Vide", "Vide (trois colonnes)", "Bande", "Austin"].map((n, i) => `<div style="padding:6px 8px"><div style="height:34px;border:1px solid #ddd;${i === 2 ? "background:#2f5496;" : ""}"></div><span style="font-size:13px">${n}</span></div>`).join("")}`;
      const L = [];
      const add = b => { L.push(b); return b; };
      // images
      add({ s: 1, f: 0.2, cam: [800, 450, 1.0] });
      add({ s: 2, f: 0.4, tab: "Insertion", go: () => W.tabs.Insertion, cam: [520, 200, 1.8] });
      add({ s: 3, f: 0.4, go: "Images", menu: { items: ["&#128187; Ce périphérique…", "&#128444; Images de stock…", "&#127760; Images en ligne…"], hl: 0, w: 280 }, until: 5, uf: 0.95 });
      const mImg = L[L.length - 1];
      add({ s: 4, f: 0.3, go: () => mImg._menu.querySelector(".mi0"), clicks: 0, dur: 0.5 });
      add({ s: 5, f: 0.35, go: () => mImg._menu.querySelector(".mi2"), clicks: 0, dur: 0.5 });
      add({ s: 5, f: 0.85, go: () => mImg._menu.querySelector(".mi0"), dur: 0.4 });
      add({ s: 6, f: 0.0, dialog: { title: "Insérer une image", x: 470, y: 240, w: 600, html: thumbs, ok: "Insérer", okAt: 6, okF: 0.5 }, until: 6, uf: 0.58, cam: [780, 400, 1.4] });
      add({ s: 6, f: 0.75, go: () => at(tIns + 0.3, img), clicks: 0, cam: [780, 420, 1.3] });
      // formes
      add({ s: 8, f: 0.4, tab: "Insertion", go: () => W.tabs.Insertion, cam: [520, 200, 1.8] });
      const mF = add({ s: 9, f: 0.4, go: "Formes", menu: { items: [shapes], w: 300 }, until: 10, uf: 0.9 });
      add({ s: 10, f: 0.6, go: () => mF._menu.querySelector(".mi0 div div"), dur: 0.6 });
      add({ s: 11, f: 0.22, go: [PX + 470, PY + 300], clicks: 0, cam: [880, 520, 1.3] });
      add({ s: 11, f: 0.85, go: [PX + 660, PY + 410], clicks: 0, dur: 1.2 });
      // habillage
      add({ s: 13, f: 0.3, go: () => at(S(13, 0.5), img), cam: [820, 430, 1.25] });
      add({ s: 15, f: 0.2, tab: "Format de l’image", go: () => el.wrap, cam: [700, 300, 1.2], menu: { items: WRAP, x: 1190, y: 230, w: 260 }, until: 25, uf: 1,
        run: (t, app, b) => { [[1, 17], [2, 19], [6, 21], [4, 23], [0, 25]].forEach(([i, s], k, a) => E.cls(b._menu.querySelector(".mi" + i), "hl", S(s, 0.05), k + 1 < a.length ? S(a[k + 1][1], 0.05) : S(25, 1))); } });
      [[1, 17], [2, 19], [6, 21], [4, 23], [0, 25]].forEach(([i, s], k) => add({ s, f: 0.12, go: () => L.find(b => b.s === 15 && b._menu)._menu.querySelector(".mi" + i), dur: 0.5, cam: k ? undefined : [880, 420, 1.15] }));
      // aligner
      add({ s: 28, f: 0.35, go: () => at(S(28, 0.4), img), cam: [820, 430, 1.25] });
      add({ s: 29, f: 0.4, tab: "Format de l’image", go: () => W.tabs["Format de l’image"], cam: [900, 200, 1.8] });
      const mA = add({ s: 30, f: 0.1, go: () => el.algn, cam: [880, 420, 1.15], menu: { items: ["Aligner à gauche", "Centrer", "Aligner à droite", "-", "Aligner en haut", "Aligner au milieu", "Aligner en bas"], x: 1190, y: 230, w: 240 }, until: 30, uf: 0.95,
        run: (t, app, b) => { E.cls(b._menu.querySelector(".mi0"), "hl", S(30, 0.15), S(30, 0.45)); E.cls(b._menu.querySelector(".mi1"), "hl", S(30, 0.45), S(30, 0.72)); E.cls(b._menu.querySelector(".mi2"), "hl", S(30, 0.72), S(30, 1)); } });
      add({ s: 30, f: 0.42, go: () => mA._menu.querySelector(".mi1"), dur: 0.4 });
      add({ s: 30, f: 0.7, go: () => mA._menu.querySelector(".mi2"), dur: 0.4 });
      // supprimer la forme
      add({ s: 32, f: 0.3, go: () => at(S(32, 0.5), shape, 0, 0), cam: [880, 520, 1.3] });
      add({ s: 33, f: 0.25, keys: ["Supprimer", "Suppr"] });
      // effets et rotation
      add({ s: 36, f: 0.3, go: () => at(S(36, 0.5), img), cam: [880, 430, 1.25] });
      add({ s: 37, f: 0.2, tab: "Format de l’image", go: () => el.fx, cam: [700, 300, 1.2], menu: { items: ["Prédéfini ›", "Ombre ›", "Réflexion ›", "Lumière ›", "Bordures adoucies ›", "Biseau ›", "Rotation 3D ›"], hl: 1, hlAt: 37, hlF: 0.5, pick: true, w: 260, x: 1190, y: 230 }, until: 37, uf: 0.68 });
      add({ s: 38, f: 0.3, go: () => at(S(38, 0.35), rot), clicks: 0, cam: [880, 430, 1.3] });
      add({ s: 38, f: 0.85, go: () => { const [x, y] = at(S(38, 0.35), rot); return [x + 70, y + 14]; }, clicks: 0, dur: 1.6 });
      // en-tête et pied de page
      add({ s: 40, f: 0.4, tab: "Insertion", go: () => W.tabs.Insertion, cam: [700, 200, 1.7] });
      const mH = add({ s: 41, f: 0.2, go: "En-tête", menu: { items: [hdrGal, "-", "Modifier l’en-tête", "Supprimer l’en-tête"], w: 280 }, until: 41, uf: 0.72 });
      add({ s: 41, f: 0.6, go: () => mH._menu.querySelector(".mi0 div:nth-child(4)"), dur: 0.4 });
      add({ s: 42, f: 0.1, go: [PX + 200, PY + 36], cam: [800, 300, 1.6] });
      add({ s: 44, f: 0.3, go: [PX + 380, PY + 130], clicks: 0 });
      add({ s: 44, f: 0.55, go: [PX + 380, PY + 36], clicks: 2 });
      add({ s: 45, f: 0.3, tab: "En-tête et pied de page", go: () => W.tabs["En-tête et pied de page"], cam: [900, 200, 1.6] });
      add({ s: 47, f: 0.4, go: [PX + 420, PY + 36], cam: [800, 300, 1.6] });
      add({ s: 48, f: 0.4, go: () => el.hpgnum, cam: [500, 200, 1.8], menu: { items: ["Haut de page ›", "Bas de page ›", "Position actuelle ›", "-", "Format des numéros de page…"], hl: 0, w: 260 }, until: 48, uf: 0.6 });
      add({ s: 49, f: 0.5, go: [PX + 380, PY + 300], clicks: 2, cam: [800, 380, 1.35] });
      add({ s: 51, f: 0.4, go: [PX + 380, PY + 36], clicks: 2, cam: [800, 300, 1.6] });
      add({ s: 52, f: 0.25, keys: ["Effacer", "&#9003; Retour arrière"] });
      add({ s: 53, f: 0.35, tab: "Insertion", go: "En-tête", cam: [700, 200, 1.7], menu: { items: [hdrGal, "-", "Modifier l’en-tête", "Supprimer l’en-tête"], hl: 3, hlAt: 53, hlF: 0.75, pick: true, w: 280 }, until: 53, uf: 0.85 });
      // zone de texte
      add({ s: 55, f: 0.3, tab: "Insertion", go: () => W.tabs.Insertion, cam: [900, 200, 1.7] });
      add({ s: 56, f: 0.2, go: () => el.tbox, menu: { items: [`<div style="display:flex;gap:10px;padding:4px">${["Zone de texte simple", "Encadré", "Citation"].map(n => `<div style="width:92px;text-align:center;font-size:12px"><div style="height:60px;border:1px solid #999;margin-bottom:3px"></div>${n}</div>`).join("")}</div>`, "-", "Dessiner une zone de texte"], hl: 2, hlAt: 56, hlF: 0.6, pick: true, w: 330 }, until: 56, uf: 0.75 });
      add({ s: 57, f: 0.1, go: [PX + 110, PY + 610], cam: [700, 700, 1.4] });
      add({ s: 58, f: 0.18, go: [PX + 150, PY + 592], clicks: 0, dur: 0.5 });
      add({ s: 58, f: 0.75, go: [PX + 390, PY + 562], clicks: 0, dur: 1.2 });
      // lettrine
      add({ s: 60, f: 0.3, go: () => at(S(60, 0.4), dc), cam: [760, 500, 1.4] });
      add({ s: 61, f: 0.3, tab: "Insertion", go: () => W.tabs.Insertion, cam: [900, 200, 1.7] });
      add({ s: 62, f: 0.2, go: () => el.drop, menu: { items: ["&#8801; Aucune", "<b style='font-size:20px'>A</b>&#8801; Dans le texte", "<b style='font-size:20px'>A</b> &#8801; Dans la marge", "-", "Options de lettrine…"], hl: 1, hlAt: 62, hlF: 0.55, pick: true, w: 260 }, until: 62, uf: 0.68 });
      add({ s: 62, f: 0.85, go: () => at(tDc + 0.2, dc), clicks: 0, cam: [760, 500, 1.4] });
      add({ s: 64, f: 0.15, dialog: { title: "Lettrine", x: 560, y: 240, w: 420, html: `Position :<div style="display:flex;gap:14px;margin:8px 0 12px">${["Aucune", "Dans le texte", "Dans la marge"].map((n, i) => `<div style="text-align:center;font-size:13px;padding:6px;${i === 1 ? "outline:2px solid #326fbf" : ""}"><div style="width:70px;height:56px;border:1px solid #bbb;font-size:30px;font-weight:700">${i ? "A" : ""}</div>${n}</div>`).join("")}</div>Police : <span class="fld">Calibri</span><br>Hauteur (lignes) : <span class="fld" style="min-width:60px">3</span><br>Distance du texte : <span class="fld" style="min-width:60px">0 cm</span>`, okAt: 64, okF: 0.9 }, until: 64, uf: 0.95, cam: [780, 420, 1.4] });
      // équations
      add({ s: 66, f: 0.3, tab: "Insertion", go: () => W.tabs.Insertion, cam: [1000, 200, 1.7] });
      add({ s: 67, f: 0.3, go: () => el.eq });
      add({ s: 68, f: 0.4, go: () => at(tEq + 0.5, eq), cam: [760, 640, 1.35] });
      add({ s: 69, f: 0.1, go: () => el.eq, cam: [1000, 330, 1.4], menu: { items: ["<b>Aire d’un cercle</b><br><i style='font-family:serif;font-size:20px'>A = πr²</i>", "<b>Théorème de Pythagore</b><br><i style='font-family:serif;font-size:20px'>a² + b² = c²</i>", "<b>Formule quadratique</b><br><i style='font-family:serif;font-size:20px'>x = (−b ± √(b² − 4ac)) / 2a</i>", "-", "&pi; Insérer une nouvelle équation"], hl: 1, hlAt: 69, hlF: 0.55, pick: true, w: 340, dx: -200 }, until: 69, uf: 0.65 });
      add({ s: 69, f: 0.85, go: () => at(tPy + 0.3, eq), clicks: 0, cam: [760, 640, 1.35] });
      add({ s: 71, f: 0.1, keys: ["Puissance", "x", "^", "2"] });
      SC.beats(E, W, L, { last: 71 });
      st(0);
      SC.cursorModes(E, W.cursor, [[0, "arrow"], [S(11, 0.1), "cross"], [S(11, 1) + 0.2, "arrow"], [S(57, 0.0), "cross"], [S(57, 0.4), "arrow"]]);
      // ---------------- cartes
      const pos = { left: "40px", right: "auto", top: "700px", width: "460px" }, posR = { left: "auto", right: "40px", top: "60px", width: "460px" };
      E.card(`Insertion › Images<small>« Ce périphérique » : une image de l’ordinateur. « Images en ligne » : depuis Internet.</small>`, S(3, 0.3), S(5, 1) + 0.2, posR);
      E.card(`Insertion › Formes<small>Choisissez la forme, puis cliquez-glissez dans le document.</small>`, S(9, 0.3), S(11, 1) + 0.2, posR);
      E.card(`Format de l’image<small>Cet onglet apparaît quand l’image est sélectionnée.</small>`, S(14, 0), S(14, 1) + 0.2, posR);
      [[17, "Carré", "Le texte entoure l’image en carré."], [19, "Rapproché", "Le texte suit au plus près la forme de l’image."], [21, "Devant le texte (sans habillage)", "Le texte ne s’adapte pas : l’image passe par-dessus."], [23, "Haut et bas", "Le texte seulement au-dessus et en dessous."], [25, "Aligné sur le texte", "L’image se déplace avec le texte, comme une lettre."]]
        .forEach(([s, a, b], i, arr) => E.card(`${a}<small>${b}</small>`, S(s, 0), i + 1 < arr.length ? S(arr[i + 1][0], 0) - 0.1 : S(26, 1) + 0.2, pos));
      E.card(`Format › Aligner<small>À gauche, centré ou à droite de la page.</small>`, S(30, 0.1), S(30, 1) + 0.2, pos);
      E.card(`Ombre, bordure, rotation<small>Format › Effets ; pour pivoter, faites tourner la poignée &#10227; au-dessus de l’image.</small>`, S(37, 0.1), S(38, 1) + 0.2, pos);
      E.card(`Insertion › En-tête ou Pied de page<small>Choisissez un style, puis tapez votre texte.</small>`, S(41, 0), S(42, 1) + 0.2, posR);
      E.card(`Double-clic<small>Double-cliquez en haut de la page (en-tête) ou en bas (pied de page) pour les modifier.</small>`, S(43, 0), S(45, 1), posR);
      E.card(`Numéros de page, date, image<small>Dans l’onglet En-tête et pied de page.</small>`, S(48, 0), S(48, 1) + 0.2, posR);
      E.card(`Quitter<small>Double-cliquez dans le corps du document.</small>`, S(49, 0.3), S(49, 1) + 0.2, posR);
      E.card(`Supprimer l’en-tête<small>Insertion › En-tête › Supprimer l’en-tête (de même pour le pied de page).</small>`, S(53, 0.1), S(53, 1) + 0.2, posR);
      E.card(`Insertion › Zone de texte<small>Un cadre de texte que l’on peut déplacer et redimensionner.</small>`, S(56, 0), S(58, 1) + 0.2, posR);
      E.card(`Insertion › Lettrine<small>Une grande première lettre, dans le texte ou dans la marge.</small>`, S(62, 0), S(64, 1) + 0.2, posR);
      E.card(`Insertion › Équation<small>Une équation prédéfinie ou la vôtre.</small>`, S(67, 0), S(69, 1) + 0.2, posR);
      E.card(`Astuce<div style="margin-top:10px;font-size:24px;line-height:1.6">x<b>^</b>2 → x²<br><b>\\frac</b> → fraction</div>`, S(70, 0), 999, posR);
    }
  });
})();
