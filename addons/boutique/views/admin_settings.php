<?php
/** Boutique en ligne : réglages et articles publiés. */
use Addons\Boutique\ShopService as S;
$v = fn (string $k, string $d = '') => S::setting($k, $d);
?>
<div class="row g-3">
  <div class="col-xl-5">
    <div class="card mb-3"><div class="card-body d-flex gap-3 align-items-center">
      <div data-qr="<?= e($shopUrl) ?>" data-qr-size="3" style="width:110px;flex:none"></div>
      <div class="min-w-0"><div class="fw-bold">Adresse de votre boutique</div>
        <div class="input-group input-group-sm my-1"><input class="form-control" value="<?= e($shopUrl) ?>" readonly aria-label="Adresse"><a class="btn btn-primary" href="<?= e($shopUrl) ?>" target="_blank" rel="noopener" data-no-progress><i class="bi bi-box-arrow-up-right"></i></a></div>
        <div class="small text-secondary">Partagez ce lien ou ce QR code (WhatsApp, Facebook, affiche en boutique). <?= (int) $online ?> article(s) en ligne.</div></div>
    </div></div>
    <div class="card mb-3"><div class="card-header"><i class="bi bi-camera"></i> Recherche par photo</div><div class="card-body">
      <?php if (!$photo['engine']): ?>
        <div class="text-secondary small"><i class="bi bi-info-circle"></i> Indisponible : le moteur de reconnaissance (dossier <code>addons/vision</code>, livré avec POS Marwa) est absent de cette installation.</div>
      <?php else: ?>
        <p class="small text-secondary mb-2">Vos clients photographient un article (ou choisissent une photo) et la boutique leur montre les articles qui lui ressemblent le plus.
          POS Marwa apprend à partir des <b>photos de vos fiches articles</b><?= $photo['vision_refs'] ? ' et des ' . (int) $photo['vision_refs'] . ' photos apprises à la caisse (module Reconnaissance)' : '' ?>.
          Le calcul se fait dans ce navigateur ; la photo du client reste sur son téléphone.</p>
        <div class="d-flex flex-wrap gap-3 mb-2 small">
          <span><b><?= (int) $photo['with_image'] ?></b> article(s) en ligne avec photo</span>
          <span class="text-success"><b data-learn-done><?= (int) $photo['learned'] ?></b> appris</span>
          <span class="<?= $photo['pending'] ? 'text-warning-emphasis' : 'text-secondary' ?>"><b data-learn-pending><?= (int) $photo['pending'] ?></b> à apprendre</span>
        </div>
        <div data-photo-learn data-pending="<?= e(url('/boutique-admin/photos/a-apprendre')) ?>" data-post="<?= e(url('/boutique-admin/photos')) ?>" data-auto="<?= $photo['pending'] > 0 && $photo['enabled'] ? '1' : '0' ?>">
          <div class="d-flex gap-2 flex-wrap">
            <button type="button" class="btn btn-sm btn-primary" data-learn-start><i class="bi bi-mortarboard"></i> Apprendre les photos maintenant</button>
            <form method="post" action="<?= e(url('/boutique-admin/photos/oublier')) ?>" class="d-inline" data-confirm="Effacer les empreintes et réapprendre toutes les photos ?"><?= csrf_field() ?><button class="btn btn-sm btn-outline-secondary"><i class="bi bi-arrow-repeat"></i> Tout réapprendre</button></form>
          </div>
          <div class="progress mt-2" role="progressbar" hidden style="height:1.1rem"><div class="progress-bar" data-learn-bar style="width:0%"></div></div>
          <div class="small mt-2 text-secondary" data-learn-text><?= $photo['pending'] ? 'L\'apprentissage démarre tout seul quand cette page est ouverte.' : ($photo['with_image'] ? '<i class="bi bi-check-circle text-success"></i> Toutes les photos des articles en ligne sont apprises.' : 'Ajoutez des photos aux fiches articles pour activer la recherche par photo.') ?></div>
          <?php if (!$photo['enabled']): ?><div class="small text-warning-emphasis mt-1">La recherche par photo est désactivée dans les réglages ci-dessous : les clients ne voient pas le bouton.</div><?php endif; ?>
        </div>
        <div class="small text-secondary mt-2">Une nouvelle photo de fiche est apprise la prochaine fois que cette page est ouverte. Plus la photo de la fiche ressemble à ce que le client photographie (article seul, de face, bien éclairé), meilleurs sont les résultats.</div>
      <?php endif; ?>
    </div></div>
    <form method="post" action="<?= e(url('/boutique-admin/reglages')) ?>" class="card"><?= csrf_field() ?>
      <div class="card-header"><i class="bi bi-sliders"></i> Réglages</div>
      <div class="card-body row g-3">
        <div class="col-12 form-check form-switch ms-2"><input class="form-check-input" type="checkbox" name="enabled" value="1" id="sEn" <?= $v('enabled', '1') === '1' ? 'checked' : '' ?>><label class="form-check-label fw-bold" for="sEn">Boutique en ligne ouverte</label></div>
        <div class="col-md-8"><label class="form-label">Nom affiché</label><input name="title" class="form-control" value="<?= e($v('title')) ?>" placeholder="<?= e((string) setting('company_name')) ?>" maxlength="100"></div>
        <div class="col-md-4"><label class="form-label">Couleur</label><input type="color" name="color" class="form-control form-control-color w-100" value="<?= e($v('color', '#0d6efd')) ?>" title="Couleur des boutons, du bandeau d'accueil et des liens de la boutique"></div>
        <div class="col-12"><label class="form-label">Phrase d'accueil</label><input name="tagline" class="form-control" value="<?= e($v('tagline')) ?>" maxlength="200"></div>
        <div class="col-12"><label class="form-label">Caisse de la boutique en ligne <span class="text-secondary small">(son entrepôt fournit le stock affiché)</span></label>
          <select name="register_id" class="form-select"><?php foreach ($registers as $r): ?><option value="<?= (int) $r['id'] ?>" <?= (int) ($current['id'] ?? 0) === (int) $r['id'] ? 'selected' : '' ?>><?= e($r['name']) ?> — <?= e($r['store']) ?> (stock : <?= e($r['warehouse']) ?>)</option><?php endforeach; ?></select></div>
        <div class="col-12 form-check form-switch ms-2"><input class="form-check-input" type="checkbox" name="require_open" value="1" id="sOpen" <?= $v('require_open', '0') === '1' ? 'checked' : '' ?>><label class="form-check-label" for="sOpen">Accepter les commandes seulement quand cette caisse est ouverte</label></div>
        <div class="col-md-6"><label class="form-label">Affichage du stock</label><select name="stock_display" class="form-select"><?php foreach (['badge' => '« En stock » / « Plus que 3 »', 'qty' => 'Quantité exacte', 'none' => 'Ne pas afficher'] as $k => $l): ?><option value="<?= $k ?>" <?= $v('stock_display', 'badge') === $k ? 'selected' : '' ?>><?= e($l) ?></option><?php endforeach; ?></select></div>
        <div class="col-md-6"><label class="form-label">Articles épuisés</label><select name="out_of_stock" class="form-select"><option value="show" <?= $v('out_of_stock', 'show') === 'show' ? 'selected' : '' ?>>Affichés « Épuisé »</option><option value="hide" <?= $v('out_of_stock') === 'hide' ? 'selected' : '' ?>>Masqués</option></select></div>
        <div class="col-12 form-check form-switch ms-2"><input class="form-check-input" type="checkbox" name="delivery" value="1" id="sDel" <?= $v('delivery', '1') === '1' ? 'checked' : '' ?>><label class="form-check-label" for="sDel">Proposer la livraison</label></div>
        <div class="col-md-6"><label class="form-label">Frais de livraison</label><div class="input-group"><input type="number" name="delivery_fee" min="0" step="1" class="form-control" value="<?= e($v('delivery_fee', '0')) ?>"><span class="input-group-text"><?= e(currency()['symbol']) ?></span></div></div>
        <div class="col-md-6"><label class="form-label">Commande minimum</label><div class="input-group"><input type="number" name="min_order" min="0" step="1" class="form-control" value="<?= e($v('min_order', '0')) ?>"><span class="input-group-text"><?= e(currency()['symbol']) ?></span></div></div>
        <div class="col-12 border-top pt-3"><div class="fw-bold mb-1"><i class="bi bi-google"></i> Google et moteurs de recherche</div>
          <div class="form-check form-switch"><input class="form-check-input" type="checkbox" name="seo_index" value="1" id="sSeo" <?= $v('seo_index', '1') === '1' ? 'checked' : '' ?>><label class="form-check-label" for="sSeo">Rendre la boutique trouvable sur Google, Bing… (chaque article a sa page)</label></div>
          <div class="small text-secondary mt-1">Plan du site à déclarer dans Google Search Console : <a href="<?= e($sitemap) ?>" target="_blank" rel="noopener" data-no-progress><?= e($sitemap) ?></a>. Seule la boutique est ouverte aux moteurs : la caisse, la gestion, les paniers, comptes et reçus des clients ne le sont jamais.</div></div>
        <div class="col-12"><label class="form-label">Code de vérification Google Search Console <span class="text-secondary small">(facultatif : collez le code ou la balise &lt;meta&gt; fournie par Google)</span></label><input name="google_verify" class="form-control" value="<?= e($v('google_verify')) ?>" maxlength="300" autocomplete="off"></div>
        <div class="col-12 form-check form-switch ms-2"><input class="form-check-input" type="checkbox" name="photo_search" value="1" id="sPhoto" <?= $v('photo_search', '1') === '1' ? 'checked' : '' ?>><label class="form-check-label" for="sPhoto">Recherche par photo dans la boutique</label></div>
        <div class="col-12"><label class="form-label">Numéro WhatsApp de la boutique <span class="text-secondary small">(facultatif, avec l'indicatif : 22790000000)</span></label><input name="whatsapp" class="form-control" value="<?= e($v('whatsapp')) ?>" maxlength="20" inputmode="tel"></div>
      </div>
      <div class="card-footer"><button class="btn btn-primary"><i class="bi bi-check2"></i> Enregistrer</button></div>
    </form>
  </div>
  <div class="col-xl-7">
    <div class="card"><div class="card-header d-flex flex-wrap gap-2 align-items-center"><span><i class="bi bi-grid"></i> Articles en ligne</span>
      <form class="ms-auto d-flex gap-1" method="get"><input name="q" value="<?= e($q) ?>" class="form-control form-control-sm" placeholder="Rechercher un article"><button class="btn btn-sm btn-outline-secondary"><i class="bi bi-search"></i></button></form></div>
      <div class="card-body small text-secondary py-2">Tous les articles actifs sont en ligne, sauf ceux que vous masquez ici (et les médicaments sur ordonnance ou les articles réservés au restaurant). La photo vient de la fiche article. Écrivez ici la description affichée aux clients (sinon, celle de la fiche est utilisée) : elle apparaît sur la page de l'article et dans Google.</div>
      <ul class="list-group list-group-flush">
      <?php foreach ($p['rows'] as $a): $blocked = (int) $a['requires_prescription'] || (int) $a['is_controlled']; ?>
        <li class="list-group-item">
          <form method="post" action="<?= e(url('/boutique-admin/articles/' . $a['id'])) ?>" class="d-flex gap-2 align-items-start flex-wrap" data-shop-product><?= csrf_field() ?><input type="hidden" name="q" value="<?= e($q) ?>"><input type="hidden" name="page" value="<?= (int) $p['page'] ?>">
            <div style="width:52px;height:52px;flex:none" class="rounded overflow-hidden bg-body-tertiary d-grid"><?php if ($a['image']): ?><img src="<?= e(upload_url($a['image'])) ?>" alt="" style="width:100%;height:100%;object-fit:cover" loading="lazy"><?php else: ?><i class="bi bi-image text-secondary m-auto"></i><?php endif; ?></div>
            <div class="flex-grow-1" style="min-width:200px"><div class="fw-bold"><?= e($a['name']) ?> <?php if ((int) $a['featured']): ?><span class="badge text-bg-warning"><i class="bi bi-star-fill"></i> À la une</span><?php endif; ?></div>
              <div class="small text-secondary"><?= e($a['category'] ?? 'Sans catégorie') ?> · <?= e(money($a['promo_price'] ?: $a['sale_price'])) ?><?= !$a['image'] ? ' · <span class="text-warning-emphasis">sans photo</span>' : '' ?></div>
              <label class="form-label small mb-0 mt-1" for="wd<?= (int) $a['id'] ?>">Description dans la boutique <span class="text-secondary">(et sur Google)</span></label>
              <textarea name="web_description" id="wd<?= (int) $a['id'] ?>" rows="3" maxlength="2000" class="form-control form-control-sm" placeholder="<?= e(trim((string) ($a['description'] ?? '')) !== '' ? 'Vide = description de la fiche : ' . mb_substr((string) $a['description'], 0, 120) : 'Ex. : taille, matière, contenance, utilisation, garantie…') ?>"><?= e($a['web_description'] ?? '') ?></textarea>
              <div class="d-flex justify-content-between"><span data-saved class="small"></span><span class="small text-secondary" data-count></span></div></div>
            <div class="d-flex flex-column gap-1" style="min-width:150px">
              <?php if ($blocked): ?><span class="badge text-bg-secondary">Sur ordonnance : jamais en ligne</span><?php else: ?>
              <div class="form-check form-switch"><input class="form-check-input" type="checkbox" name="online" value="1" id="on<?= (int) $a['id'] ?>" <?= (int) $a['hidden'] ? '' : 'checked' ?>><label class="form-check-label small" for="on<?= (int) $a['id'] ?>">En ligne</label></div>
              <div class="form-check form-switch"><input class="form-check-input" type="checkbox" name="featured" value="1" id="ft<?= (int) $a['id'] ?>" <?= (int) $a['featured'] ? 'checked' : '' ?>><label class="form-check-label small" for="ft<?= (int) $a['id'] ?>">À la une</label></div>
              <button class="btn btn-sm btn-outline-primary py-0">Enregistrer</button>
              <a class="small" href="<?= e(url('/boutique/article/' . $a['id'])) ?>" target="_blank" rel="noopener" data-no-progress><i class="bi bi-box-arrow-up-right"></i> Voir en ligne</a><?php endif; ?>
            </div>
          </form>
        </li>
      <?php endforeach; ?>
      </ul></div>
    <?= App\Core\View::partial('partials/pagination', ['p' => $p]) ?>
  </div>
</div>
