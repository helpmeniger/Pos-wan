/* Leçon animée « Écrire et envoyer un e-mail avec Gmail » (code-barres 2004, vidéo emailvid). */
(function () {
  const T = window.T["2004"];
  HM.lesson({
    audio: T.audio, sentences: T.sentences, texts: T.texts, duration: T.duration,
    steps: [[0, "Envoyer un e-mail"], [1, "Ouvrir Gmail"], [4, "Nouveau message"], [6, "Rédiger"], [9, "Pièce jointe"], [11, "Envoyer"],
            [13, "Cc et Cci"], [20, "Mise en forme"], [24, "Lien"], [26, "Programmer l’envoi"], [28, "Modèles"], [30, "Relire"]],
    build(E) {
      const S = E.S, $ = E.$;
      const d = SC.deskSet(E, {}); d.led.classList.add("on");
      const D = E.desktop(d.screen, 1076, 605);
      const cur = D.cursor;
      // ---------------- navigateur
      const tOpen = S(2, 0.2), tLogin = S(2, 0.85), tInbox = S(3, 0.85);
      const br = $("div", "brw", D.layer);
      br.innerHTML = `<div class="bt"><div class="tab"><span>&#127760;</span><span class="tt">Nouvel onglet</span><span style="margin-left:auto;color:#888">&#10005;</span></div></div><div class="bar">&#8592; &#8594; &#10227;<div class="url"></div>&#9734;</div>`;
      E.show(br, tOpen, 1e9, 0.3);
      const url = br.querySelector(".url"), tt = br.querySelector(".tt");
      E.track(t => {
        const u = t < S(2, 0.45) ? "" : t < tLogin ? "gmail.com".slice(0, Math.round((t - S(2, 0.45)) * 14)) : t < tInbox ? "accounts.exemple.com/connexion" : "mail.google.com/mail/u/0/#inbox";
        if (url.textContent !== u) url.textContent = u;
        const ti = t < tLogin ? "Nouvel onglet" : t < tInbox ? "Connexion" : "Boîte de réception (12) - Gmail"; if (tt.textContent !== ti) tt.textContent = ti;
      });
      const pg = $("div", "pg", br);
      // connexion
      const login = $("div", "abs", pg, { inset: "0", background: "#f0f4f9" });
      login.innerHTML = `<div style="position:absolute;left:420px;top:130px;width:760px;background:#fff;border-radius:28px;padding:44px 50px;font-family:Segoe UI,Roboto,sans-serif"><div style="font-size:36px;margin-bottom:10px">Connexion</div><div style="color:#444;margin-bottom:30px">Utilisez votre compte de messagerie</div>
        <div class="em" style="border:1px solid #747775;border-radius:6px;height:54px;padding:0 16px;line-height:54px;font-size:19px"></div><div style="text-align:right;margin-top:40px"><span class="bigbtn nx" style="background:#0b57d0;padding:10px 28px;font-size:18px;border-radius:20px">Suivant</span></div></div>`;
      E.only(login, tLogin, tInbox);
      SC.typeText(E, login.querySelector(".em"), "awa.exemple@gmail.com", S(3, 0.1), S(3, 0.55));
      E.cls(login.querySelector(".nx"), "hl", S(3, 0.65), S(3, 0.85));
      // boîte de réception
      const gm = $("div", "gm", pg);
      gm.innerHTML = `<div class="top"><span>&#9776;</span><span class="lg"><b></b>Gmail</span><span class="sr">&#128269;&nbsp; Rechercher dans les messages</span><span class="gear">&#9881;</span><span class="av">A</span></div>
        <div class="side"><div class="comp">&#9998; Nouveau message</div>${[["Boîte de réception", "12"], ["Messages suivis", ""], ["Envoyés", ""], ["Brouillons", "1"], ["Spam", ""]].map(([n, c], i) => `<div class="f${i ? "" : " on"}">${n}<span style="margin-left:auto">${c}</span></div>`).join("")}</div>
        <div class="list">${[["Centre HELP-ME", "Votre inscription est confirmée", "10:24"], ["Fati", "Photos de la formation", "09:02"], ["Banque", "Votre relevé de novembre", "hier"], ["Moussa", "Réunion de lundi ?", "hier"], ["École", "Réunion des parents", "22 nov."], ["Ali", "Devis pour le matériel", "21 nov."], ["Service client", "Votre commande est expédiée", "20 nov."]].map(([a, b, c]) => `<div class="r"><b>${a}</b><span>${b}</span><i>${c}</i></div>`).join("")}</div>`;
      E.only(gm, tInbox, 1e9);
      const comp = gm.querySelector(".comp"), gear = gm.querySelector(".gear");
      E.cls(comp, "hl", S(5, 0.3), S(5, 0.6)); E.cls(comp, "hl", S(13, 0.3), S(13, 0.55));
      // ---------------- fenêtre « Nouveau message »
      const mk = () => {
        const c = $("div", "gmc", pg);
        c.innerHTML = `<div class="gh">Nouveau message<span>&#8212; &#10530; &#10005;</span></div>
          <div class="gl to"><span class="lab">À</span><span class="v"></span><span class="ccl"><span class="l1">Cc</span>&nbsp; <span class="l2">Cci</span></span></div>
          <div class="gl cc"><span class="lab">Cc</span><span class="v"></span></div><div class="gl cci"><span class="lab">Cci</span><span class="v"></span></div>
          <div class="gl obj"><span class="v"></span></div><div class="bd"></div><div class="att"></div>
          <div class="ft"><span>Sans Serif ▾</span><span>&#8597;T ▾</span><span class="fb" style="font-weight:800">B</span><span class="fi" style="font-style:italic;font-family:serif">I</span><span style="text-decoration:underline">U</span><span class="fc" style="color:#d93025;font-weight:700">A ▾</span><span>&#8801; ▾</span><span class="fn">1&#8801;</span><span class="fu">&#8226;&#8801;</span></div>
          <div class="bb"><span class="snd">Envoyer</span><span class="arr">&#9662;</span><span class="ic fa" style="text-decoration:underline">A</span><span class="ic clip">&#128206;</span><span class="ic lnk">&#128279;</span><span class="ic">&#128578;</span><span class="ic">&#128444;</span><span class="ic">&#128274;</span><span class="ic" style="margin-left:auto">&#128465;</span></div>`;
        const q = s => c.querySelector(s);
        return { c, q, to: q(".to .v"), cc: q(".cc .v"), cci: q(".cci .v"), obj: q(".obj .v"), bd: q(".bd"), att: q(".att") };
      };
      const tC1 = S(5, 0.5), tSend = S(12, 0.6), tC2 = S(13, 0.55);
      const c1 = mk(), c2 = mk();
      E.show(c1.c, tC1, tSend, 0.2); E.show(c2.c, tC2, 1e9, 0.2);
      [c1, c2].forEach(k => { k.q(".obj").style.color = "#5f6368"; });
      // message 1
      E.only(c1.q(".cc"), 0, 0); E.only(c1.q(".cci"), 0, 0); E.only(c1.q(".ft"), 0, 0);
      SC.typeText(E, c1.to, "moussa.exemple@gmail.com", S(7, 0.3), S(7, 0.8));
      E.track(t => { const v = t < S(8, 0.05) ? "Objet" : "Réunion de lundi".slice(0, Math.round((t - S(8, 0.05)) * 16)); if (c1.obj.textContent !== v) { c1.obj.textContent = v; c1.q(".obj").style.color = t < S(8, 0.05) ? "#5f6368" : "#202124"; } });
      SC.typeText(E, c1.bd, "Bonjour Moussa,\nLa réunion aura lieu lundi à 10 h.\nVous trouverez le programme en pièce jointe.\nCordialement,\nAwa", S(8, 0.35), S(8, 1) + 0.3);
      const a1 = $("div", "", c1.att); a1.innerHTML = "&#128196; Programme.pdf (120 Ko) &#10005;"; E.show(a1, S(10, 0.8), 1e9, 0.2);
      E.cls(c1.q(".clip"), "hl", S(10, 0.2), S(10, 0.4)); E.cls(c1.q(".snd"), "hl", S(12, 0.4), S(12, 0.6));
      // sélecteur de fichiers
      const fp = E.makeWindow(D.layer, "Ouvrir", { files: ["Programme.pdf", "Photo.jpg", "CV.docx", "Factures"] });
      Object.assign(fp.style, { left: "260px", top: "150px", width: "900px", height: "520px", zIndex: 9 });
      E.show(fp, S(10, 0.35), S(10, 0.78), 0.15);
      const f0 = fp.files.children[0]; E.cls(f0, "sel", S(10, 0.55), S(10, 0.78));
      // message envoyé
      const toast = $("div", "abs", pg, { left: "40px", bottom: "30px", background: "#323232", color: "#fff", padding: "14px 22px", borderRadius: "6px", fontSize: "17px", fontFamily: "Segoe UI, Roboto, sans-serif" });
      toast.innerHTML = "Message envoyé. &nbsp; <b style='color:#8ab4f8'>Annuler</b> &nbsp; <b style='color:#8ab4f8'>Afficher le message</b>";
      E.show(toast, tSend + 0.1, S(13, 0.6), 0.2);
      // message 2 : Cc, Cci, mise en forme, lien, orthographe
      c2.to.textContent = "fati.exemple@gmail.com";
      const tCc = S(15, 0.1), tCci = S(18, 0.1);
      E.only(c2.q(".cc"), tCc, 1e9); E.only(c2.q(".cci"), tCci, 1e9);
      E.cls(c2.q(".l1"), "hl", tCc - 0.4, tCc + 0.4); E.cls(c2.q(".l2"), "hl", tCci - 0.4, tCci + 0.4);
      SC.typeText(E, c2.cc, "ali.exemple@gmail.com", S(16, 0.1), S(16, 0.6));
      SC.typeText(E, c2.cci, "parents.exemple@gmail.com", S(19, 0.1), S(19, 0.45));
      c2.obj.textContent = "Formation de samedi"; c2.q(".obj").style.color = "#202124";
      const tFt = S(21, 0.08), tBold = S(21, 0.45), tColor = S(21, 0.75), tList = S(22, 0.45), tDrop = S(23, 0.75), tLinkSel = S(25, 0.12), tLink = S(25, 0.9), tFix = S(31, 0.55);
      E.only(c2.q(".ft"), tFt, 1e9);
      E.cls(c2.q(".fa"), "hl", S(21, 0), S(21, 0.15)); E.cls(c2.q(".fb"), "on", tBold - 0.1, S(22, 0)); E.cls(c2.q(".fc"), "hl", tColor - 0.2, tColor + 0.3); E.cls(c2.q(".fu"), "hl", tList - 0.2, tList + 0.3);
      E.track(t => {
        const sam = t >= tBold ? `<b style="${t >= tColor ? "color:#d93025" : ""}">samedi à 9 h</b>` : "samedi à 9 h";
        const sel = (t >= S(21, 0.25) && t < tColor + 0.3) ? `<span style="background:#c3dafe">${sam}</span>` : sam;
        const fo = t >= tFix ? "formation" : `<span class="gm-wavy">formasion</span>`;
        const ins = t >= tLink ? `<a style="color:#0b57d0;text-decoration:underline">inscription</a>` : t >= tLinkSel ? `<span style="background:#c3dafe">inscription</span>` : "inscription";
        const list = t >= tList ? `<div style="margin:4px 0 4px 24px">• un cahier<br>• un stylo</div>` : "Apportez un cahier et un stylo.\n";
        const h = `Bonjour à tous,\nLa ${fo} commence ${sel}.\n${list}Lien d’${ins} pour les retardataires.\nAwa`;
        if (c2.bd._h !== h) { c2.bd.innerHTML = h; c2.bd._h = h; }
      });
      // glisser-déposer d'un fichier
      const fly = $("div", "abs", pg, { width: "150px", padding: "10px", background: "#fff", borderRadius: "8px", boxShadow: "0 6px 18px rgba(0,0,0,.3)", fontSize: "16px", fontFamily: "Segoe UI, sans-serif", zIndex: 10, textAlign: "center" });
      fly.innerHTML = `<div style="font-size:40px">&#128444;</div>Photo.jpg`;
      E.show(fly, S(23, 0.2), tDrop, 0.15);
      E.move(fly, [[S(23, 0.2), 380, 420, 0], [S(23, 0.25), 380, 420, 0], [tDrop - 0.05, 1050, 590, 1.0]]);
      const drop = $("div", "abs", c2.c, { left: "16px", right: "16px", top: "180px", bottom: "120px", border: "3px dashed #0b57d0", background: "rgba(232,240,254,.85)", display: "flex", alignItems: "center", justifyContent: "center", fontSize: "22px", color: "#0b57d0", borderRadius: "10px" });
      drop.textContent = "Déposer les fichiers ici"; E.show(drop, S(23, 0.45), tDrop, 0.15);
      const a2 = $("div", "", c2.att); a2.innerHTML = "&#128444; Photo.jpg (2 Mo) &#10005;"; E.show(a2, tDrop, 1e9, 0.2);
      // fenêtre « Modifier le lien »
      const lk = $("div", "gm-pop", pg, { left: "700px", top: "300px", width: "460px" });
      lk.innerHTML = `<b style="font-size:18px">Modifier le lien</b><div style="margin-top:12px">Texte à afficher :</div><div class="fl">inscription</div>Adresse Web (URL) :<div class="fl lu"></div><div style="text-align:right"><span class="bt ok">OK</span></div>`;
      E.show(lk, S(25, 0.4), tLink, 0.15);
      SC.typeText(E, lk.querySelector(".lu"), "www.exemple.com/inscription", S(25, 0.5), S(25, 0.78));
      E.cls(lk.querySelector(".ok"), "hl", S(25, 0.8), tLink); E.cls(c2.q(".lnk"), "hl", S(25, 0.25), S(25, 0.45));
      // programmer l'envoi
      const sm = $("div", "gm-pop", pg, { left: "880px", top: "640px", width: "280px", padding: "6px" }); sm.innerHTML = `<div class="it">Programmer l’envoi</div>`;
      E.show(sm, S(27, 0.25), S(27, 0.5), 0.12); E.cls(sm.firstChild, "hl", S(27, 0.35), S(27, 0.5)); E.cls(c2.q(".arr"), "hl", S(27, 0.15), S(27, 0.5));
      const sd = $("div", "gm-pop", pg, { left: "520px", top: "200px", width: "560px" });
      sd.innerHTML = `<b style="font-size:20px">Programmer l’envoi</b><div style="margin-top:12px">${["Demain matin · 8:00", "Lundi matin · 8:00", "&#128197; Choisir une date et une heure"].map((x, i) => `<div class="it s${i}" style="border-bottom:1px solid #eee">${x}</div>`).join("")}</div>`;
      E.show(sd, S(27, 0.52), S(27, 1) + 0.3, 0.15); E.cls(sd.querySelector(".s2"), "hl", S(27, 0.75), S(27, 1) + 0.3);
      // modèles (paramètres avancés)
      const st = $("div", "gm-pop", pg, { left: "300px", top: "120px", width: "900px" });
      st.innerHTML = `<b style="font-size:22px">Paramètres</b><div style="display:flex;gap:20px;margin:14px 0;border-bottom:1px solid #ddd;color:#555"><span>Général</span><span>Libellés</span><span>Boîte de réception</span><span style="color:#0b57d0;border-bottom:3px solid #0b57d0;padding-bottom:6px">Paramètres avancés</span></div>
        <div style="display:flex;gap:40px;align-items:center"><b style="width:160px">Modèles</b><span class="rad on md" style="display:flex;gap:8px;align-items:center"><i style="width:16px;height:16px;border-radius:50%;border:2px solid #555;display:inline-block"></i>Activer</span><span style="display:flex;gap:8px;align-items:center"><i style="width:16px;height:16px;border-radius:50%;border:2px solid #555;display:inline-block"></i>Désactiver</span></div>
        <div style="color:#666;margin-top:10px">Enregistrez un message pour le réutiliser plus tard (Plus d’options › Modèles).</div>`;
      E.show(st, S(29, 0.3), S(29, 1) + 0.3, 0.2); E.cls(gear, "hl", S(29, 0.1), S(29, 0.35));
      E.track(t => { const i = st.querySelector(".md i"); i.style.background = t >= S(29, 0.6) ? "radial-gradient(#0b57d0 40%, #fff 45%)" : "#fff"; });
      // orthographe
      const sp = $("div", "gm-pop", pg, { left: "860px", top: "430px", width: "200px", padding: "6px" }); sp.innerHTML = `<div class="it" style="font-weight:700">formation</div><div class="it" style="color:#666">Ignorer</div>`;
      E.show(sp, S(31, 0.3), tFix, 0.12); E.cls(sp.firstChild, "hl", S(31, 0.42), tFix);
      // ---------------- curseur (coordonnées de l'écran : la page commence à y = 98)
      const P = el => SC.pos(el, D.root);
      SC.tour(E, D.root, D.over, cur, [[0, [800, 450], 0], [tOpen - 0.1, D.apps[3], 1.2, 1], [S(2, 0.35), url, 0.6, 1],
        [S(3, 0.05), login.querySelector(".em"), 0.8, 1], [S(3, 0.7), login.querySelector(".nx"), 0.6, 1],
        [S(5, 0.4), comp, 1.0, 1], [S(7, 0.2), c1.to, 0.8, 1], [S(8, 0.0), c1.q(".obj"), 0.5, 1], [S(8, 0.3), c1.bd, 0.5, 1],
        [S(10, 0.2), c1.q(".clip"), 0.8, 1], [S(10, 0.55), f0, 0.6, 2], [S(12, 0.5), c1.q(".snd"), 0.8, 1],
        [S(13, 0.4), comp, 1.0, 1], [tCc - 0.05, c2.q(".l1"), 0.8, 1], [tCci - 0.05, c2.q(".l2"), 0.6, 1],
        [S(21, 0.05), c2.q(".fa"), 0.8, 1], [S(21, 0.3), [1100, 512], 0.4, 0], [tBold - 0.05, c2.q(".fb"), 0.4, 1], [tColor - 0.05, c2.q(".fc"), 0.4, 1], [tList - 0.05, c2.q(".fu"), 0.6, 1],
        [S(23, 0.25), [400, 440], 0.6, 0], [tDrop - 0.05, [1070, 610], 1.0, 0],
        [tLinkSel, [925, 590], 0.6, 2], [S(25, 0.35), c2.q(".lnk"), 0.5, 1], [S(25, 0.88), lk.querySelector(".ok"), 0.6, 1],
        [S(27, 0.2), c2.q(".arr"), 0.8, 1], [S(27, 0.42), sm.firstChild, 0.4, 1], [S(27, 0.8), sd.querySelector(".s2"), 0.6, 1],
        [S(29, 0.2), gear, 1.0, 1], [S(29, 0.6), st.querySelector(".md i"), 0.6, 1],
        [S(31, 0.25), [895, 512], 1.0, 1], [S(31, 0.5), sp.firstChild, 0.5, 1]]);
      // ---------------- caméra
      SC.screenCam(E, [[0, "room"], [S(0, 0.6), "room"], [S(1, 0.3), 800, 450, 1, 1.0], [S(2, 0.3), 500, 150, 2.2, 0.7], [S(2, 0.9), 500, 150, 2.2], [S(3, 0.0), 800, 400, 1.4, 0.6], [S(3, 1), 800, 400, 1.4],
        [S(4, 0.2), 800, 450, 1, 0.7], [S(5, 0.1), 300, 250, 1.9, 0.7], [S(5, 0.6), 300, 250, 1.9], [S(6, 0.1), 1140, 560, 1.5, 0.7], [S(9, 1), 1140, 560, 1.5],
        [S(10, 0.25), 800, 450, 1.1, 0.6], [S(10, 0.85), 800, 450, 1.1], [S(11, 0.1), 1140, 600, 1.5, 0.6], [S(12, 0.7), 1140, 600, 1.5], [S(12, 0.9), 600, 600, 1.2, 0.6], [S(13, 0.2), 600, 600, 1.2],
        [S(13, 0.6), 1140, 500, 1.55, 0.7], [S(20, 1), 1140, 500, 1.55], [S(21, 0.0), 1140, 560, 1.55, 0.5], [S(22, 1), 1140, 560, 1.55],
        [S(23, 0.1), 800, 500, 1.05, 0.6], [S(23, 1), 800, 500, 1.05], [S(24, 0.2), 1000, 520, 1.4, 0.7], [S(25, 1), 1000, 520, 1.4],
        [S(26, 0.2), 950, 580, 1.3, 0.6], [S(27, 1), 950, 580, 1.3], [S(28, 0.2), 800, 450, 1.0, 0.6], [S(29, 0.1), 800, 450, 1.0], [S(29, 0.35), 750, 280, 1.5, 0.6], [S(29, 1) + 0.3, 750, 280, 1.5],
        [S(30, 0.2), 1100, 540, 1.6, 0.7], [S(31, 1) + 0.6, 1100, 540, 1.6], [S(31, 1) + 1.8, "room", 1.2]]);
      // ---------------- cartes
      const pos = { left: "40px", right: "auto", top: "640px", width: "460px" }, posR = { left: "auto", right: "40px", top: "60px", width: "460px" };
      E.card(`gmail.com<small>Dans votre navigateur (Chrome, Firefox…), tapez l’adresse puis Entrée.</small>`, S(2, 0.3), S(2, 1), posR);
      E.card(`Nouveau message<small>Le bouton en haut à gauche ouvre la fenêtre de rédaction.</small>`, S(5, 0.1), S(5, 1) + 0.2, pos);
      E.card(`À · Objet · Message<small>L’adresse du destinataire, un objet court, puis votre texte.</small>`, S(7, 0), S(8, 1) + 0.3, pos);
      E.card(`Le trombone &#128206;<small>Ajoute un fichier (photo, PDF…) au message.</small>`, S(10, 0), S(10, 1) + 0.2, posR);
      E.card(`Cc : copie conforme<small>Ces destinataires sont visibles par tous.</small>`, S(14, 0), S(16, 1) + 0.2, pos);
      E.card(`Cci : copie conforme invisible<small>Ces adresses restent cachées aux autres destinataires.</small>`, S(17, 0), S(19, 1) + 0.2, pos);
      E.card(`Mise en forme<small>Police, taille, couleur, gras (B), italique (I), souligné (U), listes.</small>`, S(21, 0.1), S(22, 1) + 0.2, pos);
      E.card(`Glisser-déposer<small>Déposez un fichier directement dans le message.</small>`, S(23, 0.1), S(23, 1) + 0.2, posR);
      E.card(`Lien &#128279;<small>Sélectionnez un mot, cliquez sur l’icône Lien, collez l’adresse.</small>`, S(25, 0.1), S(25, 1) + 0.2, pos);
      E.card(`Programmer l’envoi<small>La flèche à côté d’Envoyer : choisissez la date et l’heure.</small>`, S(26, 0.1), S(27, 1) + 0.3, posR);
      E.card(`Modèles<small>Paramètres › Paramètres avancés › Modèles : Activer.</small>`, S(28, 0.1), S(29, 1) + 0.3, pos);
      E.card(`Relisez avant d’envoyer<small>Les mots soulignés en rouge : cliquez dessus pour voir la correction.</small>`, S(30, 0.1), 999, pos);
    }
  });
})();
