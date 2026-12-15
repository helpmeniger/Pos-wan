/* POS Marwa — boutique en ligne : moteur de la recherche par photo (commun à la boutique et à l'apprentissage).
   Empreinte d'une image = MobileNet v2 (TensorFlow.js) projeté sur 512 valeurs : EXACTEMENT le même calcul que le
   module « Reconnaissance par photo » (mêmes constantes), donc les photos apprises à la caisse servent aussi ici.
   Tout est calculé dans le navigateur : la photo du client n'est jamais envoyée. */
(function () {
  'use strict';
  if (window.PMShopPhoto) return;
  const D = 1280, P = 512, SIZE = 224;
  const CROPS = [1.0, 0.8];
  const E = { model: null, loading: null, backend: '', base: '' };

  function loadScript(src) {
    return new Promise((res, rej) => { const s = document.createElement('script'); s.src = src; s.onload = res; s.onerror = () => rej(new Error('Moteur introuvable.')); document.head.appendChild(s); });
  }
  /** Charge le moteur (≈ 10 Mo la première fois, puis gardé en cache par le navigateur). */
  async function load(base, step) {
    if (E.model) return E;
    if (!E.loading) {
      E.base = base;
      E.loading = (async () => {
        if (step) step('Préparation de la recherche par photo (≈ 10 Mo la première fois)…');
        // Même précaution que le module Reconnaissance : pas d'évaluation de code (politique de sécurité)
        if (!('regeneratorRuntime' in window)) window.regeneratorRuntime = undefined;
        if (!window.tf) await loadScript(base + 'tf.min.js');
        const tf = window.tf;
        for (const b of ['webgl', 'cpu']) {
          try { if (await tf.setBackend(b)) { await tf.ready(); break; } } catch (e) { /* essai suivant */ }
        }
        E.backend = tf.getBackend();
        E.model = await tf.loadGraphModel(base + 'modele/modele.txt');
        const w = E.model.predict(tf.zeros([1, SIZE, SIZE, 3])); await w.data(); w.dispose();
        return E;
      })();
    }
    try { return await E.loading; } catch (e) { E.loading = null; throw e; }
  }

  let R = null;
  function projection() {
    if (R) return R;
    R = new Int8Array(D * P); let s = 0x504d5631;
    for (let i = 0; i < R.length; i++) { s ^= s << 13; s ^= s >>> 17; s ^= s << 5; R[i] = (s & 1) ? 1 : -1; }
    return R;
  }
  function normalize(v) { let n = 0; for (let i = 0; i < v.length; i++) n += v[i] * v[i]; n = Math.sqrt(n) || 1; for (let i = 0; i < v.length; i++) v[i] /= n; return v; }
  function quantize(f) { let mx = 0; for (const x of f) mx = Math.max(mx, Math.abs(x)); return Int8Array.from(f, (x) => Math.round(x / (mx || 1) * 127)); }
  function b64(q) { const u = new Uint8Array(q.buffer, q.byteOffset, q.byteLength); let s = ''; for (let i = 0; i < u.length; i++) s += String.fromCharCode(u[i]); return btoa(s); }
  function unb64(s) { const bin = atob(s); const q = new Int8Array(bin.length); for (let i = 0; i < bin.length; i++) q[i] = (bin.charCodeAt(i) << 24) >> 24; return q; }
  function size(src) { return { w: src.naturalWidth || src.videoWidth || src.width, h: src.naturalHeight || src.videoHeight || src.height }; }

  /** Empreinte de la région carrée centrale d'une image (frac = part du petit côté), éventuellement en miroir. */
  async function embed(source, opts = {}) {
    const { model } = await load(E.base);
    const tf = window.tf;
    const { w, h } = size(source);
    const side = Math.min(w, h) * (opts.frac || 1);
    const region = { x: (w - side) / 2, y: (h - side) / 2, s: side };
    const cv = document.createElement('canvas'); cv.width = SIZE; cv.height = SIZE;
    const g = cv.getContext('2d', { willReadFrequently: true });
    const batch = CROPS.map((c) => {
      const s = region.s * c, x = region.x + (region.s - s) / 2, y = region.y + (region.s - s) / 2;
      g.setTransform(1, 0, 0, 1, 0, 0);
      g.fillStyle = '#fff'; g.fillRect(0, 0, SIZE, SIZE); // photos PNG transparentes : fond blanc
      if (opts.mirror) g.setTransform(-1, 0, 0, 1, SIZE, 0);
      g.drawImage(source, x, y, s, s, 0, 0, SIZE, SIZE);
      return tf.tidy(() => tf.browser.fromPixels(cv).toFloat().mul(2 / 255).sub(1));
    });
    const out = tf.tidy(() => model.predict(tf.stack(batch)).reshape([CROPS.length, D]));
    const data = await out.data();
    out.dispose(); batch.forEach((t) => t.dispose());
    const avg = new Float32Array(D);
    for (let c = 0; c < CROPS.length; c++) {
      let n = 0; for (let i = 0; i < D; i++) n += data[c * D + i] ** 2; n = Math.sqrt(n) || 1;
      for (let i = 0; i < D; i++) avg[i] += data[c * D + i] / n;
    }
    const Rm = projection(); const f = new Float32Array(P);
    for (let i = 0; i < D; i++) { const x = avg[i]; if (!x) continue; const r = i * P; for (let j = 0; j < P; j++) f[j] += x * Rm[r + j]; }
    normalize(f);
    const q = quantize(f);
    return { f, q, b64: b64(q) };
  }

  /** Index prêt à comparer : empreintes centrées (fond et éclairage communs retirés), comme le module Reconnaissance. */
  function buildIndex(refs) {
    const n = refs.length; const raw = new Float32Array(n * P); const pids = new Int32Array(n);
    refs.forEach(([pid, s], r) => { pids[r] = pid; const q = unb64(s); const v = raw.subarray(r * P, r * P + P); for (let j = 0; j < P; j++) v[j] = q[j]; normalize(v); });
    const prods = new Set(pids); let mean = null;
    if (n >= 9 && prods.size >= 3) {
      mean = new Float32Array(P);
      for (let r = 0; r < n; r++) for (let j = 0; j < P; j++) mean[j] += raw[r * P + j] / n;
      for (let r = 0; r < n; r++) { const v = raw.subarray(r * P, r * P + P); for (let j = 0; j < P; j++) v[j] -= mean[j]; normalize(v); }
    }
    return { n, raw, pids, mean };
  }
  /** Articles les plus ressemblants : note d'un article = sa photo la plus ressemblante. */
  function match(index, query, limit = 12) {
    const v = Float32Array.from(query);
    if (index.mean) for (let j = 0; j < P; j++) v[j] -= index.mean[j];
    normalize(v);
    const best = new Map();
    for (let r = 0; r < index.n; r++) {
      let d = 0; const off = r * P; for (let j = 0; j < P; j++) d += v[j] * index.raw[off + j];
      const pid = index.pids[r]; const b = best.get(pid) || [-2, -2];
      if (d > b[0]) { b[1] = b[0]; b[0] = d; } else if (d > b[1]) b[1] = d;
      best.set(pid, b);
    }
    return Array.from(best, ([id, [a]]) => ({ id, score: a }))
      .sort((x, y) => y.score - x.score).slice(0, limit);
  }
  function loadImage(src) {
    return new Promise((res, rej) => { const i = new Image(); i.decoding = 'async'; i.onload = () => res(i); i.onerror = () => rej(new Error('Image illisible.')); i.src = src; });
  }
  /** Photo choisie par le client → image réduite (2 000 px max ; orientation EXIF appliquée par le navigateur). */
  async function fromFile(file) {
    if (!file || !/^image\//.test(file.type)) throw new Error('Choisissez une photo (JPEG, PNG…).');
    if (window.createImageBitmap) {
      try { return await createImageBitmap(file, { imageOrientation: 'from-image' }); } catch (e) { /* repli ci-dessous */ }
    }
    const url = URL.createObjectURL(file);
    try { return await loadImage(url); } finally { setTimeout(() => URL.revokeObjectURL(url), 5000); }
  }

  window.PMShopPhoto = { load, embed, buildIndex, match, loadImage, fromFile, engine: E };
})();
