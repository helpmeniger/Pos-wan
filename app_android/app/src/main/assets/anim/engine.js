/*
 * Moteur des leçons animées HELP-ME (remplace les vidéos).
 * Tout est dessiné en HTML/CSS/SVG et piloté par le temps de la voix off : l'état de la scène est une
 * fonction du temps t (caméra, curseur, fenêtres, cartes...), ce qui permet la pause, la reprise et
 * le déplacement dans la barre de progression.
 *
 * Une leçon (lessons/L<code>.js) appelle HM.lesson({...}) avec :
 *   audio      : fichier de la voix (audio/<code>.m4a) ou null (voix de synthèse du téléphone)
 *   sentences  : [[début, fin], ...] en secondes (calés sur la voix) — ou texts + estimation
 *   texts      : phrases lues (pour la voix de synthèse si pas d'audio)
 *   steps      : [[indexPhrase, "libellé"], ...]
 *   build(E)   : construit le décor et déclare les animations avec l'API E (voir plus bas)
 */
(function () {
  "use strict";
  const W = 1920, H = 1080;
  const $ = (tag, cls, parent, style) => {
    const e = document.createElement(tag);
    if (cls) e.className = cls;
    if (style) Object.assign(e.style, style);
    if (parent) parent.appendChild(e);
    return e;
  };
  const clamp = (x, a, b) => Math.max(a, Math.min(b, x));
  const ease = x => { x = clamp(x, 0, 1); return x * x * (3 - 2 * x); };
  const easeOut = x => 1 - Math.pow(1 - clamp(x, 0, 1), 3);
  const lerp = (a, b, k) => a + (b - a) * k;

  // ------------------------------------------------------------------ pistes d'animation
  const tracks = [];            // fonctions (t) appelées à chaque image
  function keys(list, t, def) {  // list: [[t, v], ...] trié ; interpolation douce entre deux clés
    if (!list.length) return def;
    if (t <= list[0][0]) return list[0][1];
    for (let i = 1; i < list.length; i++) {
      const [t1, v1] = list[i], [t0, v0] = list[i - 1];
      if (t <= t1) {
        const d = list[i][2] != null ? list[i][2] : (t1 - t0);   // durée de la transition (par défaut : tout l'intervalle)
        const k = ease((t - (t1 - d)) / Math.max(d, 1e-3));
        if (Array.isArray(v0)) return v0.map((x, j) => lerp(x, v1[j], k));
        return lerp(v0, v1, k);
      }
    }
    return list[list.length - 1][1];
  }
  function window01(t, a, b, f) {  // opacité 0..1 entre a et b avec fondus
    f = f == null ? 0.35 : f;
    if (t < a || t > b) return 0;
    return ease(Math.min((t - a) / f, (b - t) / f, 1));
  }

  // ------------------------------------------------------------------ fabrique de décors
  const svgPower = (size, color, width) =>
    `<svg width="${size}" height="${size}" viewBox="0 0 52 52"><path d="M15 13 A18 18 0 1 0 37 13" fill="none" stroke="${color}" stroke-width="${width}" stroke-linecap="round"/>` +
    `<line x1="26" y1="5" x2="26" y2="25" stroke="${color}" stroke-width="${width}" stroke-linecap="round"/></svg>`;
  const ARROW = `<svg viewBox="0 0 38 54" width="38" height="54"><path d="M3 2 L3 44 L13 34 L20 51 L27 48 L20 32 L34 32 Z" fill="#fff" stroke="#111" stroke-width="2.4" stroke-linejoin="round"/></svg>`;
  const RESIZE = `<svg viewBox="0 0 54 54" width="54" height="54"><path d="M8 8 L22 8 L17 13 L41 37 L46 32 L46 46 L32 46 L37 41 L13 17 L8 22 Z" fill="#fff" stroke="#111" stroke-width="2.4" stroke-linejoin="round"/></svg>`;
  const MOVE = `<svg viewBox="0 0 54 54" width="54" height="54"><path d="M27 3 L35 12 L30 12 L30 24 L42 24 L42 19 L51 27 L42 35 L42 30 L30 30 L30 42 L35 42 L27 51 L19 42 L24 42 L24 30 L12 30 L12 35 L3 27 L12 19 L12 24 L24 24 L24 12 L19 12 Z" fill="#fff" stroke="#111" stroke-width="2.2" stroke-linejoin="round"/></svg>`;
  const ICONS = [["Ce PC", "#5a8fd6"], ["Corbeille", "#9fb4cc"], ["Documents", "#f4b83a"], ["Word", "#2b579a"], ["Excel", "#1d6f42"],
    ["PowerPoint", "#c43e1c"], ["Google Chrome", "#e0a21c"], ["Microsoft Edge", "#1f8fd8"], ["Photos", "#3aa0f5"], ["Musique", "#e24c8a"],
    ["Vidéos", "#7a5cd6"], ["Zoom", "#2d8cff"], ["Téléchargements", "#2aa36b"], ["Manuel HELP-ME", "#326fbf"]];
  const BLOOM = `<svg viewBox="0 0 1100 820"><defs>
    <linearGradient id="b1" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#0a3fbf"/><stop offset=".6" stop-color="#1a6cf0"/><stop offset="1" stop-color="#9cc8ff"/></linearGradient>
    <linearGradient id="b2" x1="1" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#1450d8"/><stop offset="1" stop-color="#5aa2ff"/></linearGradient></defs>
    <path d="M520 410 C 380 160, 640 40, 760 160 C 880 280, 760 420, 620 430 Z" fill="url(#b1)" opacity=".95"/>
    <path d="M520 410 C 420 600, 640 790, 820 700 C 980 620, 900 470, 700 450 Z" fill="url(#b2)" opacity=".9"/>
    <path d="M520 410 C 330 330, 120 470, 210 640 C 300 800, 470 640, 520 470 Z" fill="url(#b1)" opacity=".85"/>
    <path d="M520 410 C 600 250, 980 230, 1020 420 C 1050 560, 820 560, 680 470 Z" fill="url(#b2)" opacity=".8"/>
    <path d="M520 410 C 470 250, 300 120, 230 260 C 170 380, 380 430, 520 430 Z" fill="url(#b2)" opacity=".7"/></svg>`;


  // ------------------------------------------------------------------ icônes d'applications (dessinées, proches de Windows 11 et d'Office)
  const OFFICE = (c1, c2, c3, L) => `<svg viewBox="0 0 48 48"><rect x="14" y="6" width="30" height="36" rx="3" fill="${c3}"/><rect x="14" y="6" width="30" height="12" rx="3" fill="${c2}"/><rect x="14" y="16" width="30" height="13" fill="${c2}" opacity=".55"/><rect x="4" y="13" width="22" height="22" rx="3" fill="${c1}"/><text x="15" y="29.5" font-family="Segoe UI,Arial,sans-serif" font-size="15" font-weight="700" fill="#fff" text-anchor="middle">${L}</text></svg>`;
  const FOLDER_I = (extra) => `<svg viewBox="0 0 48 48"><path d="M3 11a3 3 0 0 1 3-3h12l4 4h20a3 3 0 0 1 3 3v22a3 3 0 0 1-3 3H6a3 3 0 0 1-3-3z" fill="#e8a91a"/><path d="M3 17h42v20a3 3 0 0 1-3 3H6a3 3 0 0 1-3-3z" fill="#ffc83d"/>${extra || ""}</svg>`;
  const BIN = full => `<svg viewBox="0 0 48 48"><path d="M10 12h28l-3 30a3 3 0 0 1-3 2.6H16a3 3 0 0 1-3-2.6z" fill="#d8e6f5" stroke="#7fa1c8" stroke-width="1.5"/>${full ? '<rect x="13" y="1" width="13" height="16" rx="1" fill="#fff" stroke="#5a7da6" stroke-width="1.2" transform="rotate(-14 19 9)"/><path d="M15 6h8M15 9h8M15 12h6" stroke="#3a7bd5" stroke-width="1.2" transform="rotate(-14 19 9)"/><rect x="24" y="3" width="12" height="13" rx="1" fill="#ffe38a" stroke="#c9a640" stroke-width="1.2" transform="rotate(12 30 9)"/><path d="M12 12c3-3 8-2 12 0s9 1 13-1v3H12z" fill="#e9eef5" stroke="#5a7da6" stroke-width="1"/>' : ""}<path d="M8 11h32" stroke="#7fa1c8" stroke-width="2.4" stroke-linecap="round"/><path d="M19 18v20M24 18v20M29 18v20" stroke="#9fbbd9" stroke-width="1.6"/></svg>`;
  const APPICON = {
    "Ce PC": `<svg viewBox="0 0 48 48"><rect x="4" y="7" width="40" height="27" rx="2.5" fill="#2b3a4f"/><rect x="6.5" y="9.5" width="35" height="22" fill="#3d8fe0"/><path d="M6.5 25 C16 17 26 29 41.5 19 V31.5 H6.5z" fill="#2369c7"/><rect x="20" y="34" width="8" height="5" fill="#8fa2b8"/><rect x="13" y="39" width="22" height="3" rx="1.5" fill="#a9b8c9"/></svg>`,
    "Corbeille": BIN(false), "Corbeille pleine": BIN(true),
    "Documents": FOLDER_I('<rect x="17" y="21" width="14" height="15" rx="1.5" fill="#fff"/><path d="M20 26h8M20 29h8M20 32h5" stroke="#3a7bd5" stroke-width="1.6"/>'),
    "Explorateur": FOLDER_I('<rect x="3" y="31" width="42" height="3" fill="#1c79d8"/>'),
    "Explorateur de fichiers": FOLDER_I('<rect x="3" y="31" width="42" height="3" fill="#1c79d8"/>'),
    "Téléchargements": FOLDER_I('<path d="M24 21v11M19 27l5 5 5-5" stroke="#1c64c8" stroke-width="2.6" fill="none" stroke-linecap="round" stroke-linejoin="round"/>'),
    "Images": FOLDER_I('<rect x="15" y="21" width="18" height="13" rx="1.5" fill="#fff"/><path d="M16 33l5-6 4 4 3-3 4 5z" fill="#3aa0f5"/>'),
    "Musique": FOLDER_I('<path d="M21 33a2.5 2.5 0 1 1-1-2V22l9-2v10a2.5 2.5 0 1 1-1-2v-6l-7 1.6z" fill="#d6336c"/>'),
    "Vidéos": FOLDER_I('<path d="M20 22l10 6-10 6z" fill="#7a5cd6"/>'),
    "Word": OFFICE("#185abd", "#41a5ee", "#2b7cd3", "W"),
    "Excel": OFFICE("#107c41", "#33c481", "#21a366", "X"),
    "PowerPoint": OFFICE("#c43e1c", "#ff8f6b", "#ed6c47", "P"),
    "Google Chrome": `<svg viewBox="0 0 48 48"><circle cx="24" cy="24" r="20" fill="#db4437"/><path d="M24 24 L41.3 34 A20 20 0 0 1 14 41.3z" fill="#0f9d58"/><path d="M24 24 L14 41.3 A20 20 0 0 1 6.7 14z" fill="#0f9d58" opacity="0"/><path d="M24 24 L6.7 14 A20 20 0 0 0 14 41.3 L24 24z" fill="#0f9d58"/><path d="M24 24 L41.3 34 A20 20 0 0 0 41.3 14 L24 14z" fill="#f4b400"/><circle cx="24" cy="24" r="9" fill="#fff"/><circle cx="24" cy="24" r="7" fill="#4285f4"/></svg>`,
    "Microsoft Edge": `<svg viewBox="0 0 48 48"><defs><linearGradient id="edg1" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#35c1f1"/><stop offset=".6" stop-color="#1b9de2"/><stop offset="1" stop-color="#0c59a4"/></linearGradient><linearGradient id="edg2" x1="0" y1="1" x2="1" y2="0"><stop offset="0" stop-color="#2fd08a"/><stop offset="1" stop-color="#55e6a3"/></linearGradient></defs><circle cx="24" cy="24" r="20" fill="url(#edg1)"/><path d="M8 30c2 8 10 14 19 13 6-.6 10-4 12-8-6 4-15 3-19-3-2.5-3.6-1.6-8 2-10-7 0-12 3-14 8z" fill="url(#edg2)"/><path d="M27 30c-6 0-9-3-9-6 0-4 4-7 10-7 7 0 12 4 12 9 0 2-1 4-3 4z" fill="#fff" opacity=".9"/></svg>`,
    "Edge": null,
    "Photos": `<svg viewBox="0 0 48 48"><rect x="4" y="8" width="40" height="32" rx="5" fill="#1c79d8"/><rect x="8" y="12" width="32" height="24" rx="2" fill="#bfe1ff"/><circle cx="31" cy="19" r="3.4" fill="#ffd54a"/><path d="M8 36l10-12 7 8 5-5 10 9z" fill="#2e7d32"/></svg>`,
    "Zoom": `<svg viewBox="0 0 48 48"><circle cx="24" cy="24" r="20" fill="#2d8cff"/><rect x="11" y="17" width="18" height="14" rx="3" fill="#fff"/><path d="M30 22l7-4v12l-7-4z" fill="#fff"/></svg>`,
    "Manuel HELP-ME": `<svg viewBox="0 0 48 48"><path d="M8 7h26a4 4 0 0 1 4 4v30H12a4 4 0 0 1-4-4z" fill="#326fbf"/><path d="M8 37a4 4 0 0 1 4-4h26v8H12a4 4 0 0 1-4-4z" fill="#e8eef7"/><rect x="14" y="13" width="18" height="3" rx="1.5" fill="#fff"/><rect x="14" y="19" width="13" height="2.4" rx="1.2" fill="#bcd2f0"/></svg>`,
    "Paramètres": `<svg viewBox="0 0 48 48"><g transform="translate(24 24)"><circle r="14" fill="#6b7a8f"/><g fill="#6b7a8f">${[0,45,90,135,180,225,270,315].map(a => `<rect x="-3.5" y="-19" width="7" height="8" rx="1.5" transform="rotate(${a})"/>`).join("")}</g><circle r="6.5" fill="#e9eef5"/></g></svg>`,
    "Calculatrice": `<svg viewBox="0 0 48 48"><rect x="9" y="4" width="30" height="40" rx="4" fill="#3b4453"/><rect x="13" y="8" width="22" height="9" rx="1.5" fill="#cfe3d4"/>${[0,1,2].map(r => [0,1,2].map(c => `<rect x="${13 + c * 8}" y="${21 + r * 7.5}" width="6" height="5.5" rx="1" fill="${c === 2 && r === 2 ? "#1c79d8" : "#8f9bad"}"/>`).join("")).join("")}</svg>`,
    "Bloc-notes": `<svg viewBox="0 0 48 48"><rect x="9" y="7" width="30" height="36" rx="3" fill="#fff" stroke="#9fb0c5" stroke-width="1.5"/><rect x="9" y="7" width="30" height="7" rx="3" fill="#2b7cd3"/><path d="M14 20h20M14 25h20M14 30h20M14 35h13" stroke="#9fb0c5" stroke-width="1.6"/></svg>`,
    "Horloge": `<svg viewBox="0 0 48 48"><circle cx="24" cy="24" r="19" fill="#1f2a3a"/><circle cx="24" cy="24" r="15.5" fill="#fff"/><path d="M24 13v11l7 4" stroke="#1f2a3a" stroke-width="2.6" fill="none" stroke-linecap="round"/></svg>`,
    "Courrier": `<svg viewBox="0 0 48 48"><rect x="5" y="11" width="38" height="26" rx="3" fill="#1c79d8"/><path d="M6 13l18 13 18-13" stroke="#fff" stroke-width="2.4" fill="none"/></svg>`,
    "Calendrier": `<svg viewBox="0 0 48 48"><rect x="6" y="8" width="36" height="34" rx="4" fill="#fff" stroke="#b5c2d3" stroke-width="1.5"/><rect x="6" y="8" width="36" height="10" rx="4" fill="#1c79d8"/>${[0,1,2,3].map(r => [0,1,2,3,4].map(c => `<rect x="${10 + c * 6.2}" y="${21 + r * 5}" width="4" height="3" fill="${r === 1 && c === 2 ? "#1c79d8" : "#c8d3e1"}"/>`).join("")).join("")}</svg>`,
    "Microsoft Store": `<svg viewBox="0 0 48 48"><path d="M8 16h32l-2 25H10z" fill="#1c79d8"/><path d="M17 16v-3a7 7 0 0 1 14 0v3" stroke="#1c79d8" stroke-width="2.4" fill="none"/><rect x="18" y="22" width="5" height="5" fill="#f25022"/><rect x="25" y="22" width="5" height="5" fill="#7fba00"/><rect x="18" y="29" width="5" height="5" fill="#00a4ef"/><rect x="25" y="29" width="5" height="5" fill="#ffb900"/></svg>`,
    "Rechercher": `<svg viewBox="0 0 48 48"><circle cx="21" cy="21" r="10" stroke="#1b2330" stroke-width="3.2" fill="none"/><path d="M29 29l9 9" stroke="#1b2330" stroke-width="3.6" stroke-linecap="round"/></svg>`,
    "Démarrer": `<svg viewBox="0 0 48 48"><defs><linearGradient id="wst" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#2ea3f2"/><stop offset="1" stop-color="#0b63c6"/></linearGradient></defs><rect x="7" y="7" width="16" height="16" rx="1" fill="url(#wst)"/><rect x="25" y="7" width="16" height="16" rx="1" fill="url(#wst)"/><rect x="7" y="25" width="16" height="16" rx="1" fill="url(#wst)"/><rect x="25" y="25" width="16" height="16" rx="1" fill="url(#wst)"/></svg>`,
    "Lecteur Média": `<svg viewBox="0 0 48 48"><rect x="5" y="8" width="38" height="32" rx="6" fill="#f37021"/><path d="M19 17l13 7-13 7z" fill="#fff"/></svg>`,
  };
  APPICON["Accueil"] = `<svg viewBox="0 0 48 48"><path d="M6 22L24 7l18 15v19H30V29H18v12H6z" fill="#1c79d8"/></svg>`;
  APPICON["Bureau"] = `<svg viewBox="0 0 48 48"><rect x="4" y="8" width="40" height="26" rx="3" fill="#1c79d8"/><rect x="16" y="36" width="16" height="4" rx="1" fill="#6b7a8f"/></svg>`;
  APPICON["Clé USB"] = `<svg viewBox="0 0 48 48"><rect x="14" y="16" width="20" height="28" rx="3" fill="#5f6b7a"/><rect x="18" y="4" width="12" height="13" fill="#c9d1dc"/><rect x="20" y="8" width="3" height="3" fill="#5f6b7a"/><rect x="25" y="8" width="3" height="3" fill="#5f6b7a"/></svg>`;
  APPICON["Installateur"] = `<svg viewBox="0 0 48 48"><rect x="6" y="12" width="36" height="28" rx="3" fill="#e6ebf2" stroke="#8a97a8" stroke-width="1.5"/><rect x="6" y="12" width="36" height="7" rx="3" fill="#8a97a8"/><path d="M24 22v12M18 29l6 6 6-6" stroke="#0f6cbd" stroke-width="3" fill="none" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
  APPICON["PDF"] = `<svg viewBox="0 0 48 48"><path d="M10 4h20l10 10v30H10z" fill="#fff" stroke="#9aa6b6" stroke-width="1.5"/><path d="M30 4v10h10" fill="#e6ebf2" stroke="#9aa6b6" stroke-width="1.5"/><rect x="6" y="24" width="26" height="12" rx="2" fill="#d93025"/><text x="19" y="33.5" font-family="Arial" font-size="9" font-weight="700" fill="#fff" text-anchor="middle">PDF</text></svg>`;
  APPICON["Edge"] = APPICON["Microsoft Edge"]; APPICON["Chrome"] = APPICON["Google Chrome"];
  /** Icône d'un fichier d'après son extension (dossier si aucune). */
  const fileIcon = n => {
    const e = (n.match(/\.([a-z0-9]+)$/i) || [])[1];
    const k = !e ? "Explorateur-dossier" : ({ docx: "Word", doc: "Word", xlsx: "Excel", xls: "Excel", pptx: "PowerPoint", ppt: "PowerPoint", txt: "Bloc-notes", jpg: "Photos", jpeg: "Photos", png: "Photos",
      mp3: "Musique", mp4: "Vidéos", exe: "Installateur", msi: "Installateur", pdf: "PDF", zip: "Documents" })[e.toLowerCase()] || "Bloc-notes";
    return k === "Explorateur-dossier" ? FOLDER_I("") : APPICON[k];
  };
  /** Icône d'application en SVG (null si inconnue). */
  const appIcon = name => APPICON[name] || null;
  /** Remplace les carrés de couleur des menus Démarrer et des icônes du bureau par les vraies icônes (d'après leur libellé). */
  function iconify(root) {
    root.querySelectorAll(".ico, .startmenu .grid > div").forEach(el => {
      const b = el.querySelector("b"); if (!b || b._ic) return;
      const name = el.textContent.trim(); const svg = appIcon(name); if (!svg) return;
      b._ic = 1; b.innerHTML = svg; b.style.background = "none"; b.style.borderRadius = "0";
      const sv = b.querySelector("svg"); sv.setAttribute("width", "100%"); sv.setAttribute("height", "100%");
    });
  }
  const TRAY = [
    `<svg viewBox="0 0 24 24" width="22" height="22"><path d="M6 15l6-6 6 6" stroke="#1b2330" stroke-width="2" fill="none" stroke-linecap="round"/></svg>`,
    `<svg viewBox="0 0 24 24" width="22" height="22"><path d="M2 9a15 15 0 0 1 20 0M5 12.5a10.5 10.5 0 0 1 14 0M8.2 16a6 6 0 0 1 7.6 0" stroke="#1b2330" stroke-width="2" fill="none" stroke-linecap="round"/><circle cx="12" cy="19.5" r="1.6" fill="#1b2330"/></svg>`,
    `<svg viewBox="0 0 24 24" width="22" height="22"><path d="M3 9h4l5-4v14l-5-4H3z" fill="#1b2330"/><path d="M15.5 8.5a5 5 0 0 1 0 7M18 6a8.5 8.5 0 0 1 0 12" stroke="#1b2330" stroke-width="1.8" fill="none" stroke-linecap="round"/></svg>`,
    `<svg viewBox="0 0 24 24" width="22" height="22"><rect x="2" y="7" width="18" height="10" rx="2" stroke="#1b2330" stroke-width="1.8" fill="none"/><rect x="4" y="9" width="11" height="6" fill="#1b2330"/><rect x="20.5" y="10" width="2" height="4" rx=".8" fill="#1b2330"/></svg>`];

  function scaleInto(inner, host, w, h) {      // place un « écran Windows » 1600x900 dans un écran de taille w x h
    inner.style.transform = `scale(${w / 1600}, ${h / 900})`;
    host.appendChild(inner);
  }

  /** Bureau Windows 11 (1600 x 900) : fond, icônes, barre des tâches, calque des fenêtres, curseur. */
  function desktop(host, w, h) {
    const root = $("div", "win");
    const wall = $("div", "wall", root); wall.innerHTML = BLOOM;
    const icons = $("div", "icons", root);
    const iconEls = ICONS.map(([n, c]) => { const d = $("div", "ico", icons); const svg = appIcon(n); d.innerHTML = svg ? `<b class="svgi">${svg}</b>${n}` : `<b style="background:${c}"></b>${n}`; return d; });
    const layer = $("div", "abs", root, { inset: "0" });
    const tb = $("div", "taskbar", root);
    const apps = $("div", "apps", tb);
    const appEls = ["Démarrer", "Rechercher", "Explorateur", "Microsoft Edge", "Word", "Excel", "PowerPoint", "Google Chrome"].map((n, i) => {
      const s = $("span", i === 0 ? "startbtn tbi" : "tbi", apps);
      s.innerHTML = appIcon(n); s.title = n;
      return s;
    });
    const tray = $("div", "tray", tb); TRAY.forEach(svg => { $("i", "", tray).innerHTML = svg; });
    $("div", "clock", tb).innerHTML = "14:05<br>24/11/2026";
    const over = $("div", "abs", root, { inset: "0" });              // menus, repères, curseur
    const cur = $("div", "cursor", over); cur.innerHTML = ARROW;
    scaleInto(root, host, w, h);
    return { root, icons: iconEls, layer, over, taskbar: tb, apps: appEls, cursor: cur };
  }

  function makeWindow(parent, title, opts) {
    opts = opts || {};
    const w = $("div", "wnd", parent);
    const tb = $("div", "tb", w);
    tb.innerHTML = `<span>${title}</span><div class="btns"><span class="min">&#8212;</span><span class="max">&#9744;</span><span class="close">&#10005;</span></div>`;
    const body = $("div", "body", w);
    if (opts.explorer !== false) {
      $("div", "side", body).innerHTML = [["Accueil", "Accueil"], ["Bureau", "Bureau"], ["Documents", "Documents"], ["Images", "Images"], ["Musique", "Musique"], ["Vidéos", "Vidéos"], ["Ce PC", "Ce PC"], ["Clé USB (E:)", "Clé USB"]]
        .map(([n, k]) => `<span class="sdi">${appIcon(k) || ""}${n}</span>`).join("");
      const f = $("div", "files", body);
      (opts.files || ["Cours", "Exercices", "Factures", "Photos", "Rapport", "CV", "Projets", "Musique", "Archives", "Notes", "Budget", "Modèles"])
        .forEach(n => { $("div", "", f).innerHTML = `<b class="fi">${fileIcon(n)}</b>${n}`; });
      w.files = f;
    }
    w.btn = n => tb.querySelector("." + n);
    w.body = body;
    return w;
  }

  function makeMenu(parent, items) {
    const m = $("div", "menu", parent);
    items.forEach(it => { if (it === "-") $("hr", "", m); else $("div", "", m).textContent = it; });
    m.item = i => m.querySelectorAll("div")[i];
    return m;
  }

  // ------------------------------------------------------------------ API des leçons
  function api(L) {
    const S = (i, f) => {                                // instant dans la phrase i : f < 1 = fraction, sinon secondes
      const s = L.sentences[clamp(i, 0, L.sentences.length - 1)];
      f = f == null ? 0 : f;
      return f <= 1 && f >= 0 ? s[0] + (s[1] - s[0]) * f : s[0] + f;
    };
    const E = {
      S, $, svgPower, ARROW, RESIZE, MOVE, desktop, makeWindow, makeMenu, ease, easeOut, keys, appIcon, iconify, fileIcon,
      world: null, hud: null,
      track(fn) { tracks.push(fn); },
      set(cls) { const s = $("div", "set " + (cls || ""), E.world); return s; },
      /** Visible entre a et b (fondu). */
      show(el, a, b, fade) { el.style.opacity = 0; tracks.push(t => { const v = window01(t, a, b, fade); el.style.opacity = v; el.style.visibility = v > 0 ? "visible" : "hidden"; }); },
      /** Présent dans la mise en page uniquement entre a et b (display). */
      only(el, a, b) { tracks.push(t => { const v = t >= a && t < b ? "" : "none"; if (el.style.display !== v) el.style.display = v; }); },
      /** Classe CSS active entre a et b. */
      cls(el, c, a, b) { tracks.push(t => el.classList.toggle(c, t >= a && t <= b)); },
      /** Caméra : [[t, cx, cy, zoom, durée]] — centre l'image sur (cx, cy) avec le zoom donné. */
      camera(list) {
        const k = list.map(x => [x[0], [x[1], x[2], x[3]], x[4]]);
        tracks.push(t => {
          const [cx, cy, z] = keys(k, t, [W / 2, H / 2, 1]);
          let tx = W / 2 - cx * z, ty = H / 2 - cy * z;
          tx = clamp(tx, W - W * z, 0); ty = clamp(ty, H - H * z, 0);
          E.world.style.transform = `translate(${tx}px,${ty}px) scale(${z})`;
        });
      },
      /** Position animée d'un élément : [[t, x, y, durée]]. */
      move(el, list) {
        const k = list.map(x => [x[0], [x[1], x[2]], x[3]]);
        tracks.push(t => { const [x, y] = keys(k, t, [0, 0]); el.style.left = x + "px"; el.style.top = y + "px"; });
      },
      /** Valeur numérique animée appliquée par fn(v). */
      anim(list, fn) { tracks.push(t => fn(keys(list, t, list[0][1]), t)); },
      /** Clic (onde) à l'instant t, à la position (x, y) du calque. */
      click(layer, t, x, y, n) {
        for (let k = 0; k < (n || 1); k++) {
          const r = $("div", "ripple", layer);
          const t0 = t + k * 0.22;
          tracks.push(tt => {
            const p = (tt - t0) / 0.55;
            r.style.display = p >= 0 && p <= 1 ? "block" : "none";
            if (p >= 0 && p <= 1) { const s = 1 + p * 4; r.style.left = x + "px"; r.style.top = y + "px"; r.style.transform = `scale(${s})`; r.style.opacity = 1 - p; }
          });
        }
      },
      /** Repère (cercle orange) autour d'une zone, visible entre a et b. */
      ring(layer, x, y, r, a, b) {
        const e = $("div", "ring", layer, { left: (x - r) + "px", top: (y - r) + "px", width: 2 * r + "px", height: 2 * r + "px" });
        tracks.push(t => { const v = window01(t, a, b, 0.3); e.style.opacity = v; const p = (t - a) * 3; e.style.transform = `scale(${1 + 0.06 * Math.sin(p)})`; e.style.display = v > 0 ? "block" : "none"; });
        return e;
      },
      /** Carte d'explication (au-dessus de la scène) : glisse et apparaît entre a et b. */
      card(html, a, b, pos) {
        const c = $("div", "card", E.hud, Object.assign({ right: "40px", top: "130px" }, pos || {}));
        c.innerHTML = html;
        tracks.push(t => { const v = window01(t, a, b, 0.4); c.style.opacity = v; c.style.display = v > 0 ? "block" : "none"; c.style.transform = `translateY(${(1 - easeOut((t - a) / 0.5)) * 30}px)`; });
        return c;
      },
    };
    return E;
  }

  // ------------------------------------------------------------------ lecteur
  const params = new URLSearchParams(location.search);
  const bridge = window.HM_ANDROID || null;      // pont Android (voix de synthèse, fermeture)

  window.HM = {
    lesson(L) {
      const stage = $("div", "", document.body); stage.id = "stage";
      const world = $("div", "", stage); world.id = "world";
      const hud = $("div", "", stage); hud.id = "hud";
      const E = api(L); E.world = world; E.hud = hud;
      // durée de chaque phrase : calée sur la voix, ou estimée pour la voix de synthèse
      if (!L.sentences) {
        let t = 0.6; L.sentences = L.texts.map(s => { const d = Math.max(1.6, s.length / 14.5); const r = [t, t + d]; t += d + 0.55; return r; });
      }
      L.duration = L.duration || L.sentences[L.sentences.length - 1][1] + 1.2;
      L.build(E);
      iconify(world);
      // étape en cours
      const step = $("div", "step fade", hud);
      const steps = L.steps || [];
      tracks.push(t => {
        let k = -1;
        for (let i = 0; i < steps.length; i++) if (t >= E.S(steps[i][0]) - 0.25) k = i;
        step.style.opacity = k >= 0 ? 1 : 0;
        if (k >= 0) {
          const html = `<b>Étape ${k + 1} sur ${steps.length}</b>${steps[k][1]}`;
          if (step._h !== html) { step.innerHTML = html; step._h = html; step.animate([{ transform: "translateX(-14px)", opacity: .3 }, { transform: "none", opacity: 1 }], { duration: 350, easing: "ease-out" }); }
        }
      });
      fit(stage);
      window.addEventListener("resize", () => fit(stage));
      const render = t => { for (const f of tracks) f(t); };

      // --- image fixe (contrôle et captures) ---
      window.HM.duration = L.duration;
      if (params.has("t")) { render(parseFloat(params.get("t"))); document.body.dataset.ready = "1"; window.HM.render = render; return; }

      // --- commandes ---
      const big = $("button", "", document.body); big.id = "big"; big.innerHTML = "&#9654;";
      const back = $("button", "", document.body); back.id = "back"; back.innerHTML = "&#8592;";
      back.onclick = () => { if (bridge && bridge.close) bridge.close(); else history.back(); };
      const bar = $("div", "", document.body); bar.id = "controls";
      const pp = $("button", "", bar); pp.innerHTML = "&#10074;&#10074;";
      const rr = $("button", "", bar); rr.innerHTML = "&#8634;";
      const track = $("div", "", bar); track.id = "bar"; const fill = $("i", "", track); const knob = $("b", "", track);
      const time = $("div", "", bar); time.id = "time";
      const fmt = s => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, "0")}`;

      // horloge : l'audio de la voix, ou une horloge interne + voix de synthèse phrase par phrase
      const audio = L.audio ? new Audio(L.audio) : null;
      let playing = false, t0 = 0, tStart = 0, spoken = -1, hideTimer = 0;
      const now = () => audio ? audio.currentTime : (playing ? tStart + (performance.now() - t0) / 1000 : tStart);
      function play() {
        if (now() >= L.duration - 0.05) seek(0);
        playing = true; big.classList.add("hide"); pp.innerHTML = "&#10074;&#10074;";
        if (audio) audio.play(); else { t0 = performance.now(); }
        autoHide();
      }
      function pause() {
        if (!audio) tStart = now();
        playing = false; pp.innerHTML = "&#9654;"; bar.classList.remove("hide");
        if (audio) audio.pause();
        if (bridge && bridge.stop) bridge.stop();
      }
      function seek(t) {
        t = clamp(t, 0, L.duration);
        if (audio) audio.currentTime = t; else { tStart = t; t0 = performance.now(); }
        spoken = -1; if (bridge && bridge.stop) bridge.stop();
        L.sentences.forEach((s, i) => { if (s[1] < t) spoken = i; });
      }
      function autoHide() { clearTimeout(hideTimer); hideTimer = setTimeout(() => { if (playing) bar.classList.add("hide"); }, 2600); }
      window.HM.pause = () => { if (playing) pause(); };
      big.onclick = play;
      pp.onclick = e => { e.stopPropagation(); playing ? pause() : play(); };
      rr.onclick = e => { e.stopPropagation(); seek(0); play(); };
      stage.onclick = () => { bar.classList.toggle("hide"); autoHide(); };
      const scrub = e => { const r = track.getBoundingClientRect(); const x = (e.touches ? e.touches[0].clientX : e.clientX); seek((x - r.left) / r.width * L.duration); render(now()); };
      track.addEventListener("click", e => { e.stopPropagation(); scrub(e); });
      track.addEventListener("touchmove", e => { e.stopPropagation(); scrub(e); }, { passive: true });
      if (audio) audio.onended = () => { playing = false; pp.innerHTML = "&#9654;"; bar.classList.remove("hide"); big.innerHTML = "&#8634;"; big.classList.remove("hide"); };

      function frame() {
        let t = now();
        if (!audio && playing && t >= L.duration) { playing = false; tStart = L.duration; t = L.duration; big.innerHTML = "&#8634;"; big.classList.remove("hide"); bar.classList.remove("hide"); }
        // voix de synthèse : lit chaque phrase à son début
        if (!audio && playing && bridge && bridge.speak) {
          for (let i = spoken + 1; i < L.sentences.length; i++) {
            if (t >= L.sentences[i][0]) { bridge.speak(L.texts[i]); spoken = i; } else break;
          }
        }
        render(t);
        const p = t / L.duration * 100;
        fill.style.width = p + "%"; knob.style.left = p + "%";
        time.textContent = `${fmt(t)} / ${fmt(L.duration)}`;
        requestAnimationFrame(frame);
      }
      render(0);
      requestAnimationFrame(frame);
      document.body.dataset.ready = "1";
      if (params.get("autoplay") === "1") play();
    }
  };

  function fit(stage) {
    const s = Math.min(innerWidth / W, innerHeight / H);
    stage.style.transform = `translate(${-W * s / 2}px, ${-H * s / 2}px) scale(${s})`;
  }
})();
