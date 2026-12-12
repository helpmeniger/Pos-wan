/* POS Marwa — boutique en ligne : suivi des commandes en direct dans l'application.
   - Partout : bulle « nouvelle commande » + son + nombre dans le titre de l'onglet.
   - Page « Commandes en ligne » : tuiles et liste remplacées sans recharger la page dès qu'une commande
     arrive ou change de statut (autre caissier, client…).
   Fonctionne sur hébergement mutualisé (o2switch) : petites requêtes régulières, aucune connexion maintenue.
   Rythme : 5 s sur la page des commandes, 15 s ailleurs, 60 s quand l'onglet est caché ; vérification
   immédiate au retour sur l'onglet. Les vérifications ne prolongent pas la session (en-tête X-PM-Poll).
   S'arrête pour un utilisateur sans droit sur les commandes ou quand la session a expiré. */
(function () {
  'use strict';
  const baseMeta = document.querySelector('meta[name="base-url"]');
  if (!baseMeta || window.PMShopAlert) return;
  window.PMShopAlert = true;
  const base = baseMeta.content.replace(/\/$/, '');
  const KEY = 'pm-shop-last-seen';
  const live = document.getElementById('shop-live');
  const status = document.getElementById('shop-live-status');
  const baseTitle = document.title.replace(/^\(\d+\)\s*/, '');
  let pill = null, timer = null, stopped = false, busy = false, fails = 0;
  let stamp = live ? Number(live.dataset.stamp || 0) : -1;

  function beep() {
    try {
      const AC = window.AudioContext || window.webkitAudioContext; if (!AC) return;
      const ctx = new AC(); const o = ctx.createOscillator(); const g = ctx.createGain();
      o.type = 'sine'; o.frequency.setValueAtTime(880, ctx.currentTime); o.frequency.setValueAtTime(1320, ctx.currentTime + 0.15);
      g.gain.setValueAtTime(0.0001, ctx.currentTime); g.gain.exponentialRampToValueAtTime(0.25, ctx.currentTime + 0.02); g.gain.exponentialRampToValueAtTime(0.0001, ctx.currentTime + 0.45);
      o.connect(g); g.connect(ctx.destination); o.start(); o.stop(ctx.currentTime + 0.5);
    } catch (e) { /* son indisponible */ }
  }
  function show(n) {
    document.title = n > 0 ? '(' + n + ') ' + baseTitle : baseTitle;
    if (live) return; // sur la page des commandes, la liste elle-même est à jour
    if (!pill) {
      pill = document.createElement('a');
      pill.href = base + '/boutique-admin?f=new';
      pill.className = 'btn btn-danger shadow rounded-pill d-print-none';
      Object.assign(pill.style, { position: 'fixed', left: '50%', top: '4.5rem', transform: 'translateX(-50%)', zIndex: '1080', whiteSpace: 'nowrap', fontWeight: '600' });
      document.body.appendChild(pill);
    }
    pill.innerHTML = '<i class="bi bi-bag-check"></i> ' + n + ' nouvelle' + (n > 1 ? 's' : '') + ' commande' + (n > 1 ? 's' : '') + ' en ligne';
    pill.hidden = n === 0;
  }
  function setStatus(text, warn) {
    if (!status) return;
    status.className = 'small ms-auto ' + (warn ? 'text-danger' : 'text-secondary');
    status.innerHTML = '<i class="bi ' + (warn ? 'bi-wifi-off' : 'bi-broadcast') + '"></i> ' + text;
  }
  function hhmmss() { return new Date().toLocaleTimeString('fr-FR'); }
  function stop() { stopped = true; clearTimeout(timer); }
  function delay() {
    if (document.hidden) return 60000;
    const d = live ? 5000 : 15000;
    return fails ? Math.min(60000, d * Math.pow(2, fails)) : d; // panne réseau : on espace les essais
  }
  function schedule() { if (!stopped) { clearTimeout(timer); timer = setTimeout(check, delay()); } }
  function get(url, accept) {
    return fetch(url, { headers: { Accept: accept, 'X-PM-Poll': '1' }, cache: 'no-store', credentials: 'same-origin', pmNoProgress: true });
  }

  /** Remplace les tuiles et la liste ; les commandes apparues depuis le dernier affichage sont mises en évidence. */
  async function refreshList() {
    const before = new Set(Array.from(live.querySelectorAll('[data-order]')).map(function (r) { return r.dataset.order; }));
    const r = await get(live.dataset.url, 'text/html');
    if (r.status === 401 || r.status === 403) { stop(); setStatus('Session expirée : rechargez la page', true); return; }
    if (!r.ok) throw new Error('HTTP ' + r.status);
    const html = await r.text();
    const tpl = document.createElement('template');
    tpl.innerHTML = html;
    if (!tpl.content.querySelector('table')) throw new Error('réponse inattendue'); // page de connexion, erreur…
    live.replaceChildren(tpl.content);
    live.dataset.stamp = r.headers.get('X-Shop-Stamp') || live.dataset.stamp;
    live.querySelectorAll('[data-order]').forEach(function (row) {
      if (before.size && !before.has(row.dataset.order)) {
        row.classList.add('pm-shop-flash');
        setTimeout(function () { row.classList.remove('pm-shop-flash'); }, 6000);
      }
    });
  }

  async function check() {
    if (stopped || busy) return;
    busy = true;
    try {
      const r = await get(base + '/boutique-admin/feed', 'application/json');
      if (r.status === 401 || r.status === 403 || r.status === 404) { stop(); if (r.status === 401) setStatus('Session expirée : rechargez la page', true); return; }
      const d = await r.json();
      if (!d.ok) throw new Error('réponse refusée');
      show(d.new);
      let seen = 0; try { seen = Number(localStorage.getItem(KEY) || 0); } catch (e) { /* rien */ }
      if (d.last > seen) { if (seen > 0) beep(); try { localStorage.setItem(KEY, String(d.last)); } catch (e) { /* rien */ } }
      if (live && d.stamp !== stamp) { await refreshList(); stamp = d.stamp; }
      fails = 0;
      if (!stopped) setStatus('À jour à ' + hhmmss(), false);
    } catch (e) {
      fails++;
      setStatus('Connexion perdue, nouvel essai automatique…', true);
    } finally {
      busy = false;
      schedule();
    }
  }

  if (live && !document.getElementById('pm-shop-style')) {
    const st = document.createElement('style');
    st.id = 'pm-shop-style';
    st.textContent = '@keyframes pmShopFlash{0%,60%{background-color:rgba(255,193,7,.55)}100%{background-color:transparent}}tr.pm-shop-flash>td{animation:pmShopFlash 6s ease-out}';
    document.head.appendChild(st);
  }
  document.addEventListener('visibilitychange', function () { if (!document.hidden && !stopped) { clearTimeout(timer); check(); } });
  window.addEventListener('online', function () { if (!stopped) { fails = 0; clearTimeout(timer); check(); } });
  check();
})();
