/* Leçon animée « Créer un dossier sur le bureau » (code-barres 2025, texte de la vidéo vid5). */
(function () {
  const T = window.T["2025"];
  const FOLDER = s => `<svg viewBox="0 0 52 42" width="${s}" height="${s * 0.8}"><path d="M2 8 a4 4 0 0 1 4-4 h14 l5 5 h21 a4 4 0 0 1 4 4 v25 a4 4 0 0 1-4 4 H6 a4 4 0 0 1-4-4z" fill="#f4b83a"/>
    <path d="M2 15 h48 v22 a4 4 0 0 1-4 4 H6 a4 4 0 0 1-4-4z" fill="#ffd45e"/></svg>`;
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Créer un dossier"], [2, "Clic droit › Nouveau"], [6, "Dossier"], [9, "Renommer"], [11, "Copier et coller"], [15, "Sélectionner des fichiers"],
      [18, "Touche Maj (Shift)"], [20, "Touche Ctrl"], [21, "Supprimer"], [27, "Vider la corbeille"], [28, "Arrêter l’ordinateur"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {});
      E.track(t => d.led.classList.toggle("on", t < S(31, 0.55) + 1.6));
      const D = E.desktop(d.screen, 1076, 605);
      const cur = D.cursor;

      // ---------------- menus : contextuel puis sous-menu « Nouveau »
      const X = 820, Y = 300;
      const m = E.makeMenu(D.over, ["Affichage", "Trier par", "Actualiser", "-", "Coller", "Nouveau  ›", "-", "Paramètres d’affichage", "Personnaliser"]);
      Object.assign(m.style, { left: X + "px", top: Y + "px" });
      const tMenu = S(2, 0.55), tHover = S(4, 0.5), tFold = S(7, 0.6);
      E.show(m, tMenu, tFold + 0.1, 0.12);
      E.cls(m.item(4), "hl", tHover - 0.2, tFold + 0.1);
      const sub = E.makeMenu(D.over, ["Dossier", "Raccourci", "-", "Document texte", "Document Microsoft Word", "Feuille de calcul Microsoft Excel"]);
      const [, iy] = SC.corner(m.item(4), D.root);
      Object.assign(sub.style, { left: (X + m.offsetWidth - 6) + "px", top: (iy - 8) + "px" });
      E.show(sub, S(5, 0.2), tFold + 0.1, 0.15);
      E.cls(sub.item(0), "hl", S(7, 0.2), tFold + 0.1);
      sub.item(0).innerHTML = `<span style="display:inline-flex;align-items:center;gap:10px">${FOLDER(26)}Dossier</span>`;

      // ---------------- nouveau dossier sur le bureau
      const f = $("div", "abs", D.layer, { left: (X - 10) + "px", top: (Y - 10) + "px", width: "120px", textAlign: "center", color: "#fff", fontSize: "16px" });
      f.innerHTML = `<div style="display:flex;justify-content:center">${FOLDER(70)}</div><div class="nm" style="display:inline-block;margin-top:4px;padding:1px 4px;border-radius:2px"></div>`;
      const nm = f.querySelector(".nm");
      E.show(f, tFold + 0.1, 999, 0.25);
      const tType = S(10, 0.2), tEnd = S(10, 0.65), tEnter = S(10, 0.8);
      E.track(t => {
        const editing = t < tEnter;
        const name = t < tType ? "Nouveau dossier" : "Mes cours".slice(0, Math.round(9 * Math.min(1, (t - tType) / (tEnd - tType))));
        const html = editing ? `<span style="background:${t < tType ? "#0a64c8" : "transparent"}">${name}</span>${t >= tType ? '<span style="display:inline-block;width:2px;height:17px;background:#111;vertical-align:-3px"></span>' : ""}` : name;
        if (nm._h !== html) { nm.innerHTML = html; nm._h = html; }
        nm.style.background = editing ? "#fff" : "transparent";
        nm.style.color = editing ? "#111" : "#fff";
        nm.style.boxShadow = editing ? "0 0 0 1px #326fbf" : "none";
        nm.style.textShadow = editing ? "none" : "0 1px 3px rgba(0,0,0,.7)";
      });

      // ---------------- curseur
      const [nx, ny] = SC.pos(m.item(4), D.root), [dx, dy] = SC.pos(sub.item(0), D.root);
      SC.tour(E, D.root, D.over, cur, [[0, [600, 600], 0], [S(1, 0.5), [600, 600], 0], [tMenu - 0.05, [X, Y], 1.0, 1],
        [tHover, [nx, ny], 0.8], [S(6, 0.6), [nx, ny], 0], [S(7, 0.3), [dx, dy], 0.6], [tFold - 0.05, [dx, dy], 0, 1], [S(8, 0.6), [X + 220, Y + 200], 0.8]]);
      E.ring(D.over, X + 50, Y + 40, 120, S(1, 0.2), S(1, 1));

      // =====================================================================
      // 2. Explorateur de fichiers (copier / coller, sélection, suppression)
      // =====================================================================
      if (!document.getElementById("xpcss")) {
        const st = document.createElement("style"); st.id = "xpcss";
        st.textContent = `
.xp { position:absolute; background:#fff; border-radius:10px; overflow:hidden; box-shadow:0 24px 60px rgba(0,0,0,.32),0 0 0 1px rgba(0,0,0,.1); font-family:"Segoe UI",Roboto,Arial,sans-serif; color:#1b1b1b; }
.xp .xt { height:44px; background:#e9eef5; display:flex; align-items:flex-end; padding-left:10px; }
.xp .tab { height:36px; background:#f9fafb; border-radius:8px 8px 0 0; display:flex; align-items:center; gap:10px; padding:0 14px; font-size:15px; min-width:220px; }
.xp .tab svg { width:20px; height:20px; }
.xp .wb { margin-left:auto; display:flex; height:44px; align-self:flex-start; }
.xp .wb span { width:58px; display:flex; align-items:center; justify-content:center; font-size:18px; color:#333; }
.xp .wb span.hl { background:#c42b1c; color:#fff; }
.xp .nv { height:50px; background:#f9fafb; display:flex; align-items:center; gap:14px; padding:0 14px; font-size:20px; color:#5f6b7a; }
.xp .ad { flex:1; height:34px; border-radius:6px; background:#fff; box-shadow:0 0 0 1px #dfe3ea; display:flex; align-items:center; gap:8px; padding:0 12px; font-size:16px; color:#1b1b1b; }
.xp .ad svg { width:20px; height:20px; }
.xp .sr { width:250px; height:34px; border-radius:6px; background:#fff; box-shadow:0 0 0 1px #dfe3ea; font-size:15px; color:#8a94a6; line-height:34px; padding-left:12px; }
.xp .cm { height:50px; background:#f9fafb; border-bottom:1px solid #e5e8ed; display:flex; align-items:center; gap:22px; padding:0 18px; font-size:15px; color:#1b1b1b; }
.xp .cm svg { width:22px; height:22px; display:block; }
.xp .cm i { width:1px; height:26px; background:#dfe3ea; }
.xp .sd { position:absolute; left:0; top:144px; bottom:34px; width:230px; border-right:1px solid #eceef2; padding:10px 8px; }
.xp .sd div { height:38px; display:flex; align-items:center; gap:10px; padding-left:12px; font-size:15px; border-radius:6px; }
.xp .sd div svg { width:22px; height:22px; }
.xp .sd div.on { background:#e5ecf6; }
.xp .sd div.hl { background:#dbe6f4; }
.xp .mn { position:absolute; left:231px; right:0; top:144px; bottom:34px; padding:6px 16px; }
.xp .hdr, .xp .rw { display:grid; grid-template-columns: 1fr 210px 210px 100px; align-items:center; font-size:15px; }
.xp .hdr { height:36px; color:#5f6b7a; border-bottom:1px solid #eceef2; padding-left:10px; }
.xp .rw { height:40px; padding-left:10px; border-radius:4px; }
.xp .rw .n { display:flex; align-items:center; gap:10px; }
.xp .rw .n svg { width:24px; height:24px; }
.xp .rw .g { color:#5f6b7a; }
.xp .rw.sel { background:#cce8ff; box-shadow:inset 0 0 0 1px #99d1ff; }
.xp .rw.hv { background:#e5f3ff; }
.xp .emp { text-align:center; color:#5f6b7a; font-size:16px; margin-top:60px; }
.xp .st { position:absolute; left:0; right:0; bottom:0; height:34px; border-top:1px solid #eceef2; font-size:14px; color:#3b4453; line-height:34px; padding-left:16px; background:#fff; }
.dlg { position:absolute; width:560px; background:#fff; border-radius:10px; box-shadow:0 30px 70px rgba(0,0,0,.35),0 0 0 1px rgba(0,0,0,.1); overflow:hidden; font-family:"Segoe UI",Roboto,Arial,sans-serif; }
.dlg .dt { height:40px; line-height:40px; padding-left:16px; font-size:15px; background:#fff; display:flex; }
.dlg .dt b { margin-left:auto; width:52px; text-align:center; font-weight:400; }
.dlg .dm { padding:14px 24px 22px; font-size:17px; color:#1b1b1b; display:flex; gap:18px; align-items:center; }
.dlg .dm svg { width:56px; height:56px; flex:none; }
.dlg .dm small { display:block; color:#5f6b7a; font-size:14px; margin-top:6px; }
.dlg .db { background:#f3f3f3; padding:16px 22px; display:flex; justify-content:flex-end; gap:12px; }
.dlg .db span { min-width:110px; height:34px; line-height:34px; text-align:center; border-radius:5px; font-size:15px; background:#fdfdfd; box-shadow:0 0 0 1px #d0d4da; }
.dlg .db span.ok { background:#0067c0; color:#fff; box-shadow:none; }
.dlg .db span.hl { filter:brightness(.9); }
.menu div .mi { display:inline-flex; align-items:center; gap:12px; }
.menu div .mi svg { width:20px; height:20px; }
.startmenu .rec { font-weight:600; font-size:18px; margin:30px 0 12px; }
.startmenu .rl { display:grid; grid-template-columns:1fr 1fr; gap:6px 30px; }
.startmenu .rl div { display:flex; align-items:center; gap:12px; font-size:15px; padding:6px 8px; }
.startmenu .rl div svg { width:30px; height:30px; }
.startmenu .ft { position:absolute; left:0; right:0; bottom:0; height:70px; background:rgba(233,237,243,.95); border-top:1px solid #dfe3ea; display:flex; align-items:center; padding:0 46px; border-radius:0 0 12px 12px; }
.startmenu .ft .av { width:38px; height:38px; border-radius:50%; background:#326fbf; color:#fff; font-weight:700; display:flex; align-items:center; justify-content:center; margin-right:12px; }
.startmenu .ft .pw { margin-left:auto; width:46px; height:46px; border-radius:6px; display:flex; align-items:center; justify-content:center; }
.startmenu .ft .pw.hl { background:#dde3ec; }
.off { position:absolute; inset:0; display:flex; flex-direction:column; align-items:center; justify-content:center; gap:26px; color:#fff; font-size:26px; font-family:"Segoe UI",Roboto,Arial,sans-serif; }
.off .dots { width:60px; height:60px; border-radius:50%; border:5px solid rgba(255,255,255,.25); border-top-color:#fff; }
`;
        document.head.appendChild(st);
      }
      const IC = n => E.appIcon(n) || "";
      const FI = n => n.endsWith(".docx") ? IC("Word") : n.endsWith(".xlsx") ? IC("Excel") : n.endsWith(".pptx") ? IC("PowerPoint")
        : n.endsWith(".txt") ? IC("Bloc-notes") : n.endsWith(".jpg") ? IC("Photos") : n.endsWith(".pdf") ? IC("Manuel HELP-ME") : FOLDER(24);
      const TYPE = n => n.endsWith(".docx") ? "Document Microsoft Word" : n.endsWith(".xlsx") ? "Feuille Microsoft Excel" : n.endsWith(".pptx") ? "Présentation PowerPoint"
        : n.endsWith(".txt") ? "Document texte" : n.endsWith(".jpg") ? "Fichier JPG" : n.endsWith(".pdf") ? "Document PDF" : "Dossier de fichiers";
      const GLY = {
        cut: '<svg viewBox="0 0 24 24"><circle cx="6.5" cy="17.5" r="3" stroke="#1b1b1b" stroke-width="1.6" fill="none"/><circle cx="17.5" cy="17.5" r="3" stroke="#1b1b1b" stroke-width="1.6" fill="none"/><path d="M8.5 15.5L18 3M15.5 15.5L6 3" stroke="#1b1b1b" stroke-width="1.6"/></svg>',
        copy: '<svg viewBox="0 0 24 24"><rect x="8" y="7" width="12" height="14" rx="2" stroke="#1b1b1b" stroke-width="1.6" fill="none"/><path d="M5 17V5a2 2 0 0 1 2-2h9" stroke="#1b1b1b" stroke-width="1.6" fill="none"/></svg>',
        paste: '<svg viewBox="0 0 24 24"><rect x="5" y="5" width="14" height="17" rx="2" stroke="#1b1b1b" stroke-width="1.6" fill="none"/><rect x="9" y="3" width="6" height="4" rx="1" fill="#1b1b1b"/></svg>',
        ren: '<svg viewBox="0 0 24 24"><rect x="3" y="8" width="18" height="9" rx="2" stroke="#1b1b1b" stroke-width="1.6" fill="none"/><path d="M14 5v15M12 5h4M12 20h4" stroke="#1b1b1b" stroke-width="1.6"/></svg>',
        share: '<svg viewBox="0 0 24 24"><path d="M14 4l6 6-6 6M20 10H10a6 6 0 0 0-6 6v3" stroke="#1b1b1b" stroke-width="1.6" fill="none"/></svg>',
        del: '<svg viewBox="0 0 24 24"><path d="M4 6h16M9 6V4h6v2M6 6l1 15h10l1-15" stroke="#1b1b1b" stroke-width="1.6" fill="none"/></svg>',
        home: '<svg viewBox="0 0 24 24"><path d="M3 11l9-7 9 7v9h-6v-6H9v6H3z" fill="#1c79d8"/></svg>',
        desk: '<svg viewBox="0 0 24 24"><rect x="2" y="4" width="20" height="13" rx="1.5" fill="#1c79d8"/><rect x="8" y="18" width="8" height="2" fill="#6b7a8f"/></svg>',
      };
      const NAV = [["Accueil", GLY.home], ["Bureau", GLY.desk], ["Téléchargements", IC("Téléchargements")], ["Documents", IC("Documents")], ["Images", IC("Images")],
        ["Musique", IC("Musique")], ["Vidéos", IC("Vidéos")], ["Ce PC", IC("Ce PC")]];
      const xp = $("div", "xp", D.layer, { left: "250px", top: "60px", width: "1100px", height: "740px" });
      xp.innerHTML = `<div class="xt"><div class="tab">${FOLDER(20)}<span class="tt">Documents</span><span style="margin-left:auto;color:#666">&#10005;</span></div><span style="font-size:20px;color:#555;padding:0 14px 8px">+</span>
          <div class="wb"><span>&#8212;</span><span>&#9744;</span><span class="cl">&#10005;</span></div></div>
        <div class="nv"><span>&#8592;</span><span>&#8594;</span><span>&#8593;</span><span>&#8635;</span><div class="ad">${IC("Ce PC")}<span class="ap">› Documents</span></div><div class="sr">&#128269; Rechercher</div></div>
        <div class="cm"><span style="display:flex;align-items:center;gap:8px"><b style="font-size:22px;color:#1c79d8;font-weight:400">+</b>Nouveau ⌄</span><i></i>${GLY.cut}${GLY.copy}${GLY.paste}${GLY.ren}${GLY.share}${GLY.del}<i></i><span>Trier ⌄</span><span>Afficher ⌄</span><span style="margin-left:auto">&#183;&#183;&#183;</span></div>
        <div class="sd">${NAV.map(([n, ic]) => `<div>${ic}${n}</div>`).join("")}</div>
        <div class="mn"></div><div class="st"></div>`;
      const nav = [...xp.querySelectorAll(".sd div")], mn = xp.querySelector(".mn"), stb = xp.querySelector(".st");
      const view = files => {
        const v = $("div", "abs", mn, { left: "16px", right: "16px", top: "6px" });
        v.innerHTML = `<div class="hdr"><span>Nom</span><span>Modifié le</span><span>Type</span><span>Taille</span></div>` +
          files.map(([n, dt, sz]) => `<div class="rw"><span class="n">${FI(n)}${n}</span><span class="g">${dt}</span><span class="g">${TYPE(n)}</span><span class="g">${sz || ""}</span></div>`).join("");
        v.rows = [...v.querySelectorAll(".rw")];
        return v;
      };
      const DOCS = [["CV.docx", "18/11/2026 09:12", "24 Ko"], ["Budget.xlsx", "19/11/2026 16:40", "18 Ko"], ["Exposé.pptx", "20/11/2026 11:05", "1 250 Ko"],
        ["Notes.txt", "21/11/2026 08:30", "2 Ko"], ["Photo-classe.jpg", "22/11/2026 14:18", "860 Ko"], ["Rapport.docx", "23/11/2026 10:02", "36 Ko"]];
      const vDocs = view(DOCS), vDesk = view([["Mes cours", "24/11/2026 14:05"], ["Manuel HELP-ME.pdf", "15/11/2026 09:00", "4 820 Ko"]]);
      const vMes = view([["CV.docx", "24/11/2026 14:07", "24 Ko"]]);
      const emp = $("div", "emp", vMes); emp.textContent = "Ce dossier est vide.";
      // instants
      const tOpen = S(11, 0.35), tRc1 = S(12, 0.3), tCopy = S(12, 0.7), tDesk = S(13, 0.2), tDbl = S(13, 0.75), tRc2 = S(14, 0.25), tPaste = S(14, 0.7);
      const tDocs = S(15, 0.35), tOne = S(16, 0.5), tF1 = S(18, 0.25), tF2 = S(18, 0.8), tC1 = S(20, 0.3), tC2 = S(20, 0.5), tC3 = S(20, 0.7);
      const tSel = S(23, 0.4), tRc3 = S(24, 0.3), tSup = S(24, 0.8), tOui = S(26, 0.05), tGone = S(26, 0.12), tClose = S(26, 0.55);
      E.show(xp, tOpen, tClose + 0.1, 0.25);
      E.cls(D.apps[2], "app-open", tOpen, tClose + 0.1);
      E.track(t => { const k = t < tDesk || t >= tDocs ? 0 : t < tDbl ? 1 : 2; [vDocs, vDesk, vMes].forEach((v, i) => { v.style.opacity = i === k ? 1 : 0; }); });
      E.show(vMes.rows[0], tPaste, 999, 0.2); E.show(emp, 0, tPaste, 0);
      E.track(t => {
        const where = t < tDesk ? "Documents" : t < tDbl ? "Bureau" : t < tDocs ? "Mes cours" : "Documents";
        const ad = where === "Mes cours" ? "› Bureau › Mes cours" : "› " + where;
        const tt = xp.querySelector(".tt"), ap = xp.querySelector(".ap");
        if (tt.textContent !== where) { tt.textContent = where; ap.textContent = ad; }
        nav.forEach((n, i) => n.classList.toggle("on", (where === "Documents" && i === 3) || (where === "Bureau" && i === 1)));
        // sélection dans « Documents »
        const sel = new Set();
        if (t >= tRc1 - 0.05 && t < tDesk) sel.add(0);
        if (t >= tOne && t < tF1) sel.add(1);
        if (t >= tF1 && t < tF2) sel.add(0);
        if (t >= tF2 && t < tC1) [0, 1, 2, 3].forEach(k => sel.add(k));
        if (t >= tC1 && t < S(21, 0)) { sel.add(1); if (t >= tC2) sel.add(4); if (t >= tC3) sel.add(5); }
        if (t >= tSel && t < tGone) sel.add(3);
        vDocs.rows.forEach((r, k) => r.classList.toggle("sel", sel.has(k)));
        vDesk.rows[0].classList.toggle("sel", t >= tDbl - 0.4 && t < tDbl);
        vDocs.rows[3].style.display = t >= tGone ? "none" : "";
        const n = where === "Documents" ? (t >= tGone ? 5 : 6) : where === "Bureau" ? 2 : (t >= tPaste ? 1 : 0);
        const txt = `${n} élément${n > 1 ? "s" : ""}` + (sel.size && where === "Documents" ? `  |  ${sel.size} élément${sel.size > 1 ? "s" : ""} sélectionné${sel.size > 1 ? "s" : ""}` : "");
        if (stb.textContent !== txt) stb.textContent = txt;
      });
      E.cls(nav[1], "hl", tDesk - 0.3, tDesk + 0.2); E.cls(nav[3], "hl", tDocs - 0.3, tDocs + 0.2);

      // menus contextuels
      const mi = (g, l) => `<span class="mi">${g || '<svg viewBox="0 0 24 24"></svg>'}${l}</span>`;
      const fileMenu = (x, y, a, b, hi, tHi) => {
        const m = E.makeMenu(D.over, ["Ouvrir", "Imprimer", "-", "Partager", "Ouvrir avec  ›", "-", "Couper", "Copier", "-", "Créer un raccourci", "Supprimer", "Renommer", "-", "Propriétés"]);
        const g = [null, null, GLY.share, null, GLY.cut, GLY.copy, null, GLY.del, GLY.ren, null];
        [...m.querySelectorAll("div")].forEach((it, k) => { it.innerHTML = mi(g[k], it.textContent); it.style.height = it.style.lineHeight = "38px"; });
        Object.assign(m.style, { left: x + "px", top: y + "px" });
        E.show(m, a, b, 0.12); E.cls(m.item(hi), "hl", tHi, b);
        return m;
      };
      const r0 = SC.pos(vDocs.rows[0].querySelector(".n"), D.root), r3 = SC.pos(vDocs.rows[3].querySelector(".n"), D.root);
      const mCopy = fileMenu(r0[0] + 10, r0[1] + 6, tRc1 + 0.05, tCopy + 0.15, 5, S(12, 0.55));
      const pasteMenu = E.makeMenu(D.over, ["Affichage  ›", "Trier par  ›", "Regrouper par  ›", "Actualiser", "-", "Coller", "Coller le raccourci", "-", "Nouveau  ›", "-", "Propriétés"]);
      [...pasteMenu.querySelectorAll("div")].forEach((it, k) => { it.innerHTML = mi(k === 4 ? GLY.paste : null, it.textContent); it.style.height = it.style.lineHeight = "38px"; });
      const PX = 720, PY = 330;
      Object.assign(pasteMenu.style, { left: PX + "px", top: PY + "px" });
      E.show(pasteMenu, tRc2 + 0.05, tPaste + 0.15, 0.12); E.cls(pasteMenu.item(4), "hl", S(14, 0.5), tPaste + 0.15);
      const mDel = fileMenu(r3[0] + 10, r3[1] - 260, tRc3 + 0.05, tSup + 0.15, 7, S(24, 0.62));

      // boîte de confirmation
      const dialog = (title, msg, icon, a, b, tYes) => {
        const dg = $("div", "dlg", D.over, { left: "520px", top: "300px" });
        dg.innerHTML = `<div class="dt">${title}<b>&#10005;</b></div><div class="dm">${icon}<div>${msg}</div></div><div class="db"><span class="ok">Oui</span><span>Non</span></div>`;
        E.show(dg, a, b, 0.15); E.cls(dg.querySelector(".ok"), "hl", tYes - 0.25, b);
        dg.yes = dg.querySelector(".ok");
        return dg;
      };
      const dg1 = dialog("Supprimer le fichier", `Voulez-vous vraiment déplacer ce fichier vers la Corbeille ?<small>Notes.txt — Document texte — 2 Ko</small>`, IC("Bloc-notes"), tSup + 0.2, tOui + 0.1, tOui);

      // corbeille du bureau : vide → pleine → vide
      const bin = D.icons[1], binB = bin.querySelector("b");
      const tRc4 = S(27, 0.25), tVid = S(27, 0.55), tYes2 = S(27, 0.85);
      E.track(t => { const full = t >= tGone && t < tYes2 + 0.05; if (binB._f !== full) { binB._f = full; binB.innerHTML = IC(full ? "Corbeille pleine" : "Corbeille"); } });
      const [bx, by] = SC.pos(bin, D.root);
      const binMenu = E.makeMenu(D.over, ["Ouvrir", "Vider la Corbeille", "-", "Épingler à l’écran de démarrage", "-", "Créer un raccourci", "Renommer", "-", "Propriétés"]);
      [...binMenu.querySelectorAll("div")].forEach((it, k) => { it.innerHTML = mi(k === 1 ? IC("Corbeille") : null, it.textContent); it.style.height = it.style.lineHeight = "38px"; });
      Object.assign(binMenu.style, { left: (bx + 20) + "px", top: (by + 10) + "px" });
      E.show(binMenu, tRc4 + 0.05, tVid + 0.15, 0.12); E.cls(binMenu.item(1), "hl", S(27, 0.42), tVid + 0.15);
      const dg2 = dialog("Supprimer le fichier", `Voulez-vous vraiment supprimer définitivement ce fichier ?<small>Notes.txt — il ne pourra plus être récupéré.</small>`, IC("Corbeille pleine"), tVid + 0.2, tYes2 + 0.1, tYes2);
      E.ring(D.over, bx, by, 90, S(26, 0.6), S(26, 1));

      // =====================================================================
      // 3. Arrêter l'ordinateur : Démarrer › Marche/Arrêt › Arrêter
      // =====================================================================
      const tStart = S(29, 0.5), tPw = S(30, 0.55), tStop = S(31, 0.45), tBlack = tStop + 1.6;
      const sm = $("div", "startmenu", D.over);
      const PIN = ["Microsoft Edge", "Word", "Excel", "PowerPoint", "Courrier", "Calendrier", "Microsoft Store", "Photos", "Paramètres", "Calculatrice", "Horloge", "Bloc-notes"];
      sm.innerHTML = `<div class="search">&#128269;&nbsp; Rechercher des applications, des paramètres et des documents</div><div class="ttl">Épinglé</div><div class="grid">${
        PIN.map(n => `<div><b style="background:none;border-radius:0">${IC(n)}</b>${n}</div>`).join("")}</div>
        <div class="rec">Recommandé</div><div class="rl"><div>${IC("Word")}CV.docx</div><div>${IC("Excel")}Budget.xlsx</div></div>
        <div class="ft"><span class="av">É</span>Étudiant<span class="pw">${E.svgPower(26, "#1b2330", 2.2)}</span></div>`;
      sm.querySelectorAll(".grid svg").forEach(v => { v.setAttribute("width", "100%"); v.setAttribute("height", "100%"); });
      E.show(sm, tStart + 0.05, tStop + 0.1, 0.2);
      const pw = sm.querySelector(".pw");
      E.cls(pw, "hl", tPw - 0.3, tStop + 0.1);
      E.cls(D.apps[0], "hl", tStart - 0.2, tStart + 0.4);
      const [qx, qy] = SC.pos(pw, D.root);
      const POW = { veille: '<svg viewBox="0 0 24 24"><path d="M15 3a8 8 0 1 0 6 11A7 7 0 0 1 15 3z" fill="none" stroke="#1b1b1b" stroke-width="1.6"/></svg>',
        stop: E.svgPower(20, "#1b1b1b", 1.8), re: '<svg viewBox="0 0 24 24"><path d="M20 12a8 8 0 1 1-2.4-5.7M20 4v5h-5" fill="none" stroke="#1b1b1b" stroke-width="1.6"/></svg>' };
      const pm = E.makeMenu(D.over, ["Mettre en veille", "Arrêter", "Redémarrer"]);
      [POW.veille, POW.stop, POW.re].forEach((g, k) => { pm.item(k).innerHTML = mi(g, pm.item(k).textContent); });
      Object.assign(pm.style, { left: (qx - 150) + "px", top: (qy - 190) + "px", minWidth: "260px" });
      E.show(pm, tPw + 0.05, tStop + 0.1, 0.12); E.cls(pm.item(1), "hl", S(31, 0.2), tStop + 0.1);
      const off = $("div", "off", D.root);
      off.innerHTML = `<div class="dots"></div><div class="msg">Arrêt en cours</div>`;
      const dots = off.querySelector(".dots");
      E.track(t => {
        const on = t >= tStop + 0.2;
        off.style.display = on ? "flex" : "none";
        off.style.background = t >= tBlack ? "#000" : "#0b3a6e";
        off.querySelector(".msg").style.opacity = dots.style.opacity = t >= tBlack ? 0 : 1;
        dots.style.transform = `rotate(${(t * 360) % 360}deg)`;
        cur.style.visibility = on ? "hidden" : "";
      });

      // curseur (suite)
      const [ex, ey] = SC.pos(D.apps[2], D.root), [sx, sy] = SC.pos(D.apps[0], D.root);
      const [cx, cy] = SC.pos(mCopy.item(5), D.root), [n1x, n1y] = SC.pos(nav[1], D.root), [mx, my] = SC.pos(vDesk.rows[0].querySelector(".n"), D.root);
      const [px2, py2] = SC.pos(pasteMenu.item(4), D.root), [n3x, n3y] = SC.pos(nav[3], D.root), [dx2, dy2] = SC.pos(mDel.item(7), D.root);
      const rp = k => SC.pos(vDocs.rows[k].querySelector(".n"), D.root);
      const [y1x, y1y] = SC.pos(dg1.yes, D.root), [vx, vy] = SC.pos(binMenu.item(1), D.root), [y2x, y2y] = SC.pos(dg2.yes, D.root);
      const [ax, ay] = SC.pos(xp.querySelector(".ad"), D.root), [clx, cly] = SC.pos(xp.querySelector(".cl"), D.root), [ox, oy] = SC.pos(pm.item(1), D.root);
      E.cls(xp.querySelector(".cl"), "hl", tClose - 0.3, tClose + 0.1);
      const R = rp(1), P4 = rp(4), P5 = rp(5);
      SC.tour(E, D.root, D.over, cur, [[S(11, 0.15), [ex, ey], 1.2, 1], [tRc1, r0, 0.8, 1], [S(12, 0.55), [cx, cy], 0.6], [tCopy, [cx, cy], 0, 1],
        [tDesk, [n1x, n1y], 0.8, 1], [tDbl, [mx, my], 0.7, 2], [tRc2, [PX, PY], 0.8, 1], [S(14, 0.5), [px2, py2], 0.6], [tPaste, [px2, py2], 0, 1],
        [tDocs, [n3x, n3y], 0.9, 1], [tOne, R, 0.8, 1], [tF1, rp(0), 0.8, 1], [tF2, rp(3), 1.0, 1], [tC1, R, 0.8, 1], [tC2, P4, 0.6, 1], [tC3, P5, 0.6, 1],
        [S(22, 0.4), [ax, ay], 1.0], [S(22, 0.9), [n3x, n3y], 0.8], [tSel, r3, 0.8, 1], [tRc3, r3, 0.3, 1], [S(24, 0.62), [dx2, dy2], 0.7], [tSup, [dx2, dy2], 0, 1],
        [tOui, [y1x, y1y], 0.8, 1], [tClose, [clx, cly], 0.7, 1], [tRc4, [bx, by], 1.0, 1], [S(27, 0.42), [vx, vy], 0.6], [tVid, [vx, vy], 0, 1], [tYes2, [y2x, y2y], 1.0, 1],
        [tStart, [sx, sy], 1.6, 1], [tPw, [qx, qy], 1.0, 1], [S(31, 0.2), [ox, oy], 0.6], [tStop, [ox, oy], 0, 1]]);

      // cartes
      SC.keysCard(E, "Copier", ["Ctrl", "C"], S(12, 0.6), S(13, 0), { left: "40px", right: "auto", width: "360px" }, "ou clic droit › Copier");
      SC.keysCard(E, "Coller", ["Ctrl", "V"], S(14, 0.6), S(15, 0), { left: "40px", right: "auto", width: "360px" }, "ou clic droit › Coller");
      SC.keysCard(E, "Fichiers consécutifs", ["Maj &#8679;", "Clic"], S(18, 0.3), S(19, 0.9), { left: "40px", right: "auto", width: "420px" }, "Premier fichier, puis Maj + clic sur le dernier.");
      SC.keysCard(E, "Fichiers non consécutifs", ["Ctrl", "Clic"], S(20, 0.1), S(21, 0), { left: "40px", right: "auto", width: "420px" }, "Un Ctrl + clic par fichier.");
      E.card(`Supprimer<div style="display:flex;justify-content:center;margin-top:12px"><b style="width:96px;height:96px;display:block">${IC("Corbeille pleine")}</b></div><small>Le fichier va dans la Corbeille.</small>`, S(21, 0), S(23, 0), { left: "40px", right: "auto", width: "380px" });
      E.card(`Vider la Corbeille<small>Clic droit sur la Corbeille › Vider la Corbeille : la suppression est définitive.</small>`, S(27, 0.3), S(28, 0), { right: "40px", left: "auto", width: "400px" });
      E.card(`Arrêter l’ordinateur<div style="display:flex;justify-content:center;margin-top:12px">${E.svgPower(90, "#326fbf", 3)}</div><small>Démarrer › Marche/Arrêt › Arrêter</small>`, S(28, 0), S(31, 1), { left: "40px", right: "auto", width: "400px" });

      // caméra (suite)
      const CAM2 = [[S(10, 1) + 1.8, "room", 1.2], [S(11, 0.1), 800, 440, 1.0, 0.9], [S(11, 0.6), 760, 400, 1.3, 0.8], [S(12, 0.15), r0[0] + 120, r0[1] + 140, 1.7, 0.8],
        [S(13, 0.1), 700, 380, 1.35, 0.8], [S(14, 0.1), PX + 60, PY + 120, 1.6, 0.8], [S(15, 0.1), 720, 380, 1.4, 0.8], [S(17, 0), 720, 330, 1.6, 0.8],
        [S(21, 0.2), 800, 430, 1.1, 0.9], [S(23, 0.1), r3[0] + 150, r3[1] - 40, 1.6, 0.8], [S(24, 0.85), 800, 420, 1.35, 0.6],
        [S(26, 0.3), bx + 220, by + 150, 1.8, 0.8], [S(27, 0.1), bx + 420, by + 200, 1.25, 0.8], [S(28, 0.1), 800, 450, 1.0, 0.8], [S(29, 0.3), 800, 560, 1.3, 0.9],
        [S(30, 0.3), qx - 120, qy - 80, 1.8, 0.8], [tStop + 0.1, qx - 120, qy - 80, 1.8], [tStop + 0.6, 800, 450, 1.0, 0.5], [tBlack + 0.3, 800, 450, 1.0], [tBlack + 0.9, "room", 1.2]];

      // ---------------- caméra (coordonnées de l'écran)
      SC.screenCam(E, [[0, "room"], [S(0, 0.6), "room"], [S(1, 0.3), 800, 450, 1, 1.0], [S(2, 0.3), 1050, 420, 1.6, 0.8], [S(8, 0.5), 1050, 420, 1.6],
        [S(9, 0.2), 870, 360, 2.4, 0.8], [S(10, 1) + 0.6, 870, 360, 2.4], ...CAM2]);

      // ---------------- cartes
      E.card(`Clic droit<div style="display:flex;justify-content:center">${SC.mouseSVG("right")}</div><small>Sur une zone vide du bureau.</small>`, S(2, 0), S(3, 1) + 0.2, { left: "40px", right: "auto", width: "360px" });
      E.card(`Nouveau › Dossier<div style="display:flex;justify-content:center;margin-top:14px">${FOLDER(110)}</div>`, S(6, 0), S(8, 1) + 0.2, { left: "40px", right: "auto", width: "380px" });
      SC.keysCard(E, "Renommer et valider", ["Entrée"], S(10, 0), S(10, 1) + 1.2, { left: "40px", right: "auto", width: "420px" }, "Tapez le nom, puis appuyez sur Entrée.");
    }
  });
})();
