/* Leçon animée « La barre des tâches et les paramètres de Windows » (code-barres 2002, vidéo vid4). */
(function () {
  const T = window.T["2002"];
  const GEAR = `<svg viewBox="0 0 52 52" width="52" height="52"><rect width="52" height="52" rx="12" fill="#5a6b80"/><g transform="translate(26 26)" fill="none" stroke="#fff" stroke-width="4">
    <circle r="7"/><path d="M0-16v5M0 11v5M-16 0h5M11 0h5M-11-11l3.5 3.5M7.5 7.5L11 11M-11 11l3.5-3.5M7.5-7.5L11-11"/></g></svg>`;
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "La barre des tâches"], [1, "Clic droit"], [2, "Paramètres"], [3, "Masquer automatiquement"], [4, "Mode tablette"],
            [5, "Zone de notification"], [8, "Notifications"], [10, "Icônes de la barre des tâches"], [11, "Lancer un programme"],
            [16, "Mode sombre ou clair"], [22, "Date et heure"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = E.desktop(E.set(), 1920, 1080);          // coordonnées du bureau : 1600 x 900
      const cur = d.cursor, tb = d.taskbar, root = d.root;
      const P = el => SC.pos(el, root);
      // mode sombre (styles propres à cette leçon)
      const css = document.createElement("style");
      css.textContent = `.wnd.dk .tb{background:#202020;color:#fff}.wnd.dk .settings{background:#202020;color:#fff}.wnd.dk .settings .nav div{color:#ddd}.wnd.dk .settings .nav div.on{background:#2d2d2d;color:#fff}.wnd.dk .settings .grp{background:#2b2b2b;box-shadow:0 0 0 1px #333}.wnd.dk .settings .opt{border-color:#333}.wnd.dk .pg{background:#202020!important}
        .settings .opt .cb{margin-left:auto;min-width:150px;height:36px;border:1px solid #c8ced8;border-radius:6px;line-height:34px;padding:0 12px;background:#fff;color:#1b2330;font-size:16px}
        .settings .opt .btnw{margin-left:auto;height:36px;line-height:36px;padding:0 20px;border-radius:6px;background:#1c79d8;color:#fff;font-size:16px}
        .settings .opt.lnk{color:#1c64c8;font-weight:600}.settings .grp .hd.hl{background:#eef4fc}.wnd.dk .settings .grp .hd.hl{background:#3a3a3a}`;
      document.head.appendChild(css);
      // ---------------- fabriques : fenêtre Paramètres, pages, menu Démarrer
      const NAV = ["Système", "Bluetooth et appareils", "Réseau et Internet", "Personnalisation", "Applications", "Comptes", "Heure et langue", "Accessibilité"];
      const mkSet = navOn => {
        const w = E.makeWindow(d.layer, "Paramètres", { explorer: false });
        Object.assign(w.style, { left: "170px", top: "60px", width: "1260px", height: "740px" });
        w.body.innerHTML = `<div class="settings"><div class="nav">${NAV.map((n, i) => `<div${i === navOn ? ' class="on"' : ""}>${n}</div>`).join("")}</div><div class="main" style="position:relative"></div></div>`;
        w.nav = [...w.querySelectorAll(".nav div")]; w.main = w.querySelector(".main");
        return w;
      };
      const page = (w, html, a, b) => { const p = $("div", "abs pg", w.main, { inset: "0", padding: "26px 30px", background: "#f3f5f9" }); p.innerHTML = html; if (a != null) E.show(p, a, b, 0.2); return p; };
      const grps = (title, list) => `<h2>${title}</h2>` + list.map(n => `<div class="grp"><div class="hd">${n}</div></div>`).join("");
      const APPS = [["Edge", "#1f8fd8"], ["Word", "#2b579a"], ["Excel", "#1d6f42"], ["PowerPoint", "#c43e1c"], ["Courrier", "#3a7bd5"], ["Calendrier", "#2e86de"],
        ["Photos", "#3aa0f5"], ["Paramètres", ""], ["Calculatrice", "#5a6b80"], ["Horloge", "#7a5cd6"], ["Bloc-notes", "#4d8fcc"], ["Explorateur", "#f4b83a"]];
      const mkStart = (a, b) => {
        const sm = $("div", "startmenu", d.over);
        sm.innerHTML = `<div class="search">Rechercher des applications, des paramètres et des documents</div><div class="ttl">Épinglé</div><div class="grid">${
          APPS.map(([n, c]) => `<div>${c ? `<b style="background:${c}"></b>` : `<b style="background:none">${GEAR}</b>`}${n}</div>`).join("")}</div>`;
        E.show(sm, a, b, 0.2); sm.gear = sm.querySelectorAll(".grid div")[7]; sm.srch = sm.querySelector(".search");
        return sm;
      };
      const startBtn = d.apps[0];

      // ================= 1. masquer la barre des tâches (phrases 0 à 4)
      const menu = E.makeMenu(d.over, ["Paramètres de la barre des tâches"]);
      Object.assign(menu.style, { left: "1000px", top: "770px" });
      const rc = S(1, 0.45), pick = S(2, 0.45);
      E.show(menu, rc, pick + 0.15, 0.15);
      E.cls(menu.item(0), "hl", S(2, 0.1), pick + 0.15);
      const w = mkSet(3);
      page(w, `<h2>Personnalisation › Barre des tâches</h2>
          <div class="grp"><div class="hd">Éléments de la barre des tâches</div></div>
          <div class="grp"><div class="hd">Icônes de la zone de notification</div></div>
          <div class="grp"><div class="hd">Comportement de la barre des tâches</div>
            <div class="opt">Alignement de la barre des tâches : Centre</div>
            <div class="opt a1">Masquer automatiquement la barre des tâches en mode bureau<span class="toggle"></span></div>
            <div class="opt a2">Masquer automatiquement la barre des tâches en mode tablette<span class="toggle"></span></div>
            <div class="opt">Afficher mon badge sur les applications de la barre des tâches</div></div>`);
      const openAt = pick + 0.3, closeAt = S(5, 0.05);
      E.show(w, openAt, closeAt, 0.3);
      const o1 = w.querySelector(".a1"), o2 = w.querySelector(".a2");
      const on1 = S(3, 0.7), on2 = S(4, 0.45);
      E.cls(o1, "hl", S(3, 0.35), S(3, 1)); E.cls(o1.querySelector(".toggle"), "on", on1, 999);
      E.cls(o2, "hl", S(4, 0.15), S(4, 1)); E.cls(o2.querySelector(".toggle"), "on", on2, 999);
      // la barre se cache, puis réapparaît quand le pointeur touche le bas de l'écran
      const hideA = on1 + 0.4, peek = S(3, 1) + 0.2, back = S(5, 0);
      E.anim([[0, 0], [hideA, 0], [hideA + 0.4, 1, 0.4], [peek, 1], [peek + 0.3, 0, 0.3], [peek + 1.2, 0], [peek + 1.5, 1, 0.3], [back, 1], [back + 0.3, 0, 0.3]],
        v => { tb.style.transform = `translateY(${v * 58}px)`; });

      // ================= 2. zone de notification (phrases 5 à 10)
      const sm1 = mkStart(S(6, 0.25), S(6, 0.75) + 0.6);
      E.cls(sm1.gear, "hl", S(6, 0.55), 999);
      const w2 = mkSet(0);
      E.show(w2, S(6, 0.75) + 0.4, S(11, 0.15), 0.3);
      E.cls(w2.nav[0], "hl", S(7, 0.3), S(7, 1));
      page(w2, grps("Système", ["Écran", "Son", "Notifications et actions", "Alimentation et batterie", "Stockage", "Multitâche", "Presse-papiers"]));
      const nItem = w2.main.querySelectorAll(".hd")[2];
      E.cls(nItem, "hl", S(8, 0.3), S(8, 0.6));
      const tNot = S(8, 0.6), tIco = S(10, 0.55);
      const pN = page(w2, `<h2>Système › Notifications et actions</h2>
        <div class="grp"><div class="opt" style="padding-left:22px">Notifications<span class="toggle on"></span></div>
          <div class="opt" style="padding-left:22px">Durée d’affichage des notifications<span class="cb du">5 secondes</span></div></div>
        <div class="grp"><div class="hd" style="font-weight:600">Notifications des applications</div>
          ${["Microsoft Edge", "Courrier", "Calendrier", "Photos", "Microsoft Store"].map((n, i) => `<div class="opt na${i}">${n}<span class="toggle on"></span></div>`).join("")}</div>
        <div class="grp"><div class="opt lnk" style="padding-left:22px">Sélectionner les icônes à afficher dans la barre des tâches &#8250;</div></div>`, tNot, S(11, 0.15));
      const tgPhotos = pN.querySelector(".na3 .toggle"), du = pN.querySelector(".du"), lnk = pN.querySelector(".lnk");
      const tOff = S(9, 0.4), tDur = S(9, 0.8);
      E.track(t => { tgPhotos.classList.toggle("on", t < tOff); const v = t >= tDur ? "7 secondes" : "5 secondes"; if (du.textContent !== v) du.textContent = v; });
      E.cls(pN.querySelector(".na3"), "hl", S(9, 0.25), S(9, 0.6));
      E.cls(lnk, "hl", S(10, 0.2), tIco);
      const durMenu = E.makeMenu(d.over, ["5 secondes", "7 secondes", "15 secondes", "30 secondes", "1 minute"]);
      const pI = page(w2, `<h2>Barre des tâches › Icônes de la zone de notification</h2><div class="grp">
        ${[["Réseau", 1], ["Volume", 1], ["Batterie", 1], ["OneDrive", 0], ["Bluetooth", 0]].map(([n, on], i) => `<div class="opt ic${i}" style="padding-left:22px">${n}<span class="toggle${on ? " on" : ""}"></span></div>`).join("")}</div>`, tIco, S(11, 0.15));
      const tOne = S(10, 0.85);
      E.cls(pI.querySelector(".ic3 .toggle"), "on", tOne, 999); E.cls(pI.querySelector(".ic3"), "hl", S(10, 0.7), S(10, 1));
      const tray = tb.querySelector(".tray"); const one = $("i", "", tray); one.innerHTML = '<svg viewBox="0 0 24 24" width="22" height="22"><path d="M6.5 18a4.5 4.5 0 0 1-.6-9 6 6 0 0 1 11.4 1.6A3.8 3.8 0 0 1 17.5 18z" fill="#0f6cbd"/></svg>'; tray.insertBefore(one, tray.children[1]); E.show(one, tOne + 0.2, 999, 0.3);

      // ================= 3. lancer un programme (phrases 11 à 15)
      const sm2 = mkStart(S(12, 0.45), S(15, 0.55));
      const query = "Calculatrice";
      E.track(t => { const a = S(13, 0.15), b = S(13, 0.75); const n = t < a ? -1 : Math.round(query.length * Math.min(1, (t - a) / (b - a))); const v = n < 0 ? "Rechercher des applications, des paramètres et des documents" : query.slice(0, n) + (t < b + 0.3 ? "|" : ""); if (sm2.srch.textContent !== v) { sm2.srch.textContent = v; sm2.srch.style.color = n < 0 ? "#8a94a6" : "#1b2330"; } });
      const res = $("div", "abs", sm2, { left: "40px", right: "40px", top: "100px", bottom: "30px", background: "rgba(243,246,251,1)" });
      res.innerHTML = `<div style="font-weight:600;margin-bottom:14px">Meilleur résultat</div><div class="best" style="display:flex;align-items:center;gap:18px;padding:16px;border-radius:8px;font-size:20px"><b style="width:56px;height:56px;border-radius:10px;background:#5a6b80;display:inline-block"></b><div>Calculatrice<div style="font-size:15px;color:#667386">Application</div></div></div>
        <div style="font-weight:600;margin:24px 0 10px">Applications</div><div style="padding:8px 16px">Horloge</div><div style="padding:8px 16px">Calendrier</div>`;
      E.show(res, S(13, 0.45), S(15, 0.55), 0.15);
      const best = res.querySelector(".best"); E.track(t => { best.style.background = t >= S(14, 0.3) ? "#dde8f7" : ""; });
      const calc = E.makeWindow(d.layer, "Calculatrice", { explorer: false });
      Object.assign(calc.style, { left: "560px", top: "110px", width: "420px", height: "600px" });
      calc.body.innerHTML = `<div style="background:#f3f5f9;height:100%;padding:18px"><div style="text-align:right;font-size:58px;padding:30px 10px 20px">0</div><div style="display:grid;grid-template-columns:repeat(4,1fr);gap:4px">${["%", "CE", "C", "⌫", "7", "8", "9", "×", "4", "5", "6", "−", "1", "2", "3", "+", "±", "0", ",", "="].map(k => `<div style="height:62px;line-height:62px;text-align:center;background:${k === "=" ? "#1c79d8" : "#fff"};color:${k === "=" ? "#fff" : "#1b2330"};border-radius:6px;font-size:22px">${k}</div>`).join("")}</div></div>`;
      const tCalc = S(15, 0.6);
      E.show(calc, tCalc, S(16, 0.5), 0.3);

      // ================= 4. mode sombre ou clair (phrases 16 à 21)
      const sm3 = mkStart(S(18, 0.3), S(18, 0.85) + 0.4);
      E.cls(sm3.gear, "hl", S(18, 0.7), 999);
      const w3 = mkSet(0);
      const tW3 = S(18, 0.9), tDark = S(21, 0.68);
      E.show(w3, tW3, S(22, 0.15), 0.3);
      page(w3, grps("Système", ["Écran", "Son", "Notifications et actions", "Alimentation et batterie", "Stockage", "Multitâche"]));
      E.track(t => { const n = t >= S(19, 0.6) ? 3 : 0; w3.nav.forEach((x, i) => x.classList.toggle("on", i === n)); });
      const pP = page(w3, grps("Personnalisation", ["Arrière-plan", "Couleurs", "Thèmes", "Écran de verrouillage", "Démarrer", "Barre des tâches"]), S(19, 0.6), S(22, 0.15));
      const colItem = pP.querySelectorAll(".hd")[1]; E.cls(colItem, "hl", S(20, 0.4), S(20, 0.7));
      const pC = page(w3, `<h2>Personnalisation › Couleurs</h2><div class="grp"><div class="opt cm" style="padding-left:22px">Choisir votre mode<span class="cb mode">Clair</span></div>
        <div class="opt" style="padding-left:22px">Effets de transparence<span class="toggle on"></span></div><div class="opt" style="padding-left:22px">Couleur d’accentuation<span class="cb">Automatique</span></div></div>
        <div class="grp"><div class="hd">Couleurs récentes</div><div style="display:flex;gap:10px;padding:0 22px 20px">${["#1c79d8", "#c43e1c", "#1e7a3c", "#7a5cd6", "#d9822b", "#5a6b80"].map(c => `<i style="width:44px;height:44px;border-radius:6px;background:${c}"></i>`).join("")}</div></div>`, S(20, 0.7), S(22, 0.15));
      const mode = pC.querySelector(".mode");
      E.track(t => { const v = t >= tDark ? "Sombre" : "Clair"; if (mode.textContent !== v) mode.textContent = v; });
      E.cls(pC.querySelector(".cm"), "hl", S(21, 0.1), S(21, 0.8));
      const modeMenu = E.makeMenu(d.over, ["Clair", "Sombre", "Personnalisé"]);
      // tout passe en sombre
      E.track(t => {
        const dk = t >= tDark;
        if (tb._dk === dk) return; tb._dk = dk;
        [w3, w4].forEach(x => x.classList.toggle("dk", dk));
        tb.style.background = dk ? "rgba(32,32,32,.94)" : ""; tb.querySelector(".clock").style.color = dk ? "#fff" : "";
      });

      // ================= 5. date et heure (phrases 22 à 26)
      const sm4 = mkStart(S(23, 0.3), S(23, 0.85) + 0.4);
      E.cls(sm4.gear, "hl", S(23, 0.7), 999);
      const w4 = mkSet(0);
      const tW4 = S(23, 0.95), tClose = S(26, 0.55);
      E.show(w4, tW4, tClose, 0.3);
      page(w4, grps("Système", ["Écran", "Son", "Notifications et actions", "Alimentation et batterie", "Stockage", "Multitâche"]));
      E.track(t => { const n = t >= S(24, 0.35) ? 6 : 0; w4.nav.forEach((x, i) => x.classList.toggle("on", i === n)); });
      const pT = page(w4, grps("Heure et langue", ["Date et heure", "Langue et région", "Saisie", "Voix"]), S(24, 0.35), tClose);
      E.cls(pT.querySelector(".hd"), "hl", S(24, 0.6), S(24, 0.85));
      const pD = page(w4, `<h2>Heure et langue › Date et heure</h2><div class="grp"><div class="opt" style="padding-left:22px;font-size:26px;font-weight:600;height:80px"><span class="now">14:05 · mardi 24 novembre 2026</span></div>
        <div class="opt au" style="padding-left:22px">Régler l’heure automatiquement<span class="toggle"></span></div>
        <div class="opt" style="padding-left:22px">Fuseau horaire<span class="cb">(UTC+01:00) Niamey</span></div>
        <div class="opt md" style="padding-left:22px">Régler manuellement la date et l’heure<span class="btnw">Modifier</span></div></div>`, S(24, 0.85), tClose);
      const tAuto = S(25, 0.12), tMod = S(25, 0.3), tA = S(25, 0.5), tB = S(25, 0.66), tOk = S(25, 0.88);
      const auTg = pD.querySelector(".au .toggle"); E.track(t => { auTg.classList.toggle("on", t < tAuto); });
      E.cls(pD.querySelector(".md"), "hl", tMod - 0.3, tMod + 0.3);
      const dlg = $("div", "abs", d.over, { left: "560px", top: "240px", width: "480px", background: "#f9fafc", borderRadius: "10px", boxShadow: "0 20px 60px rgba(0,0,0,.35)", padding: "26px 30px", fontSize: "18px", color: "#1b2330" });
      dlg.innerHTML = `<div style="font-size:24px;font-weight:600;margin-bottom:20px">Modifier la date et l’heure</div>Date<div class="cb dd" style="border:1px solid #c8ced8;border-radius:6px;height:42px;line-height:40px;padding:0 14px;margin:6px 0 16px;background:#fff">24/11/2026</div>Heure<div class="cb hh" style="border:1px solid #c8ced8;border-radius:6px;height:42px;line-height:40px;padding:0 14px;margin:6px 0 22px;background:#fff">14:05</div><div style="text-align:right"><span class="ok" style="display:inline-block;padding:8px 30px;border-radius:6px;background:#1c79d8;color:#fff">OK</span> <span style="display:inline-block;padding:8px 20px;border-radius:6px;background:#e4e8ee">Annuler</span></div>`;
      E.show(dlg, tMod + 0.2, tOk + 0.2, 0.2);
      const ddEl = dlg.querySelector(".dd"), hhEl = dlg.querySelector(".hh"), okEl = dlg.querySelector(".ok"), nowEl = pD.querySelector(".now"), clk = tb.querySelector(".clock");
      E.track(t => {
        const dv = t >= tA ? "25/11/2026" : "24/11/2026", hv = t >= tB ? "15:30" : "14:05";
        if (ddEl.textContent !== dv) ddEl.textContent = dv; if (hhEl.textContent !== hv) hhEl.textContent = hv;
        ddEl.style.boxShadow = t >= tA - 0.3 && t < tA + 0.3 ? "0 0 0 3px #d9822b" : ""; hhEl.style.boxShadow = t >= tB - 0.3 && t < tB + 0.3 ? "0 0 0 3px #d9822b" : "";
        const done = t >= tOk; const c = done ? "15:30<br>25/11/2026" : "14:05<br>24/11/2026"; if (clk._v !== c) { clk._v = c; clk.innerHTML = c; nowEl.textContent = done ? "15:30 · mercredi 25 novembre 2026" : "14:05 · mardi 24 novembre 2026"; }
      });
      E.cls(okEl, "hl", tOk - 0.3, tOk + 0.1);

      // ---------------- positions des menus déroulants (calculées sur la mise en page)
      const [dx, dy] = SC.corner(du, root); Object.assign(durMenu.style, { left: dx + "px", top: dy + 40 + "px" });
      E.show(durMenu, S(9, 0.62), tDur + 0.1, 0.15); E.cls(durMenu.item(1), "hl", S(9, 0.7), tDur + 0.1);
      const [mx, my] = SC.corner(mode, root); Object.assign(modeMenu.style, { left: mx + "px", top: my + 40 + "px" });
      E.show(modeMenu, S(21, 0.35), tDark + 0.1, 0.15); E.cls(modeMenu.item(1), "hl", S(21, 0.5), tDark + 0.1);

      // ---------------- curseur
      const K = [[0, 900, 450], [S(1, 0.05), 900, 450]];
      const go = (t, target, click, dur) => { const [x, y] = Array.isArray(target) ? target : P(target); K.push([t - 0.05, x, y, dur || 0.7], [t, x, y]); if (click !== false) E.click(d.over, t, x, y); };
      go(rc, [1000, 872]); go(pick, [1100, 795]);
      go(on1, o1.querySelector(".toggle"));
      go(peek + 1.0, [1000, 895], false); go(peek + 1.4, [1000, 700], false, 0.4);
      go(on2, o2.querySelector(".toggle"));
      go(S(5, 0.3), [1436, 869], false);
      go(S(6, 0.25), startBtn); go(S(6, 0.75), sm1.gear);
      go(S(7, 0.4), w2.nav[0]);
      go(S(8, 0.5), nItem);
      go(tOff, tgPhotos); go(S(9, 0.6), du); go(tDur, durMenu.item(1), true, 0.4);
      go(S(10, 0.5), lnk); go(tOne, pI.querySelector(".ic3 .toggle"));
      go(S(11, 0.1), w2.btn("close"));
      go(S(12, 0.45), startBtn);
      go(S(13, 0.1), sm2.srch, false);
      go(S(14, 0.3), best, false); go(S(15, 0.45), best);
      go(S(17, 0.5), [800, 500], false);
      go(S(18, 0.3), startBtn); go(S(18, 0.85), sm3.gear);
      go(S(19, 0.6), w3.nav[3]); go(S(20, 0.65), colItem);
      go(S(21, 0.3), mode); go(tDark, modeMenu.item(1), true, 0.4);
      go(S(22, 0.1), w3.btn("close"));
      go(S(23, 0.3), startBtn); go(S(23, 0.85), sm4.gear);
      go(S(24, 0.35), w4.nav[6]); go(S(24, 0.8), pT.querySelector(".hd"));
      go(tAuto, auTg); go(tMod, pD.querySelector(".md .btnw"));
      go(tA, ddEl, true, 0.4); go(tB, hhEl, true, 0.4); go(tOk, okEl, true, 0.5);
      go(S(26, 0.5), w4.btn("close"));
      go(S(26, 0.9), [1000, 600], false);
      E.move(cur, K.concat([[999, K[K.length - 1][1], K[K.length - 1][2]]]));
      E.ring(d.over, 1436, 869, 70, S(5, 0.2), S(5, 1) + 0.2);      // zone de notification
      E.ring(d.over, 800, 869, 60, S(0, 0.3), S(0, 1));

      // ---------------- caméra (coordonnées du bureau x 1,2)
      E.camera([[0, 800, 450, 1], [S(0, 0.2), 800, 450, 1], [S(1, 0.2), 1050, 760, 1.6, 0.8], [S(2, 1), 1050, 760, 1.6],
        [S(3, 0.1), 900, 480, 1.25, 0.8], [S(4, 1), 900, 480, 1.25], [S(5, 0.1), 1380, 800, 1.8, 0.8], [S(5, 1), 1380, 800, 1.8],
        [S(6, 0.15), 800, 450, 1, 0.7], [S(8, 0.4), 800, 450, 1], [S(8, 0.8), 850, 430, 1.2, 0.7], [S(10, 1), 850, 430, 1.2],
        [S(11, 0.4), 800, 450, 1, 0.7], [S(13, 0), 800, 450, 1], [S(13, 0.3), 800, 400, 1.25, 0.6], [S(15, 0.4), 800, 400, 1.25], [S(15, 0.8), 800, 450, 1, 0.6],
        [S(20, 0.6), 800, 450, 1], [S(21, 0.1), 850, 350, 1.3, 0.7], [S(21, 1), 850, 350, 1.3], [S(22, 0.3), 800, 450, 1, 0.6],
        [S(24, 0.9), 800, 450, 1], [S(25, 0.2), 800, 420, 1.2, 0.6], [S(25, 1), 800, 420, 1.2], [S(26, 0.3), 800, 450, 1, 0.6]].map(k => [k[0], k[1] * 1.2, k[2] * 1.2, k[3], k[4]]));

      // ---------------- cartes
      const L = { left: "40px", right: "auto", width: "440px" };
      E.card(`La barre des tâches<small>En bas de l’écran : bouton Démarrer, applications, zone de notification et horloge.</small>`, S(0, 0.1), S(0, 1) + 0.2, { width: "420px" });
      E.card(`Masquer automatiquement<div style="display:flex;align-items:center;gap:18px;margin-top:18px"><span class="toggle on" style="transform:scale(1.4);margin:8px"></span>
        <small style="margin:0">La barre se cache et réapparaît quand le pointeur touche le bas de l’écran.</small></div>`, S(3, 0.5), S(3, 1) + 1.4, { left: "40px", right: "auto", width: "460px" });
      E.card(`Mode tablette<small>Pour les appareils à écran tactile.</small>`, S(4, 0.05), S(4, 1) + 0.2, { left: "40px", right: "auto", width: "340px" });
      E.card(`Démarrer › Paramètres<div style="display:flex;gap:16px;align-items:center;margin-top:16px">${GEAR.replace(/width="52" height="52"/, 'width="80" height="80"')}
        <small style="margin:0">L’icône en forme d’engrenage ouvre les Paramètres.</small></div>`, S(6, 0.6), S(7, 1), { width: "420px" });
      E.card(`Notifications et actions<small>Activez ou coupez les notifications de chaque application et réglez leur durée d’affichage.</small>`, S(9, 0), S(9, 1) + 0.2, L);
      E.card(`Icônes de la zone de notification<small>Choisissez les icônes affichées près de l’horloge.</small>`, S(10, 0.5), S(10, 1) + 0.3, L);
      E.card(`Lancer un programme<small>Démarrer, tapez son nom, puis cliquez sur le résultat.</small>`, S(11, 0.2), S(13, 0.3), { width: "420px" });
      E.card(`Mode sombre ou clair<small>Paramètres › Personnalisation › Couleurs › Choisir votre mode.</small>`, S(16, 0.1), S(18, 0.2), { width: "440px" });
      E.card(`Mode sombre activé<small>Fenêtres et barre des tâches passent en sombre.</small>`, S(21, 0.75), S(21, 1) + 0.4, L);
      E.card(`Date et heure<small>Paramètres › Heure et langue › Date et heure.</small>`, S(22, 0.1), S(24, 0.3), { width: "420px" });
      E.card(`Nouvelle date et heure<small>L’horloge de la barre des tâches est à jour : 15:30, 25/11/2026.</small>`, S(25, 0.92), 999, L);
    }
  });
})();
