"use strict";
/* MARWA SERVER MANAGER — console d'administration (aucune dépendance externe). */
const $ = (s, r = document) => r.querySelector(s);
const esc = v => String(v ?? "").replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const fmtDate = d => !d || d.startsWith("0001") ? "—" : new Date(d).toLocaleString("fr-FR");
const fmtSize = n => n > 1048576 ? (n / 1048576).toFixed(1) + " Mo" : n > 1024 ? (n / 1024).toFixed(0) + " Ko" : (n || 0) + " o";
let CSRF = "", USER = "", current = "dashboard";
const SEV = { critical: "Critique", error: "Erreur", warning: "Avertissement", info: "Information" };
const COLORS = { ok: "VERT", warning: "ORANGE", error: "ROUGE", critical: "ROUGE", unknown: "GRIS", unconfigured: "GRIS" };

const MENU = [
  ["dashboard", "🏠", "Tableau de bord"], ["diagnostic", "🩺", "Diagnostic intelligent"], ["autoconfig", "⚙️", "Configuration automatique"],
  ["network", "🌐", "Réseau et adresse IP"], ["router", "📡", "Routeur et ports"], ["apps", "🧩", "Applications hébergées"],
  ["domains", "🔤", "Domaines et DNS"], ["certs", "🔒", "Certificats SSL"], ["monitor", "📈", "Surveillance"],
  ["security", "🛡️", "Sécurité"], ["database", "🗄️", "Base de données"], ["logs", "📜", "Journaux système"],
  ["reports", "📄", "Rapports"], ["backups", "💾", "Sauvegardes et restauration"], ["settings", "🔧", "Paramètres"]];

/* ---------- API ---------- */
async function api(method, path, body) {
  const opt = { method, headers: { "X-Marwa-Csrf": CSRF }, credentials: "same-origin" };
  if (body !== undefined) { opt.headers["Content-Type"] = "application/json"; opt.body = JSON.stringify(body); }
  const r = await fetch(path, opt);
  if (r.status === 401 && !path.startsWith("/api/auth")) { showLogin(false); throw new Error("Session expirée"); }
  const ct = r.headers.get("Content-Type") || "";
  const data = ct.includes("json") ? await r.json() : await r.text();
  if (!r.ok) throw new Error((data && data.error) || ("Erreur " + r.status));
  return data;
}
const get = p => api("GET", p);
async function job(path, body, text, method = "POST") {
  busy(text || "Opération en cours…");
  try {
    let j = await api(method, path, body);
    while (j.status === "running") { await sleep(1200); j = await get("/api/jobs/" + j.id); }
    if (j.status === "error") throw new Error(j.error);
    return j.result;
  } finally { busy(null); }
}
const sleep = ms => new Promise(r => setTimeout(r, ms));
function busy(t) { $("#busy").classList.toggle("hidden", !t); if (t) $("#busyText").textContent = t; }
function toast(msg, kind = "") { const d = document.createElement("div"); d.className = "toast " + kind; d.textContent = msg; $("#toasts").appendChild(d); setTimeout(() => d.remove(), kind === "error" ? 9000 : 5000); }
function modal(title, html, buttons) {
  return new Promise(res => {
    $("#mTitle").textContent = title; $("#mBody").innerHTML = html; const a = $("#mActions"); a.innerHTML = "";
    for (const [label, val, cls] of buttons) { const b = document.createElement("button"); b.className = "btn " + (cls || ""); b.textContent = label; b.onclick = () => { $("#modal").classList.add("hidden"); res(val === "form" ? collect($("#mBody")) : val); }; a.appendChild(b); }
    $("#modal").classList.remove("hidden");
  });
}
const confirmBox = (title, html, ok = "Autoriser et exécuter") => modal(title, html, [["Annuler", false, "ghost"], [ok, true, "primary"]]);
function collect(root) { const o = {}; root.querySelectorAll("[name]").forEach(i => { o[i.name] = i.type === "checkbox" ? i.checked : i.value; }); return o; }
async function act(fn) { try { await fn(); } catch (e) { toast(e.message, "error"); } }

/* ---------- auth ---------- */
async function boot() {
  const st = await get("/api/auth/state");
  $("#version").textContent = "Version " + st.version;
  if (st.authenticated) { CSRF = st.csrf; USER = st.user; startApp(); } else showLogin(st.setup_required);
}
let setupMode = false;
function showLogin(setup) {
  setupMode = setup; $("#app").classList.add("hidden"); $("#login").classList.remove("hidden");
  $("#lPass2Wrap").classList.toggle("hidden", !setup);
  $("#loginIntro").textContent = setup ? "Première utilisation : créez le compte administrateur (10 caractères minimum, majuscules, minuscules et chiffres)." : "Connexion administrateur";
  $("#loginBtn").textContent = setup ? "Créer le compte" : "Se connecter";
}
$("#loginForm").addEventListener("submit", async e => {
  e.preventDefault(); $("#loginErr").textContent = "";
  const body = { username: $("#lUser").value, password: $("#lPass").value };
  if (setupMode && body.password !== $("#lPass2").value) { $("#loginErr").textContent = "Les mots de passe ne correspondent pas."; return; }
  try { const r = await api("POST", setupMode ? "/api/auth/setup" : "/api/auth/login", body); CSRF = r.csrf; USER = r.user; $("#lPass").value = ""; startApp(); }
  catch (err) { $("#loginErr").textContent = err.message; }
});
$("#logout").onclick = () => act(async () => { await api("POST", "/api/auth/logout"); showLogin(false); });
$("#bell").onclick = () => go("notifications");

function startApp() {
  $("#login").classList.add("hidden"); $("#app").classList.remove("hidden"); $("#who").textContent = USER;
  $("#nav").innerHTML = MENU.map(([k, i, l]) => `<a data-nav="${k}"><i>${i}</i>${esc(l)}</a>`).join("");
  go(location.hash.slice(1) || "dashboard"); refreshBadge(); setInterval(refreshBadge, 30000);
}
$("#nav").addEventListener("click", e => { const a = e.target.closest("[data-nav]"); if (a) go(a.dataset.nav); });
async function refreshBadge() {
  try { const d = await get("/api/dashboard"); const u = $("#unread"); u.textContent = d.unread; u.classList.toggle("hidden", !d.unread); $("#ks").classList.toggle("hidden", !d.dashboard.kill_switch); } catch (e) { }
}
function go(v) {
  if (!VIEWS[v]) v = "dashboard"; current = v; location.hash = v;
  document.querySelectorAll("#nav a").forEach(a => a.classList.toggle("active", a.dataset.nav === v));
  const m = MENU.find(x => x[0] === v); $("#title").textContent = m ? m[2] : "Notifications";
  $("#view").innerHTML = '<div class="muted">Chargement…</div>';
  act(() => VIEWS[v]($("#view")));
}
const reload = () => go(current);

/* delegated actions */
const ACT = {};
$("#view").addEventListener("click", e => { const b = e.target.closest("[data-act]"); if (b && ACT[b.dataset.act]) { e.preventDefault(); act(() => ACT[b.dataset.act](b.dataset, b)); } });
$("#view").addEventListener("submit", e => { const f = e.target.closest("form[data-submit]"); if (f && ACT[f.dataset.submit]) { e.preventDefault(); act(() => ACT[f.dataset.submit](collect(f), f)); } });

/* ---------- helpers ---------- */
const tile = (k, v, s, st) => `<div class="tile ${st || "gray"}"><div class="k"><span class="dot ${st || "gray"}"></span>${esc(k)}</div><div class="v">${esc(v)}</div><div class="s">${esc(s || "")}</div></div>`;
const pill = (t, c) => `<span class="pill ${c || ""}">${esc(t)}</span>`;
const sevPill = s => pill(SEV[s] || s, s);
function table(cols, rows, empty = "Aucun élément.") {
  if (!rows.length) return `<p class="muted">${esc(empty)}</p>`;
  return `<table><thead><tr>${cols.map(c => `<th>${esc(c)}</th>`).join("")}</tr></thead><tbody>${rows.map(r => `<tr>${r.map(c => `<td>${c}</td>`).join("")}</tr>`).join("")}</tbody></table>`;
}
function findingHTML(f, fixdesc) {
  const status = f.status === "fixed" ? pill("Corrigé et vérifié", "ok") : f.status === "failed" ? pill("Échec de réparation", "error") : f.status === "not_fixed" ? pill("Toujours présent", "warning") : "";
  return `<div class="finding ${f.severity}"><div class="head"><h4>${sevPill(f.severity)} ${esc(f.title)} ${status}</h4>
  ${f.auto_fix && f.status !== "fixed" ? `<button class="btn primary small" data-act="fix" data-id="${f.id}" data-desc="${esc(fixdesc[f.fix_id] || f.fix_id)}">Réparer automatiquement</button>` : ""}</div>
  <dl><dt>1. Problème</dt><dd>${esc(f.title)}</dd><dt>2. Gravité</dt><dd>${esc(SEV[f.severity])}</dd><dt>3. Composant</dt><dd>${esc(f.component)}</dd>
  ${f.cause ? `<dt>4. Cause probable</dt><dd>${esc(f.cause)}</dd>` : ""}${f.result ? `<dt>5. Résultat du diagnostic</dt><dd>${esc(f.result)}</dd>` : ""}
  ${f.solution ? `<dt>6. Solution recommandée</dt><dd>${esc(f.solution)}</dd>` : ""}
  <dt>7. Réparation automatique</dt><dd>${f.auto_fix ? "Possible après votre autorisation : " + esc(fixdesc[f.fix_id] || "") : "Non — intervention manuelle ou extérieure requise"}</dd>
  ${f.fix_result ? `<dt>8. Résultat après réparation</dt><dd>${esc(f.fix_result)}</dd>` : ""}</dl></div>`;
}
function treeHTML(nodes) {
  if (!nodes) return "";
  const blockIdx = nodes.findIndex(n => n.status === "fail");
  return `<ul class="tree">${nodes.map((n, i) => `<li class="${i === blockIdx ? "block" : ""}"><span class="n">${n.layer}</span><span class="dot ${n.status}"></span><span class="name">${esc(n.name)}${i === blockIdx ? " ⟵ point de blocage" : ""}</span><span>${esc(n.detail)}${n.advice ? `<br><span class="muted small">${esc(n.advice)}</span>` : ""}</span></li>`).join("")}</ul>`;
}
ACT.fix = async d => {
  if (!await confirmBox("Autoriser la réparation", `<p>${esc(d.desc)}</p><p class="muted">Une sauvegarde est créée avant toute modification sensible. Le résultat sera vérifié par un nouveau test.</p>`)) return;
  const o = await job(`/api/findings/${d.id}/fix?confirm=yes`, undefined, "Réparation puis vérification…");
  toast(o.message, o.status === "fixed" ? "ok" : "error"); reload();
};

/* ---------- views ---------- */
const VIEWS = {};

VIEWS.dashboard = async v => {
  const r = await get("/api/dashboard"), d = r.dashboard;
  const st = x => x === "ok" ? "ok" : x === "warning" || x === "unverified" ? "warning" : x === "error" || x === "critical" ? "error" : "gray";
  const ext = { ok: "Confirmé depuis Internet", error: "Inaccessible", unverified: "Non vérifié", unknown: "Non testé" }[d.external_access];
  v.innerHTML = `<div class="hero"><button class="btn big primary" data-act="analyze">ANALYSER ET CONFIGURER MON SERVEUR</button>
  <button class="btn big alt" data-act="exttest">TESTER L'ACCÈS DEPUIS INTERNET</button></div>
  ${d.platform !== "windows" ? `<div class="note warn">Exécution hors Windows (${esc(d.platform)}) : les diagnostics et configurations Windows sont indisponibles.</div>` : ""}
  <div class="grid">
  ${tile("État général du serveur", { ok: "Opérationnel", warning: "Avertissements", error: "Problèmes détectés", critical: "Problèmes critiques", unknown: "Non analysé" }[d.overall], COLORS[d.overall] || "GRIS", st(d.overall))}
  ${tile("Adresse IP locale", d.local_ip || "—", d.hostname + " " + (d.os || ""), d.local_ip ? "ok" : "gray")}
  ${tile("Adresse IP publique", d.public_ip || "—", d.public_ipv6 ? "IPv6 " + d.public_ipv6 : "NAT : " + (d.nat || "inconnu"), d.public_ip ? (d.nat === "cgnat" || d.nat === "double_nat" ? "error" : "ok") : "gray")}
  ${tile("Connexion Internet", { ok: "Active", error: "Absente", unknown: "Non testée" }[d.internet], "", st(d.internet))}
  ${tile("Accès extérieur", ext, d.external_at && !d.external_at.startsWith("0001") ? "testé le " + fmtDate(d.external_at) : "", st(d.external_access))}
  ${tile("Applications hébergées", d.apps, d.published + " publiée(s)", d.apps ? "ok" : "gray")}
  ${tile("Domaines actifs", d.domains, "", d.domains ? "ok" : "gray")}
  ${tile("Ports configurés", d.ports, `proxy ${d.http_port}/${d.https_port}`, d.ports ? "ok" : "gray")}
  ${tile("État HTTPS", d.certs_total ? `${d.certs_valid}/${d.certs_total} certificat(s) valide(s)` : "Non configuré", "", st(d.https === "unconfigured" ? "x" : d.https))}
  ${tile("Erreurs", d.errors, d.warnings + " avertissement(s)", d.errors ? "error" : d.warnings ? "warning" : d.last_diagnostic_id ? "ok" : "gray")}
  ${tile("Dernier diagnostic", d.last_diagnostic_id ? fmtDate(d.last_diagnostic) : "Jamais", d.last_diagnostic_id ? "#" + d.last_diagnostic_id : "Lancez une analyse", d.last_diagnostic_id ? "ok" : "gray")}
  ${tile("Reverse proxy", d.proxy.running ? "En fonctionnement" : "Arrêté", `${d.proxy.requests} requêtes, ${d.proxy.blocked} bloquées`, d.proxy.running ? (d.proxy.http_error || d.proxy.https_error ? "warning" : "ok") : "error")}
  </div><p class="muted small">Légende : <span class="dot ok"></span>VERT opérationnel <span class="dot warning"></span>ORANGE avertissement <span class="dot error"></span>ROUGE problème <span class="dot gray"></span>GRIS non configuré. Surveillance : dernier cycle ${fmtDate(r.monitor_last)}.</p>`;
};
ACT.analyze = async () => {
  const d = await job("/api/diagnostics?kind=full", undefined, "Analyse complète : système, réseau, IP publique, NAT, routeur, pare-feu, applications, DNS, HTTPS…");
  toast("Diagnostic terminé : " + d.summary); go("autoconfig");
};
ACT.exttest = async () => {
  const r = await modal("Tester l'accès depuis Internet", `<p>Le test est réalisé depuis des points de contrôle <b>extérieurs</b> (sonde MARWA et/ou check-host.net). Votre adresse IP publique et vos noms de domaine leur sont communiqués.</p>
  <label class="chk"><input type="checkbox" name="isp"> Autoriser une redirection de port temporaire (10 min) pour détecter un filtrage des ports 80/443 par l'opérateur</label>`, [["Annuler", false, "ghost"], ["Lancer le test", "form", "primary"]]);
  if (!r) return;
  const d = await job("/api/external-test" + (r.isp ? "?allow_temp_port=1&confirm=yes" : ""), undefined, "Test depuis Internet en cours (jusqu'à 1 minute)…");
  toast("Test terminé : " + d.summary); go("diagnostic");
};

VIEWS.diagnostic = async v => {
  const list = await get("/api/diagnostics");
  if (!list || !list.length) { v.innerHTML = `<div class="card"><p>Aucun diagnostic n'a encore été effectué.</p><button class="btn primary" data-act="analyze">Lancer l'analyse complète</button></div>`; return; }
  const sel = v.dataset.diag || list[0].id;
  const r = await get("/api/diagnostics/" + sel), d = r.diagnostic, trees = r.trees || {};
  const fs = d.findings || [];
  const order = ["critical", "error", "warning", "info"];
  v.innerHTML = `<div class="card"><div class="row"><b>Diagnostic #${d.id}</b> ${pill(d.kind)} ${sevPill(d.overall === "ok" ? "info" : d.overall)} <span class="muted">${fmtDate(d.started_at)} — ${esc(d.summary)}</span>
  <span class="row end"><select id="diagSel">${list.map(x => `<option value="${x.id}" ${x.id == sel ? "selected" : ""}>#${x.id} ${esc(x.kind)} ${fmtDate(x.started_at)}</option>`).join("")}</select>
  <button class="btn" data-act="analyze">Nouvelle analyse</button><button class="btn" data-act="exttest">Tester depuis Internet</button><button class="btn" data-act="mkreport" data-id="${d.id}">Rapport PDF</button></span></div></div>
  <div class="card"><h3>Arbre de diagnostic <small>— de l'application jusqu'à Internet, le premier point rouge est le blocage</small></h3>
  ${Object.keys(trees).map(k => `<h4>${k === "_global" ? "Serveur (ports 80/443)" : esc(k)}</h4>${treeHTML(trees[k])}`).join("") || '<p class="muted">Aucun arbre.</p>'}</div>
  ${order.map(s => { const l = fs.filter(f => f.severity === s); return l.length ? `<div class="card"><h3>${SEV[s]} (${l.length})</h3>${l.map(f => findingHTML(f, r.fix_descriptions)).join("")}</div>` : ""; }).join("")}`;
  $("#diagSel").onchange = e => { v.dataset.diag = e.target.value; act(() => VIEWS.diagnostic(v)); };
};
ACT.mkreport = async d => { const rep = await job("/api/reports?diagnostic=" + d.id, undefined, "Génération du rapport PDF…"); toast("Rapport généré"); location.href = `/api/reports/${rep.id}/download`; };

VIEWS.autoconfig = async v => {
  let r;
  try { r = await get("/api/diagnostics/latest"); } catch (e) { v.innerHTML = `<div class="card"><p>Lancez d'abord l'analyse.</p><button class="btn big primary" data-act="analyze">ANALYSER ET CONFIGURER MON SERVEUR</button></div>`; return; }
  const d = r.diagnostic, fs = (d.findings || []);
  const fixable = fs.filter(f => f.auto_fix && f.status !== "fixed");
  const manual = fs.filter(f => !f.auto_fix && f.severity !== "info");
  v.innerHTML = `<div class="note">Analyse #${d.id} du ${fmtDate(d.started_at)} — ${esc(d.summary)}. Chaque correction est exécutée <b>uniquement après votre autorisation</b>, précédée d'une sauvegarde, journalisée, réversible depuis « Journaux système », puis <b>vérifiée</b> par un nouveau test.</div>
  <div class="card"><h3>Corrections automatiques proposées (${fixable.length})</h3>
  ${fixable.length ? `<form id="fixForm">${fixable.map(f => `<label class="chk"><input type="checkbox" name="f${f.id}" checked> ${sevPill(f.severity)} <b>${esc(f.title)}</b> — ${esc(r.fix_descriptions[f.fix_id] || "")}</label>`).join("")}</form>
  <div class="row mt"><button class="btn primary" data-act="applyall">Autoriser et appliquer la sélection</button><button class="btn" data-act="analyze">Relancer l'analyse</button></div>` : '<p class="muted">Aucune correction automatique en attente.</p><button class="btn" data-act="analyze">Relancer l\'analyse</button>'}
  <div id="fixRes"></div></div>
  <div class="card"><h3>Actions nécessitant une intervention (${manual.length})</h3>${manual.map(f => findingHTML(f, r.fix_descriptions)).join("") || '<p class="muted">Aucune.</p>'}</div>`;
};
ACT.applyall = async () => {
  const sel = collect($("#fixForm")); const ids = Object.keys(sel).filter(k => sel[k]).map(k => +k.slice(1));
  if (!ids.length) return toast("Aucune correction sélectionnée");
  if (!await confirmBox("Autoriser les corrections", `<p>${ids.length} correction(s) vont être appliquées l'une après l'autre, chacune suivie d'une vérification.</p>`)) return;
  const res = await job("/api/fixes/apply-all?confirm=yes", { finding_ids: ids }, "Application et vérification des corrections…");
  await VIEWS.autoconfig($("#view"));
  $("#fixRes").innerHTML = `<h3 class="mt">Résultats vérifiés</h3>` + table(["Correction", "Résultat", "Détail"], res.map(o => [esc(o.action || o.fix_id), o.status === "fixed" ? pill("Corrigé et vérifié", "ok") : o.status === "not_fixed" ? pill("Toujours présent", "warning") : pill("Échec", "error"), esc(o.message)]));
};

VIEWS.network = async v => {
  const r = await get("/api/network"), n = r.network, c = r.connectivity, p = n.primary;
  v.innerHTML = `<div class="grid2"><div class="card"><h3>Carte réseau principale</h3>${p ? `<div class="kv"><div>Interface</div><div>${esc(p.name)} — ${esc(p.description)}</div><div>État / débit</div><div>${esc(p.status)} — ${esc(p.link_speed)}</div>
  <div>Adresse IP</div><div>${esc((p.ipv4 || []).join(", "))} / ${esc(p.mask)} (préfixe ${p.prefix_len})</div><div>Attribution</div><div>${p.dhcp ? pill("DHCP", "warning") : pill("Statique", "ok")}</div>
  <div>Passerelle</div><div>${esc(p.gateway)}</div><div>Serveurs DNS</div><div>${esc((p.dns || []).join(", "))}</div><div>IPv6</div><div>${esc((p.ipv6 || []).join(", ") || "—")}</div>
  <div>Conflit d'adresse</div><div>${p.duplicate && p.duplicate.length ? pill("Conflit : " + p.duplicate.join(", "), "red") : pill("Aucun", "ok")}</div><div>Profil réseau</div><div>${esc(p.profile)}</div></div>` : '<p class="muted">Aucune carte avec passerelle. ' + esc(n.note || "") + "</p>"}</div>
  <div class="card"><h3>Connexion Internet</h3><div class="kv"><div>État</div><div>${c.online ? pill("En ligne", "ok") : pill("Hors ligne", "red")}</div><div>Passerelle joignable</div><div>${c.gateway_reachable ? "oui (" + c.gateway_rtt_ms + " ms)" : "non"}</div>
  <div>DNS</div><div>${c.dns_works ? "fonctionnel" : "en échec"}</div><div>Latence / gigue</div><div>${c.latency_ms} ms / ${c.jitter_ms} ms</div><div>Échecs</div><div>${c.loss_pct} %</div><div>Débit descendant</div><div>${c.download_mbps ? c.download_mbps + " Mbit/s" : "non mesuré"}</div></div>
  ${(c.errors || []).length ? `<p class="error-text">${esc(c.errors.join(" ; "))}</p>` : ""}<div class="row mt"><button class="btn" data-act="speed">Mesurer le débit</button><button class="btn" data-act="pubip">Détecter l'IP publique</button></div><div id="pub"></div></div></div>
  <div class="card"><h3>Toutes les interfaces</h3>${table(["Interface", "État", "IPv4", "Passerelle", "DNS", "DHCP"], (n.adapters || []).map(a => [esc(a.name), esc(a.status), esc((a.ipv4 || []).join(", ")), esc(a.gateway), esc((a.dns || []).join(", ")), a.dhcp ? "oui" : "non"]))}</div>
  <div class="card"><h3>Historique de l'adresse IP publique</h3>${table(["Date", "IPv4", "IPv6"], (r.ip_history || []).map(h => [fmtDate(h.ts), esc(h.ipv4), esc(h.ipv6)]), "Aucun historique.")}</div>
  ${p ? `<div class="card"><h3>Adresse IP locale stable (IP statique)</h3><div class="note warn">Recommandé : une réservation DHCP sur le routeur. Sinon, configurez une IP statique : la configuration actuelle est sauvegardée et un retour automatique en DHCP est effectué si la connexion est perdue.</div>
  <form class="f" data-submit="static"><input type="hidden" name="interface_index" value="${p.index}"><label>Adresse IP<input name="ip" value="${esc((p.ipv4 || [])[0])}"></label><label>Longueur de préfixe<input name="prefix_len" value="${p.prefix_len}"></label>
  <label>Passerelle<input name="gateway" value="${esc(p.gateway)}"></label><label>DNS (séparés par des virgules)<input name="dns" value="${esc((p.dns || []).join(", "))}"></label><div class="full row"><button class="btn primary">Appliquer l'IP statique</button></div></form></div>` : ""}`;
};
ACT.speed = async () => { busy("Mesure du débit (téléchargement de test)…"); try { const x = await get("/api/network?speed=1"); toast("Débit descendant : " + (x.connectivity.download_mbps || 0) + " Mbit/s", "ok"); } finally { busy(null); } reload(); };
ACT.pubip = async () => { busy("Détection de l'adresse publique…"); try { const r = await get("/api/publicip"); $("#pub").innerHTML = `<div class="kv mt"><div>IPv4</div><div>${esc(r.ipv4 || "non détectée")} (${esc(r.ipv4_class || "")}, ${r.ipv4_agree}/${r.ipv4_sources} services)</div><div>IPv6</div><div>${esc(r.ipv6 || "aucune")}</div></div>`; } finally { busy(null); } };
ACT.static = async f => {
  const body = { interface_index: +f.interface_index, ip: f.ip.trim(), prefix_len: +f.prefix_len, gateway: f.gateway.trim(), dns: f.dns.split(",").map(s => s.trim()).filter(Boolean) };
  if (!await confirmBox("Configurer une IP statique", `<p>IP ${esc(body.ip)}/${body.prefix_len}, passerelle ${esc(body.gateway)}, DNS ${esc(body.dns.join(", "))}.</p><p class="muted">La connexion peut être brièvement interrompue.</p>`)) return;
  await job("/api/network/static-ip?confirm=yes", body, "Configuration de l'IP statique et vérification de la connexion…"); toast("IP statique appliquée et connexion vérifiée", "ok"); reload();
};

VIEWS.router = async v => {
  const [ports, alts] = await Promise.all([get("/api/ports"), get("/api/router/alternatives")]);
  let fw = null, fwErr = ""; try { fw = await get("/api/firewall"); } catch (e) { fwErr = e.message; }
  v.innerHTML = `<div class="card"><h3>Routeur</h3><p class="muted">La découverte interroge la passerelle en UPnP, NAT-PMP et PCP, lit l'adresse WAN et classe la situation (NAT simple, double NAT, CGNAT).</p><button class="btn primary" data-act="discover">Détecter le routeur</button><div id="rt"></div></div>
  <div class="card"><h3>Ajouter une redirection de port</h3><form class="f" data-submit="addmap"><label>Port externe<input name="external" value="80"></label><label>Port interne (ce serveur)<input name="internal" value="${ports.http_port}"></label><div class="row full"><button class="btn primary">Créer la redirection</button><span class="muted small">Les ports de bases de données et d'administration sont refusés.</span></div></form></div>
  <div class="grid2"><div class="card"><h3>Ports en écoute sur ce serveur</h3>${ports.error ? `<p class="error-text">${esc(ports.error)}</p>` : ""}${table(["Port", "Adresse", "Processus", "Service", ""], (ports.listeners || []).map(l => [l.port, esc(l.address), esc(l.process), esc(l.service), ports.database_ports[l.port] && l.address !== "127.0.0.1" && l.address !== "::1" ? pill("Base exposée au réseau", "orange") : ""]))}</div>
  <div class="card"><h3>Ports configurés par MARWA</h3>${table(["Port interne", "Externe", "Usage", "Pare-feu", "Routeur", "État"], (ports.configured || []).map(p => [p.port, p.external_port || "—", esc(p.purpose), esc(p.firewall_rule || "—"), esc(p.router_method || "—"), esc(p.status)]))}</div></div>
  <div class="card"><h3>Pare-feu Windows</h3>${fw ? `<p>${(fw.profiles || []).map(p => pill(p.name + (p.enabled ? " activé" : " DÉSACTIVÉ"), p.enabled ? "ok" : "red")).join(" ")}</p>
  ${table(["Règle MARWA", "Action", "Ports", "Programme", ""], (fw.ours || []).map(r => [esc(r.display), esc(r.action), esc(r.ports), `<span class="mono">${esc(r.program)}</span>`, `<button class="btn small" data-act="rmrule" data-name="${esc(r.name)}">Supprimer</button>`]), "Aucune règle créée par MARWA.")}
  <div class="row mt"><button class="btn primary" data-act="fwallow">Autoriser les ports du reverse proxy (${ports.http_port}, ${ports.https_port})</button></div>` : `<p class="error-text">${esc(fwErr)}</p>`}</div>
  <div class="card"><h3>Solutions alternatives (CGNAT, double NAT, ports bloqués)</h3>${alts.map(a => `<div class="finding info"><h4>${esc(a.name)}</h4><p>${esc(a.description)}</p><div class="grid2"><div><b>Avantages</b><ul>${(a.advantages || []).map(x => `<li>${esc(x)}</li>`).join("")}</ul></div><div><b>Limites</b><ul>${(a.limits || []).map(x => `<li>${esc(x)}</li>`).join("")}</ul></div></div><b>Mise en œuvre</b><ol class="steps">${(a.steps || []).map(x => `<li>${esc(x)}</li>`).join("")}</ol></div>`).join("")}</div>`;
};
ACT.discover = async () => {
  const r = await job("/api/router/discover", undefined, "Découverte du routeur (UPnP, NAT-PMP, PCP)…"), i = r.router, n = r.nat;
  $("#rt").innerHTML = `<div class="kv mt"><div>Passerelle</div><div>${esc(i.gateway)} — administration : ${esc(i.admin_url)} ${i.admin_reachable ? pill("joignable", "ok") : pill("non joignable", "gray")}</div>
  <div>UPnP</div><div>${i.upnp.available ? pill("disponible", "ok") + " " + esc(i.upnp.manufacturer + " " + i.upnp.model + " " + i.upnp.friendly_name) : pill("indisponible", "gray") + " " + esc(i.upnp.error || "")}</div>
  <div>NAT-PMP</div><div>${i.natpmp.available ? pill("disponible", "ok") : pill("indisponible", "gray")}</div><div>PCP</div><div>${i.pcp.available ? pill("disponible", "ok") : pill("indisponible", "gray")}</div>
  <div>IP WAN du routeur</div><div>${esc(i.wan_ip || "non communiquée")} ${esc(i.wan_source)}</div><div>Situation NAT</div><div>${pill(n.type, n.type === "cgnat" || n.type === "double_nat" ? "red" : n.type === "unknown" ? "gray" : "ok")} (confiance ${esc(n.confidence)}) — ${esc(n.explanation)}</div></div>
  <h4>Redirections UPnP existantes</h4>${table(["Externe", "Interne", "Machine", "Description", ""], (i.upnp.mappings || []).map(m => [m.external_port, m.internal_port, esc(m.internal_ip), esc(m.description), `<button class="btn small" data-act="delmap" data-method="UPnP" data-ext="${m.external_port}" data-int="${m.internal_port}">Supprimer</button>`]), "Aucune ou liste non disponible.")}
  <h4>Configuration manuelle (si l'automatique est impossible)</h4><ol class="steps">${(r.manual_steps || []).map(s => `<li>${esc(s)}</li>`).join("")}</ol>`;
};
ACT.addmap = async f => { if (!await confirmBox("Ouvrir un port sur le routeur", `<p>Rediriger le port externe ${esc(f.external)} vers ce serveur, port ${esc(f.internal)}.</p>`)) return; const r = await job("/api/router/mappings?confirm=yes", { external: +f.external, internal: +f.internal }, "Création de la redirection…"); toast(`Redirection créée via ${r.method} (port externe ${r.external})`, "ok"); };
ACT.delmap = async d => { if (!await confirmBox("Supprimer la redirection", `<p>Port externe ${esc(d.ext)}.</p>`, "Supprimer")) return; await job("/api/router/mappings?confirm=yes", { method: d.method, external: +d.ext, internal: +d.int }, "Suppression…", "DELETE"); toast("Redirection supprimée", "ok"); ACT.discover(); };
ACT.fwallow = async () => { if (!await confirmBox("Autoriser les ports du reverse proxy", "<p>Une règle entrante TCP limitée à l'exécutable MARWA SERVER MANAGER sera créée (sauvegarde préalable du pare-feu).</p>")) return; await api("POST", "/api/firewall/allow-proxy?confirm=yes"); toast("Règle créée", "ok"); reload(); };
ACT.rmrule = async d => { if (!await confirmBox("Supprimer la règle", `<p>${esc(d.name)}</p>`, "Supprimer")) return; await api("DELETE", "/api/firewall/rules/" + encodeURIComponent(d.name) + "?confirm=yes"); toast("Règle supprimée", "ok"); reload(); };

let APPS = [], DEFBLOCK = "";
VIEWS.apps = async v => {
  const r = await get("/api/apps"); APPS = r.apps; DEFBLOCK = r.default_blocked;
  v.innerHTML = `<div class="row mb"><button class="btn primary" data-act="appform">Ajouter une application</button><button class="btn" data-act="detect">Détecter automatiquement</button><button class="btn" data-act="appform" data-preset="pos">Ajouter POS MARWA</button></div><div id="detected"></div>
  <div class="card"><h3>Applications enregistrées</h3>${table(["Nom", "Adresse locale", "Technologie", "Base", "Adresse publique", "Publication", ""], APPS.map(a => [`<b>${esc(a.name)}</b>`, `<span class="mono">${esc(a.local_url)}</span>`, esc(a.technology), esc(a.database_kind ? `${a.database_kind} ${a.database_host}:${a.database_port}` : "—"),
    a.public_host ? `<span class="mono">https://${esc(a.public_host)}</span>` : "—", a.enabled ? pill("PUBLIÉE", "ok") : pill("Non publiée", "gray"),
    `<div class="row"><button class="btn small" data-act="apptest" data-id="${a.id}">Tester</button><button class="btn small" data-act="appform" data-id="${a.id}">Modifier</button>
    ${a.enabled ? `<button class="btn small danger" data-act="publish" data-id="${a.id}" data-on="0">Dépublier immédiatement</button>` : `<button class="btn small primary" data-act="publish" data-id="${a.id}" data-on="1">Publier</button>`}
    <button class="btn small" data-act="appdel" data-id="${a.id}">Retirer</button></div>`]), "Aucune application. Utilisez la détection automatique ou ajoutez-en une.")}</div><div id="apptest"></div>`;
};
function appFormHTML(a) {
  const ck = (n, v, l) => `<label class="chk"><input type="checkbox" name="${n}" ${v ? "checked" : ""}> ${l}</label>`;
  return `<form class="f" id="appF"><label>Nom du projet<input name="name" value="${esc(a.name)}"></label><label>Dossier de l'application<input name="folder" value="${esc(a.folder)}"></label>
  <label>Adresse locale<input name="local_url" value="${esc(a.local_url)}" placeholder="http://127.0.0.1/pos-marwa/public"></label><label>Port utilisé<input name="local_port" value="${a.local_port || ""}"></label>
  <label>Type d'application<select name="app_type">${["web", "api", "autre"].map(t => `<option ${a.app_type === t ? "selected" : ""}>${t}</option>`).join("")}</select></label><label>Technologie<input name="technology" value="${esc(a.technology)}" placeholder="Laravel (PHP), Node.js…"></label>
  <label>Base de données associée<select name="database_kind">${["", "mysql", "mariadb", "pgsql", "sqlsrv", "sqlite"].map(t => `<option value="${t}" ${a.database_kind === t ? "selected" : ""}>${t || "aucune"}</option>`).join("")}</select></label>
  <label>Hôte de la base<input name="database_host" value="${esc(a.database_host || "127.0.0.1")}"></label><label>Port de la base<input name="database_port" value="${a.database_port || ""}"></label>
  <label>Adresse publique souhaitée<input name="public_host" value="${esc(a.public_host)}" placeholder="pos.mondomaine.com"></label><label>Service Windows (redémarrage)<input name="windows_service" value="${esc(a.windows_service)}" placeholder="wampapache64"></label>
  <label class="full">Chemins bloqués depuis Internet (un par ligne)<textarea name="blocked_paths">${esc(a.blocked_paths ?? DEFBLOCK)}</textarea></label>
  ${ck("preserve_host", a.preserve_host ?? true, "Transmettre le nom public (en-tête Host) à l'application")}${ck("rewrite_body", a.rewrite_body ?? true, "Réécrire les liens http://127.0.0.1 en https://nom-public")}
  <label class="full">Notes<input name="notes" value="${esc(a.notes)}"></label></form><p class="muted small">L'application reste dans son dossier et sa base de données n'est jamais modifiée. HTTPS est obligatoire pour la publication.</p>`;
}
ACT.appform = async d => {
  let a = d.id ? APPS.find(x => x.id == d.id) : { https: true, preserve_host: true, rewrite_body: true, app_type: "web" };
  if (d.preset === "pos") a = { ...a, name: "POS MARWA", local_url: "http://127.0.0.1/pos-marwa/public", local_port: 80, technology: "Laravel (PHP)", database_kind: "mysql", database_host: "127.0.0.1", database_port: 3306, windows_service: "wampapache64", public_host: "pos.mondomaine.com" };
  if (d.cand) a = { ...JSON.parse(d.cand), https: true, preserve_host: true, rewrite_body: true };
  const f = await modal(d.id ? "Modifier l'application" : "Ajouter une application", appFormHTML(a), [["Annuler", false, "ghost"], ["Enregistrer", "form", "primary"]]);
  if (!f) return;
  const body = { ...f, local_port: +f.local_port || 0, database_port: +f.database_port || 0, https: true, enabled: !!(a.enabled) };
  if (d.id) await api("PUT", "/api/apps/" + d.id + (a.enabled ? "?confirm=yes" : ""), body); else await api("POST", "/api/apps", body);
  toast("Application enregistrée", "ok"); reload();
};
ACT.detect = async () => {
  const r = await job("/api/apps/detect", undefined, "Détection des serveurs web, applications et bases de données…");
  $("#detected").innerHTML = `<div class="card"><h3>Détection</h3><p>${(r.stacks || []).map(s => pill(s.name + (s.version ? " " + s.version : ""), "info")).join(" ") || "Aucune pile web connue (WampServer, XAMPP, Laragon, Apache, Nginx, IIS)."}</p>
  ${table(["Application", "Adresse locale", "Technologie", "Base", "Source", ""], (r.candidates || []).map(c => [`<b>${esc(c.name)}</b> ${c.preset ? pill(c.preset, "ok") : ""}`, `<span class="mono">${esc(c.local_url)}</span>`, esc(c.technology), esc(c.database_kind ? c.database_kind + " " + (c.database_name || "") : "—"), esc(c.source), `<button class="btn small primary" data-act="appform" data-cand="${esc(JSON.stringify(c))}">Ajouter</button>`]), "Aucune application détectée.")}
  <h4>Serveurs de bases de données</h4>${table(["Type", "Port", "Service", "Source"], (r.databases || []).map(x => [esc(x.technology), x.local_port, esc(x.windows_service), esc(x.source)]), "Aucun.")}</div>`;
};
ACT.publish = async d => {
  const a = APPS.find(x => x.id == d.id), on = d.on === "1";
  if (on && !await confirmBox("Publier sur Internet", `<p><b>${esc(a.name)}</b> sera accessible sur <b>https://${esc(a.public_host)}</b> via le reverse proxy (HTTPS obligatoire, chemins sensibles bloqués, protection contre les tentatives répétées).</p><p class="muted">Lancez ensuite « Analyser et configurer » pour ouvrir le pare-feu, configurer le routeur et obtenir le certificat.</p>`, "Publier")) return;
  await api("POST", `/api/apps/${d.id}/publish` + (on ? "?confirm=yes" : ""), { enabled: on });
  toast(on ? "Application publiée" : "Publication désactivée immédiatement", "ok"); reload();
};
ACT.appdel = async d => { if (!await confirmBox("Retirer l'application du gestionnaire", "<p>Les fichiers et la base de données de l'application ne sont pas touchés.</p>", "Retirer")) return; await api("DELETE", "/api/apps/" + d.id); reload(); };
ACT.apptest = async d => {
  const r = await job(`/api/apps/${d.id}/test`, undefined, "Test de l'application…");
  $("#apptest").innerHTML = `<div class="card"><h3>Test : ${esc(r.facts.app.name)}</h3>${r.tree ? treeHTML(r.tree) : ""}${(r.findings || []).map(f => findingHTML(f, {})).join("")}</div>`;
};

let PROVIDERS = {};
VIEWS.domains = async v => {
  const [list, prov] = await Promise.all([get("/api/domains"), get("/api/ddns/providers")]); PROVIDERS = prov; window._doms = list;
  v.innerHTML = `<div class="row mb"><button class="btn primary" data-act="domform">Ajouter un domaine ou sous-domaine</button></div>
  <div class="card"><h3>Domaines</h3>${table(["Nom", "DNS dynamique", "Dernière IP poussée", "État DNS", "Vérifié le", ""], list.map(d => [`<b>${esc(d.name)}</b>`, d.ddns_enabled ? pill(d.ddns_provider, "ok") : pill("non", "gray"), esc(d.last_ip || "—"), pill(d.status, d.status === "ok" ? "ok" : d.status === "unknown" ? "gray" : "red") + `<div class="small muted">${esc(d.status_detail)}</div>`, fmtDate(d.last_check),
    `<div class="row"><button class="btn small" data-act="domcheck" data-id="${d.id}">Vérifier DNS</button>${d.ddns_enabled ? `<button class="btn small primary" data-act="ddns" data-id="${d.id}">Mettre à jour l'IP</button>` : ""}<button class="btn small" data-act="domform" data-id="${d.id}">Modifier</button><button class="btn small" data-act="domdel" data-id="${d.id}">Supprimer</button></div>`]), "Aucun domaine.")}</div><div id="dnsres"></div>
  <div class="note">Pour chaque application publiée, créez chez votre registraire un enregistrement <b>A</b> vers l'IP publique du serveur (ou utilisez un DNS dynamique : la surveillance met l'IP à jour automatiquement en cas de changement).</div>`;
};
ACT.domform = async d => {
  const dm = d.id ? window._doms.find(x => x.id == d.id) : { ddns_config: "{}" }; const cfg = JSON.parse(dm.ddns_config || "{}");
  const f = await modal(d.id ? "Modifier le domaine" : "Ajouter un domaine", `<form class="f"><label class="full">Nom (domaine ou sous-domaine)<input name="name" value="${esc(dm.name)}" placeholder="pos.mondomaine.com"></label>
  <label>Fournisseur DNS dynamique<select name="ddns_provider"><option value="">aucun</option>${Object.entries(PROVIDERS).map(([k, l]) => `<option value="${k}" ${dm.ddns_provider === k ? "selected" : ""}>${esc(l)}</option>`).join("")}</select></label>
  <label class="chk"><input type="checkbox" name="ddns_enabled" ${dm.ddns_enabled ? "checked" : ""}> Mise à jour automatique</label>
  <label>DuckDNS : sous-domaine<input name="domain" value="${esc(cfg.domain)}"></label><label>Cloudflare : zone<input name="zone" value="${esc(cfg.zone)}"></label><label>Cloudflare : enregistrement<input name="record" value="${esc(cfg.record)}"></label>
  <label>DynDNS2 : serveur<input name="server" value="${esc(cfg.server)}" placeholder="dynupdate.no-ip.com"></label><label>DynDNS2 : identifiant<input name="username" value="${esc(cfg.username)}"></label><label>DynDNS2 : nom d'hôte<input name="hostname" value="${esc(cfg.hostname)}"></label>
  <label class="full">Jeton / mot de passe ${dm.has_secret ? "(laisser vide pour conserver)" : ""}<input name="secret" type="password" autocomplete="off"></label></form><p class="muted small">Le secret est chiffré (DPAPI Windows) et n'est jamais réaffiché.</p>`, [["Annuler", false, "ghost"], ["Enregistrer", "form", "primary"]]);
  if (!f) return;
  const body = { name: f.name, ddns_provider: f.ddns_provider, ddns_enabled: f.ddns_enabled, secret: f.secret, ddns_config: { domain: f.domain, zone: f.zone, record: f.record, server: f.server, username: f.username, hostname: f.hostname } };
  if (d.id) await api("PUT", "/api/domains/" + d.id, body); else await api("POST", "/api/domains", body); toast("Domaine enregistré", "ok"); reload();
};
ACT.domdel = async d => { if (!await confirmBox("Supprimer le domaine", "<p>Le secret associé est également supprimé.</p>", "Supprimer")) return; await api("DELETE", "/api/domains/" + d.id); reload(); };
ACT.ddns = async d => { if (!await confirmBox("Mettre à jour le DNS dynamique", "<p>L'adresse IP publique actuelle sera envoyée au fournisseur.</p>")) return; const r = await job(`/api/domains/${d.id}/ddns?confirm=yes`, undefined, "Mise à jour DNS dynamique…"); toast(r.message, "ok"); reload(); };
ACT.domcheck = async d => {
  const c = await job(`/api/domains/${d.id}/check`, undefined, "Vérification DNS sur 4 résolveurs publics…");
  $("#dnsres").innerHTML = `<div class="card"><h3>${esc(c.host)} — ${pill(c.status, c.status === "ok" ? "ok" : "red")} propagation ${c.propagation} % (attendu ${esc(c.expected_v4)})</h3>${(c.problems || []).map(p => `<p class="error-text">${esc(p)}</p>`).join("")}
  ${table(["Résolveur", "A", "AAAA", "Conforme", "Erreur"], (c.answers || []).map(a => [esc(a.name + " " + a.server), esc((a.v4 || []).join(", ")), esc((a.v6 || []).join(", ")), a.match ? pill("oui", "ok") : pill("non", "red"), esc(a.error || "")]))}</div>`;
};

VIEWS.certs = async v => {
  const r = await get("/api/certificates"), apps = (await get("/api/apps")).apps.filter(a => a.enabled);
  v.innerHTML = `<div class="note">Les certificats Let's Encrypt sont obtenus et <b>renouvelés automatiquement 30 jours avant l'expiration</b> par le reverse proxy (défis HTTP-01 et TLS-ALPN-01). Clés privées stockées dans <span class="mono">${esc(r.storage)}</span> (accès réservé aux administrateurs). Contact ACME : ${esc(r.email || "non renseigné (Paramètres)")}${r.staging ? " — " + pill("MODE TEST (staging)", "orange") : ""}.</div>
  <div class="card"><h3>Certificats</h3>${table(["Domaine", "État", "Émetteur", "Expiration", "Détail", ""], (r.certificates || []).map(c => [`<b>${esc(c.domain)}</b>`, pill(c.status, c.status === "valid" ? "ok" : c.status === "expiring" ? "orange" : "red"), esc(c.issuer), c.not_after.startsWith("0001") ? "—" : fmtDate(c.not_after), esc(c.detail),
    `<div class="row"><button class="btn small" data-act="certcheck" data-host="${esc(c.domain)}">Vérifier</button><button class="btn small primary" data-act="certobtain" data-host="${esc(c.domain)}">Obtenir / renouveler</button></div>`]), "Aucun certificat vérifié pour l'instant.")}</div>
  <div class="card"><h3>Applications publiées</h3>${table(["Domaine", ""], apps.map(a => [esc(a.public_host), `<button class="btn small primary" data-act="certobtain" data-host="${esc(a.public_host)}">Obtenir le certificat</button> <button class="btn small" data-act="certcheck" data-host="${esc(a.public_host)}">Vérifier</button>`]), "Aucune application publiée.")}</div>`;
};
ACT.certcheck = async d => { const c = await job(`/api/certificates/${encodeURIComponent(d.host)}/check`, undefined, "Vérification du certificat…"); toast(`${d.host} : ${c.status}`, c.status === "valid" ? "ok" : "error"); reload(); };
ACT.certobtain = async d => { if (!await confirmBox("Demander un certificat Let's Encrypt", `<p>${esc(d.host)} doit pointer vers ce serveur et être joignable depuis Internet sur le port 80 ou 443.</p>`)) return; const c = await job(`/api/certificates/${encodeURIComponent(d.host)}/obtain?confirm=yes`, undefined, "Obtention du certificat (jusqu'à 3 minutes)…"); toast(`Certificat ${c.status}`, "ok"); reload(); };

VIEWS.monitor = async v => {
  const r = await get("/api/monitor");
  const st = (r.states || []).sort((a, b) => a.name.localeCompare(b.name));
  v.innerHTML = `<div class="row mb"><button class="btn primary" data-act="moncycle">Lancer un cycle de surveillance maintenant</button><span class="muted">Surveillance ${r.enabled ? "active" : "désactivée"}, intervalle ${r.interval} s, dernier cycle ${fmtDate(r.last_run)}</span></div>
  <div class="card"><h3>Ressources (24 h)</h3><div class="legend"><span class="s1">Processeur</span><span class="s2">Mémoire vive</span><span class="s3">Disque système</span></div><div class="chart-wrap" id="cw"><canvas id="chart"></canvas><div class="tip hidden" id="tip"></div></div>
  <details class="mt"><summary class="small">Tableau des valeurs</summary>${table(["Heure", "Processeur %", "Mémoire %", "Disque %"], (r.metrics || []).slice(-30).reverse().map(m => [fmtDate(m.ts), m.cpu.toFixed(0), m.ram.toFixed(0), m.disk.toFixed(0)]), "Aucune mesure.")}</details></div>
  <div class="card"><h3>Éléments surveillés</h3>${table(["Élément", "État", "Message", "Depuis", "Vérifié"], st.map(s => [esc(s.name), `<span class="dot ${s.status}"></span>${esc({ ok: "OK", warning: "Avertissement", error: "Problème" }[s.status])}`, esc(s.message), fmtDate(s.since), fmtDate(s.checked)]), "Aucun cycle effectué depuis le démarrage.")}</div>`;
  drawChart(r.metrics || []);
};
ACT.moncycle = async () => { await job("/api/monitor/run", undefined, "Cycle de surveillance…"); reload(); };
function drawChart(ms) {
  const cv = $("#chart"), wrap = $("#cw"), tip = $("#tip"); if (!cv) return;
  const dpr = window.devicePixelRatio || 1, W = cv.clientWidth, H = 240; cv.width = W * dpr; cv.height = H * dpr;
  const g = cv.getContext("2d"); g.scale(dpr, dpr);
  const L = 40, R = 70, T = 10, B = 24, pw = W - L - R, ph = H - T - B;
  g.font = "11px Segoe UI, sans-serif"; g.fillStyle = "#666"; g.strokeStyle = "#e3e7ee"; g.lineWidth = 1;
  for (const y of [0, 25, 50, 75, 100]) { const py = T + ph - ph * y / 100; g.beginPath(); g.moveTo(L, py); g.lineTo(L + pw, py); g.stroke(); g.fillText(y + " %", 4, py + 4); }
  if (ms.length < 2) { g.fillText("Pas encore assez de mesures (la surveillance enregistre une mesure par cycle).", L + 10, T + ph / 2); return; }
  const t0 = new Date(ms[0].ts).getTime(), t1 = new Date(ms[ms.length - 1].ts).getTime() || t0 + 1;
  const X = t => L + pw * (t - t0) / Math.max(1, t1 - t0), Y = v => T + ph - ph * Math.min(100, v) / 100;
  g.fillText(new Date(t0).toLocaleTimeString("fr-FR", { hour: "2-digit", minute: "2-digit" }), L, H - 6);
  g.fillText(new Date(t1).toLocaleTimeString("fr-FR", { hour: "2-digit", minute: "2-digit" }), L + pw - 30, H - 6);
  const series = [["cpu", "#257de0", "Processeur"], ["ram", "#f47230", "Mémoire"], ["disk", "#00b894", "Disque"]];
  for (const [k, c, label] of series) {
    g.strokeStyle = c; g.lineWidth = 2; g.lineJoin = "round"; g.beginPath();
    ms.forEach((m, i) => { const x = X(new Date(m.ts).getTime()), y = Y(m[k]); i ? g.lineTo(x, y) : g.moveTo(x, y); }); g.stroke();
    const last = ms[ms.length - 1]; g.fillStyle = "#191919"; g.fillText(`${label} ${last[k].toFixed(0)} %`, L + pw + 6, Y(last[k]) + 4);
  }
  cv.onmousemove = e => {
    const rect = cv.getBoundingClientRect(), x = e.clientX - rect.left; if (x < L || x > L + pw) { tip.classList.add("hidden"); return; }
    const t = t0 + (x - L) / pw * (t1 - t0); let best = ms[0]; for (const m of ms) if (Math.abs(new Date(m.ts) - t) < Math.abs(new Date(best.ts) - t)) best = m;
    tip.classList.remove("hidden"); tip.textContent = `${new Date(best.ts).toLocaleTimeString("fr-FR")} — CPU ${best.cpu.toFixed(0)} % · RAM ${best.ram.toFixed(0)} % · Disque ${best.disk.toFixed(0)} %`;
    tip.style.left = Math.min(x + 12, W - 260) + "px"; tip.style.top = "10px";
  };
  cv.onmouseleave = () => tip.classList.add("hidden");
}

VIEWS.security = async v => {
  const r = await get("/api/security");
  v.innerHTML = `<div class="card"><h3>Arrêt d'urgence des publications</h3><p>${r.kill_switch ? pill("ACTIVÉ : toutes les applications répondent 503", "red") : pill("Désactivé : publications actives", "ok")}</p>
  <button class="btn ${r.kill_switch ? "primary" : "danger"}" data-act="ks" data-on="${r.kill_switch ? 0 : 1}">${r.kill_switch ? "Rétablir les publications" : "SUSPENDRE IMMÉDIATEMENT TOUTES LES PUBLICATIONS"}</button></div>
  <div class="grid2"><div class="card"><h3>Protection du reverse proxy</h3><div class="kv"><div>Limite de débit</div><div>${r.rate_rps} requêtes/s par adresse</div><div>Bannissement</div><div>${r.ban_minutes} min après tentatives répétées</div>
  <div>Requêtes / bloquées</div><div>${r.proxy.requests} / ${r.proxy.blocked}</div><div>Erreurs applicatives 5xx</div><div>${r.proxy.upstream_5xx}</div><div>HTTPS</div><div>obligatoire (redirection HTTP → HTTPS, HSTS, TLS 1.2 minimum)</div></div>
  <h4>Adresses bannies</h4>${table(["Adresse", "Jusqu'à", ""], Object.entries(r.bans || {}).map(([ip, t]) => [esc(ip), fmtDate(t), `<button class="btn small" data-act="unban" data-ip="${esc(ip)}">Lever</button>`]), "Aucune.")}</div>
  <div class="card"><h3>Services exposés au réseau</h3>${table(["Port", "Service", "Processus", "Adresse"], (r.exposure || []).map(x => [x.port, esc(x.kind), esc(x.process), esc(x.address)]), "Aucun service sensible exposé détecté (dernier diagnostic).")}
  <p class="muted small">Les bases de données (MySQL, MariaDB, SQLite…) ne sont jamais publiées par MARWA ; les redirections vers leurs ports sont refusées.</p>
  <h4>Mot de passe administrateur</h4><form class="f" data-submit="pwd"><label>Actuel<input type="password" name="old"></label><label>Nouveau<input type="password" name="new"></label><div class="full"><button class="btn">Changer</button></div></form></div></div>
  <div class="card"><h3>Journal des accès suspects</h3>${table(["Date", "Adresse", "Hôte", "Type", "Détail"], (r.events || []).map(e => [fmtDate(e.ts), esc(e.remote), esc(e.host), pill(e.kind, "orange"), esc(e.detail)]), "Aucun événement.")}</div>`;
};
ACT.ks = async d => { const on = d.on === "1"; if (on && !await confirmBox("Suspendre toutes les publications", "<p>Toutes les applications publiées répondront immédiatement « service suspendu ».</p>", "Suspendre")) return; await api("POST", "/api/security/killswitch", { enabled: on }); refreshBadge(); reload(); };
ACT.unban = async d => { await api("POST", "/api/security/unban", { ip: d.ip }); reload(); };
ACT.pwd = async f => { await api("POST", "/api/auth/password", f); toast("Mot de passe changé : reconnectez-vous", "ok"); showLogin(false); };

VIEWS.database = async v => {
  const r = await get("/api/database");
  v.innerHTML = `<div class="card"><h3>Base interne SQLite</h3><div class="kv"><div>Fichier</div><div class="mono">${esc(r.path)}</div><div>Taille</div><div>${fmtSize(r.size)}</div><div>Version du schéma</div><div>${r.schema_version} / ${r.expected_version} ${r.schema_version === r.expected_version ? pill("à jour", "ok") : pill("migration requise", "orange")}</div><div>Chiffrement des secrets</div><div>${esc(r.protection)}</div></div>
  <div class="row mt"><button class="btn" data-act="integrity">Vérifier l'intégrité</button><button class="btn" data-act="vacuum">Compacter (avec sauvegarde)</button><button class="btn primary" data-act="backupnow">Sauvegarder maintenant</button></div></div>
  <div class="grid2"><div class="card"><h3>Tables</h3>${table(["Table", "Lignes"], Object.entries(r.tables || {}).map(([k, n]) => [esc(k), n]))}</div>
  <div class="card"><h3>Organisation portable</h3>${table(["Dossier", "Chemin"], Object.entries(r.layout || {}).map(([k, p]) => [esc(k), `<span class="mono">${esc(p)}</span>`]))}<p class="muted small">Les bases de données des applications hébergées restent dans leurs propres dossiers et ne sont jamais déplacées ni modifiées.</p></div></div>`;
};
ACT.integrity = async () => { const r = await api("POST", "/api/database/integrity"); toast("Intégrité : " + r.result, r.result === "ok" ? "ok" : "error"); };
ACT.vacuum = async () => { await api("POST", "/api/database/vacuum"); toast("Base compactée", "ok"); reload(); };
ACT.backupnow = async () => { await job("/api/backups", { note: "manuelle" }, "Sauvegarde…"); toast("Sauvegarde créée", "ok"); };

VIEWS.logs = async v => {
  const lv = v.dataset.level || "", src = v.dataset.source || "";
  const [r, ops] = await Promise.all([get(`/api/logs?level=${lv}&source=${encodeURIComponent(src)}`), get("/api/operations")]);
  v.innerHTML = `<div class="row mb"><select id="lvl">${["", "info", "warn", "error", "critical"].map(x => `<option value="${x}" ${x === lv ? "selected" : ""}>${x || "tous niveaux"}</option>`).join("")}</select><input id="src" placeholder="source (ex. pare-feu)" value="${esc(src)}"><button class="btn" data-act="logfilter">Filtrer</button><a class="btn primary" href="/api/logs/export">Exporter les journaux techniques (ZIP)</a></div>
  <div class="card"><h3>Historique des opérations <small>— avec retour arrière</small></h3>${table(["Date", "Par", "Catégorie", "Action", "Cible", "Résultat", ""], ops.map(o => [fmtDate(o.ts), esc(o.actor), esc(o.category), esc(o.action), esc(o.target), pill(o.status, o.status === "succès" ? "ok" : "red") + `<div class="small muted">${esc(o.details)}</div>`,
    o.rollback && !o.rolled_back ? `<button class="btn small" data-act="rollback" data-id="${o.id}">Annuler</button>` : o.rolled_back ? pill("annulée", "gray") : ""]), "Aucune opération.")}</div>
  <div class="card"><h3>Événements</h3>${table(["Date", "Niveau", "Source", "Message", "Données"], (r.events || []).map(e => [fmtDate(e.ts), pill(e.level, { warn: "orange", error: "red", critical: "red", info: "info" }[e.level]), esc(e.source), esc(e.message), `<span class="mono small">${esc(e.data)}</span>`]))}</div>`;
};
ACT.logfilter = async () => { const v = $("#view"); v.dataset.level = $("#lvl").value; v.dataset.source = $("#src").value; reload(); };
ACT.rollback = async d => { if (!await confirmBox("Retour arrière", "<p>L'opération sera annulée (règle supprimée, redirection retirée ou configuration réseau restaurée).</p>", "Annuler l'opération")) return; await job(`/api/operations/${d.id}/rollback?confirm=yes`, undefined, "Retour arrière…"); toast("Opération annulée", "ok"); reload(); };

VIEWS.reports = async v => {
  const l = await get("/api/reports");
  v.innerHTML = `<div class="row mb"><button class="btn primary" data-act="mkreport" data-id="0">Générer le rapport PDF du dernier diagnostic</button></div>
  <div class="card"><h3>Rapports</h3>${table(["Date", "Diagnostic", "Taille", ""], l.map(r => [fmtDate(r.ts), "#" + r.diagnostic_id, fmtSize(r.size), `<a class="btn small" href="/api/reports/${r.id}/download">Télécharger</a>`]), "Aucun rapport.")}</div>`;
};

VIEWS.backups = async v => {
  const l = await get("/api/backups");
  v.innerHTML = `<div class="row mb"><button class="btn primary" data-act="backupnow">Créer une sauvegarde</button></div><div class="note">Une sauvegarde (base interne, pare-feu, configuration réseau, paramètres) est créée automatiquement avant chaque opération sensible et chaque jour.</div>
  <div class="card"><h3>Sauvegardes</h3>${table(["Date", "Type", "Note", "Taille", "Dossier", ""], l.map(b => [fmtDate(b.ts), pill(b.kind, "info"), esc(b.note), fmtSize(b.size), `<span class="mono small">${esc(b.path)}</span>`, `<button class="btn small" data-act="restore" data-id="${b.id}">Restaurer…</button>`]), "Aucune sauvegarde.")}</div>`;
};
ACT.restore = async d => {
  const f = await modal("Restaurer une sauvegarde", `<label class="chk"><input type="checkbox" name="database" checked> Base interne (configuration, applications, domaines, historique)</label><label class="chk"><input type="checkbox" name="firewall"> Pare-feu Windows complet</label><p class="muted">Une sauvegarde de l'état actuel est faite avant la restauration.</p>`, [["Annuler", false, "ghost"], ["Restaurer", "form", "danger"]]);
  if (!f) return; const parts = Object.keys(f).filter(k => f[k]); if (!parts.length) return;
  await job(`/api/backups/${d.id}/restore?confirm=yes`, { parts }, "Restauration…"); toast("Restauration effectuée", "ok"); reload();
};

const SETTINGS_FORM = [
  ["Reverse proxy", [["proxy.http_port", "Port interne HTTP (auto = 80, ou 8880 si occupé)"], ["proxy.https_port", "Port interne HTTPS (auto = 443, ou 8443)"], ["proxy.hsts", "HSTS", "bool"]]],
  ["Let's Encrypt", [["acme.email", "E-mail de contact"], ["acme.staging", "Mode test (staging)", "bool"]]],
  ["Contrôle extérieur", [["external.checkhost", "Utiliser check-host.net", "bool"], ["external.probe_url", "URL de la sonde MARWA (VPS)"]]],
  ["Surveillance", [["monitor.enabled", "Surveillance active", "bool"], ["monitor.interval", "Intervalle (secondes)"], ["monitor.cpu_threshold", "Seuil processeur %"], ["monitor.ram_threshold", "Seuil mémoire %"], ["monitor.disk_threshold", "Seuil disque %"]]],
  ["Réparations autorisées à l'avance", [["monitor.auto_restart_services", "Redémarrer les services des applications arrêtées", "bool"], ["monitor.auto_ddns", "Mettre à jour le DNS dynamique quand l'IP change", "bool"], ["monitor.auto_renew_mappings", "Renouveler les redirections déjà autorisées", "bool"], ["monitor.auto_cert", "Obtenir/renouveler les certificats", "bool"]]],
  ["Sécurité", [["security.rate_rps", "Requêtes/s par adresse"], ["security.ban_minutes", "Durée de bannissement (min)"]]],
  ["Notifications et conservation", [["notify.desktop", "Messages sur le bureau Windows (critiques)", "bool"], ["backup.daily", "Sauvegarde quotidienne", "bool"], ["backup.retention_days", "Conservation des sauvegardes (jours)"], ["log.retention_days", "Conservation des journaux (jours)"], ["network.restore_point", "Point de restauration Windows avant modification réseau", "bool"]]]];
VIEWS.settings = async v => {
  const r = await get("/api/settings"), s = r.settings;
  v.innerHTML = `<div class="note">Dossier du logiciel : <span class="mono">${esc(r.home)}</span> — exécutable <span class="mono">${esc(r.exe)}</span> — ports effectifs du proxy : ${esc(s["proxy.effective_ports"])}</div>
  <form data-submit="savesettings">${SETTINGS_FORM.map(([t, fields]) => `<div class="card"><h3>${esc(t)}</h3><div class="f">${fields.map(([k, l, ty]) => ty === "bool" ? `<label class="chk"><input type="checkbox" name="${k}" ${s[k] === "true" ? "checked" : ""}> ${esc(l)}</label>` : `<label>${esc(l)}<input name="${k}" value="${esc(s[k])}"></label>`).join("")}</div></div>`).join("")}
  <div class="row"><button class="btn primary">Enregistrer les paramètres</button></div></form>
  <div class="card mt"><h3>Jeton de la sonde extérieure ${s["external.probe_token_set"] === "true" ? pill("défini", "ok") : pill("non défini", "gray")}</h3><form class="row" data-submit="probetoken"><input type="password" name="token" placeholder="jeton de la sonde (probe-server --token)" autocomplete="off"><button class="btn">Enregistrer</button></form></div>`;
};
ACT.savesettings = async f => {
  const out = {}; for (const [, fields] of SETTINGS_FORM) for (const [k, , ty] of fields) out[k] = ty === "bool" ? String(!!f[k]) : String(f[k]);
  const r = await api("PUT", "/api/settings", out); toast(r.restart_required ? "Paramètres enregistrés — redémarrez le service pour appliquer les ports/ACME" : "Paramètres enregistrés", "ok");
};
ACT.probetoken = async f => { await api("PUT", "/api/settings/probe-token", { token: f.token }); toast("Jeton enregistré (chiffré)", "ok"); reload(); };

VIEWS.notifications = async v => {
  const r = await get("/api/notifications"); await api("POST", "/api/notifications/read"); refreshBadge();
  v.innerHTML = `<div class="card"><h3>Notifications</h3>${table(["Date", "Niveau", "Titre", "Message"], (r.items || []).map(n => [fmtDate(n.ts), pill(n.level, { warning: "orange", critical: "red", error: "red", info: "info" }[n.level]), `<b>${esc(n.title)}</b>`, esc(n.message)]), "Aucune notification.")}</div>`;
};

boot().catch(e => { document.body.textContent = "Erreur de chargement : " + e.message; });
