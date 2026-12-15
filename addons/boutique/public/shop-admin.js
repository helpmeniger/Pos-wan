/* POS Marwa — boutique en ligne, page Réglages :
   1. apprentissage de la recherche par photo à partir des photos des fiches articles (calcul dans ce navigateur,
      seules les empreintes de 512 octets sont envoyées) ; démarre tout seul quand des photos restent à apprendre ;
   2. description de l'article pour la boutique : enregistrée sans recharger la page. */
(function () {
  'use strict';
  const meta = (n) => { const m = document.querySelector(`meta[name="${n}"]`); return m ? m.content : ''; };
  const csrf = () => meta('csrf-token') || ((document.querySelector('input[name="_csrf"]') || {}).value || '');
  const esc = (s) => String(s == null ? '' : s).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);

  // ------------------------------------------------------------ 1. apprentissage des photos
  const box = document.querySelector('[data-photo-learn]');
  if (box && window.PMShopPhoto) {
    const btn = box.querySelector('[data-learn-start]');
    const bar = box.querySelector('[data-learn-bar]');
    const txt = box.querySelector('[data-learn-text]');
    let running = false;
    const say = (h, cls) => { txt.className = 'small mt-2 ' + (cls || 'text-secondary'); txt.innerHTML = h; };
    const progress = (done, total) => { bar.parentElement.hidden = false; const p = total ? Math.round(done / total * 100) : 100; bar.style.width = p + '%'; bar.textContent = p + ' %'; };
    async function send(items) {
      const r = await fetch(box.dataset.post, { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-CSRF-Token': csrf() }, body: JSON.stringify({ items }) });
      const d = await r.json().catch(() => ({ ok: false, error: 'Réponse invalide du serveur (' + r.status + ').' }));
      if (!d.ok) throw new Error(d.error || 'Envoi refusé.');
      return d;
    }
    async function run() {
      if (running) return;
      running = true; btn.disabled = true;
      try {
        const r = await fetch(box.dataset.pending, { headers: { Accept: 'application/json' }, cache: 'no-store', credentials: 'same-origin' });
        const d = await r.json();
        const list = d.items || [];
        if (!list.length) { say('<i class="bi bi-check-circle text-success"></i> Toutes les photos des articles en ligne sont apprises.'); return; }
        await PMShopPhoto.load(d.engine, (m) => say('<span class="spinner-border spinner-border-sm"></span> ' + esc(m)));
        let done = 0, fails = 0, batch = [];
        const t0 = Date.now();
        for (const it of list) {
          try {
            const img = await PMShopPhoto.loadImage(it.img);
            // 3 vues de la même photo : entière, en miroir, rapprochée (le client cadre rarement comme la fiche)
            const a = await PMShopPhoto.embed(img);
            const b = await PMShopPhoto.embed(img, { mirror: true });
            const c = await PMShopPhoto.embed(img, { frac: 0.7 });
            batch.push({ id: it.id, sig: it.sig, vecs: { photo: a.b64, miroir: b.b64, zoom: c.b64 } });
          } catch (e) { fails++; }
          done++;
          progress(done, list.length);
          const left = Math.round((Date.now() - t0) / done * (list.length - done) / 1000);
          say(`<span class="spinner-border spinner-border-sm"></span> Apprentissage : ${done} / ${list.length} — « ${esc(it.name)} »${left > 5 ? ` · environ ${left} s restantes` : ''} · gardez cette page ouverte`);
          if (batch.length >= 10) { await send(batch); batch = []; }
        }
        if (batch.length) await send(batch);
        say(`<i class="bi bi-check-circle text-success"></i> ${done - fails} photo(s) apprise(s)${fails ? ` · ${fails} illisible(s) (photo absente ou abîmée)` : ''}. La recherche par photo de la boutique les utilise dès maintenant.`, fails ? 'text-warning-emphasis' : 'text-success');
        const n = box.querySelector('[data-learn-pending]'); if (n) n.textContent = String(fails);
        const l = box.querySelector('[data-learn-done]'); if (l) l.textContent = String(Number(l.textContent || 0) + done - fails);
      } catch (e) {
        say('<i class="bi bi-exclamation-triangle"></i> ' + esc(e.message || 'Apprentissage interrompu.') + ' Réessayez avec le bouton.', 'text-danger');
      } finally { running = false; btn.disabled = false; }
    }
    btn.addEventListener('click', run);
    if (box.dataset.auto === '1') run();
  }

  // ------------------------------------------------------------ 2. description en ligne
  document.querySelectorAll('form[data-shop-product]').forEach((f) => {
    const ta = f.querySelector('textarea[name="web_description"]');
    const cnt = f.querySelector('[data-count]');
    const st = f.querySelector('[data-saved]');
    const upd = () => { if (cnt && ta) cnt.textContent = ta.value.length + ' / 2000'; };
    if (ta) ta.addEventListener('input', () => { upd(); if (st) st.textContent = ''; });
    upd();
    f.addEventListener('submit', async (e) => {
      e.preventDefault();
      const b = f.querySelector('button[type="submit"],button:not([type])');
      if (b) b.disabled = true;
      try {
        const r = await fetch(f.action, { method: 'POST', body: new FormData(f), credentials: 'same-origin', headers: { Accept: 'application/json', 'X-Requested-With': 'XMLHttpRequest' } });
        const d = await r.json().catch(() => ({ ok: false }));
        if (!d.ok) throw new Error();
        if (st) { st.className = 'small text-success'; st.innerHTML = '<i class="bi bi-check2"></i> Enregistré'; }
      } catch (x) {
        if (st) { st.className = 'small text-danger'; st.textContent = 'Non enregistré : réessayez.'; }
      } finally { if (b) b.disabled = false; }
    });
  });
})();
