<?php
/** Boutique en ligne : composition de la vitrine (page d'accueil). Variables : $v, $cats, $shopUrl, $color */
use Addons\Boutique\ShopVitrine as V;
$catOpts = function (?int $sel) use ($cats): string {
    $h = '<option value="">— aucune —</option>';
    foreach ($cats as $c) {
        $h .= '<option value="' . (int) $c['id'] . '"' . ($sel === (int) $c['id'] ? ' selected' : '') . '>' . e(($c['parent_id'] ? '↳ ' : '') . $c['name']) . '</option>';
    }
    return $h;
};
$linkOpts = function (string $sel) use ($cats): string {
    $h = '';
    foreach (V::LINKS as $k => $l) {
        $h .= '<option value="' . e($k) . '"' . ($sel === $k ? ' selected' : '') . '>' . e($l) . '</option>';
    }
    $h .= '<optgroup label="Ouvrir une catégorie">';
    foreach ($cats as $c) {
        $k = 'cat:' . (int) $c['id'];
        $h .= '<option value="' . e($k) . '"' . ($sel === $k ? ' selected' : '') . '>' . e($c['name']) . '</option>';
    }
    return $h . '</optgroup>';
};
/** Choix d'une image : aperçu, fichier, ou adresse web (le serveur la télécharge et la garde). */
$imgField = function (string $key, ?string $cur, string $hint = '') {
    ob_start(); ?>
    <div class="vt-img" data-vt-img>
      <div class="vt-thumb"><?php if ($cur): ?><img src="<?= e(upload_url($cur)) ?>" alt="" data-vt-preview><?php else: ?><i class="bi bi-image" data-vt-empty></i><img src="" alt="" data-vt-preview hidden><?php endif; ?></div>
      <div class="flex-grow-1 min-w-0">
        <input type="file" name="<?= e($key) ?>" accept="image/jpeg,image/png,image/webp" class="form-control form-control-sm" data-vt-file>
        <input type="url" name="<?= e($key) ?>_url" class="form-control form-control-sm mt-1" placeholder="… ou adresse web d'une image (https://…)" maxlength="1000">
        <div class="d-flex justify-content-between mt-1"><span class="form-text m-0"><?= e($hint) ?></span>
          <?php if ($cur): ?><label class="form-check small m-0"><input type="checkbox" class="form-check-input" name="<?= e($key) ?>_del" value="1"> Retirer</label><?php endif; ?></div>
      </div>
    </div>
    <?php return ob_get_clean();
};
$badges = array_pad($v['badges'], V::MAX_BADGES, ['icon' => 'star', 'text' => '']);
$cols = array_pad($v['collections'], V::MAX_COLLECTIONS, ['label' => '', 'img' => null, 'cat' => null]);
$promos = array_pad($v['promos'], V::MAX_PROMOS, ['title' => '', 'text' => '', 'button' => '', 'img' => null, 'link' => 'catalog']);
$brands = array_pad($v['brands'], V::MAX_BRANDS, ['group' => '', 'name' => '', 'text' => '', 'more' => '', 'img' => null, 'link' => 'search']);
$shownBrands = min(V::MAX_BRANDS, count($v['brands']) + 4);
$groupNames = array_keys(V::brandGroups($v));
$brandLinkOpts = function (string $sel) use ($cats): string {
    $h = '';
    foreach (V::BRAND_LINKS as $k => $l) {
        $h .= '<option value="' . e($k) . '"' . ($sel === $k ? ' selected' : '') . '>' . e($l) . '</option>';
    }
    $h .= '<optgroup label="Ouvrir une catégorie">';
    foreach ($cats as $c) {
        $k = 'cat:' . (int) $c['id'];
        $h .= '<option value="' . e($k) . '"' . ($sel === $k ? ' selected' : '') . '>' . e($c['name']) . '</option>';
    }
    return $h . '</optgroup>';
};
?>
<style>
  .vt-img{display:flex;gap:.75rem;align-items:flex-start}.vt-thumb{width:76px;height:76px;border-radius:12px;background:#f1f3f5;display:grid;place-items:center;overflow:hidden;flex:none;border:1px solid #e5e7eb}
  .vt-thumb img{width:100%;height:100%;object-fit:cover}.vt-thumb i{font-size:1.6rem;color:#adb5bd}
  .vt-card .card-header{font-weight:600}.vt-num{display:inline-grid;place-items:center;width:1.6rem;height:1.6rem;border-radius:50%;background:var(--bs-primary);color:#fff;font-size:.8rem;margin-right:.4rem}
  .vt-sub{border:1px dashed #dee2e6;border-radius:12px;padding:.75rem}
</style>
<div class="d-flex flex-wrap gap-2 align-items-center mb-3">
  <a href="<?= e(url('/boutique-admin/reglages')) ?>" class="btn btn-outline-secondary btn-sm"><i class="bi bi-arrow-left"></i> Réglages et articles</a>
  <a href="<?= e($shopUrl) ?>" class="btn btn-primary btn-sm" target="_blank" rel="noopener" data-no-progress><i class="bi bi-box-arrow-up-right"></i> Voir la boutique</a>
  <span class="ms-auto small text-secondary">Couleur principale : <span class="badge" style="background:<?= e($color) ?>"><?= e($color) ?></span> (réglée dans « Réglages »)</span>
</div>

<form method="post" action="<?= e(url('/boutique-admin/vitrine')) ?>" enctype="multipart/form-data"><?= csrf_field() ?>
<div class="row g-3">
  <div class="col-xl-8">
    <div class="card vt-card mb-3"><div class="card-header"><span class="vt-num">1</span> Style et couleurs</div><div class="card-body row g-3">
      <div class="col-12"><div class="form-check form-switch"><input type="checkbox" class="form-check-input" name="on" value="1" id="vtOn" <?= $v['on'] ? 'checked' : '' ?>><label class="form-check-label fw-semibold" for="vtOn">Afficher la vitrine sur la page d'accueil de la boutique</label></div>
        <div class="form-text">Désactivée : la boutique garde son bandeau simple. Les articles, le panier et la commande ne changent pas.</div></div>
      <div class="col-md-6"><label class="form-label">Style</label><select name="style" class="form-select"><?php foreach (V::STYLES as $k => $l): ?><option value="<?= e($k) ?>" <?= $v['style'] === $k ? 'selected' : '' ?>><?= e($l) ?></option><?php endforeach; ?></select></div>
      <div class="col-6 col-md-3"><label class="form-label">Couleur d'accent</label><input type="color" name="accent" value="<?= e($v['accent']) ?>" class="form-control form-control-color w-100" title="Dorures, boutons secondaires"></div>
      <div class="col-6 col-md-3"><label class="form-label">Fond clair</label><input type="color" name="bg" value="<?= e($v['bg']) ?>" class="form-control form-control-color w-100" title="Fond des sections claires"></div>
    </div></div>

    <div class="card vt-card mb-3"><div class="card-header"><span class="vt-num">2</span> Bandeau principal</div><div class="card-body row g-3">
      <div class="col-12"><label class="form-label">Photo du bandeau</label><?= $imgField('hero_img', $v['hero']['img'], 'Portrait ou photo de produit ; 1 600 px au plus, recadrée automatiquement.') ?></div>
      <div class="col-md-6"><label class="form-label">Titre</label><input name="hero[title]" value="<?= e($v['hero']['title']) ?>" class="form-control" maxlength="60" placeholder="ex. La Cour des"></div>
      <div class="col-md-6"><label class="form-label">Mot en écriture dorée</label><input name="hero[script]" value="<?= e($v['hero']['script']) ?>" class="form-control" maxlength="40" placeholder="ex. Divas"></div>
      <div class="col-md-8"><label class="form-label">Phrase d'accroche</label><input name="hero[text]" value="<?= e($v['hero']['text']) ?>" class="form-control" maxlength="200"></div>
      <div class="col-md-4"><label class="form-label">Texte du bouton</label><input name="hero[button]" value="<?= e($v['hero']['button']) ?>" class="form-control" maxlength="40"></div>
      <div class="col-md-6"><label class="form-label">Petit texte au-dessus du titre <span class="text-secondary">(facultatif)</span></label><input name="hero[kicker]" value="<?= e($v['hero']['kicker']) ?>" class="form-control" maxlength="60" placeholder="ex. Nouvelle collection"></div>
      <div class="col-12"><label class="form-label">Slogan de la marque <span class="text-secondary">(bandeau sous la photo ; chaque phrase apparaît l'une après l'autre)</span></label><input name="slogan" value="<?= e($v['slogan']) ?>" class="form-control" maxlength="200" placeholder="ex. Révélez votre beauté. Affirmez votre féminité. Incarnez votre élégance."></div>
    </div></div>

    <div class="card vt-card mb-3"><div class="card-header"><span class="vt-num">3</span> Engagements <span class="text-secondary fw-normal small">(4 au plus, sous le bandeau)</span></div><div class="card-body row g-2">
      <?php foreach ($badges as $i => $b): ?>
      <div class="col-md-6"><div class="input-group">
        <select name="badges[<?= $i ?>][icon]" class="form-select" style="max-width:11rem" aria-label="Icône"><?php foreach (V::ICONS as $k => $l): ?><option value="<?= e($k) ?>" <?= $b['icon'] === $k ? 'selected' : '' ?>><?= e($l) ?></option><?php endforeach; ?></select>
        <input name="badges[<?= $i ?>][text]" value="<?= e($b['text']) ?>" class="form-control" maxlength="90" placeholder="ex. Paiement sécurisé">
      </div></div>
      <?php endforeach; ?>
    </div></div>

    <div class="card vt-card mb-3"><div class="card-header"><span class="vt-num">4</span> Collections en cercles <span class="text-secondary fw-normal small">(8 au plus ; un clic affiche la catégorie)</span></div><div class="card-body row g-3">
      <?php foreach ($cols as $i => $c): ?>
      <div class="col-md-6"><div class="vt-sub">
        <div class="row g-2 mb-2"><div class="col-7"><input name="collections[<?= $i ?>][label]" value="<?= e($c['label']) ?>" class="form-control form-control-sm" maxlength="40" placeholder="Nom (ex. Perruques & Tissages)"></div>
          <div class="col-5"><select name="collections[<?= $i ?>][cat]" class="form-select form-select-sm" aria-label="Catégorie"><?= $catOpts($c['cat']) ?></select></div></div>
        <?= $imgField('col_img_' . $i, $c['img'], 'Image carrée de préférence.') ?>
      </div></div>
      <?php endforeach; ?>
    </div></div>

    <div class="card vt-card mb-3"><div class="card-header"><span class="vt-num">5</span> Blocs promotionnels <span class="text-secondary fw-normal small">(4 au plus)</span></div><div class="card-body row g-3">
      <?php foreach ($promos as $i => $pr): ?>
      <div class="col-md-6"><div class="vt-sub">
        <input name="promos[<?= $i ?>][title]" value="<?= e($pr['title']) ?>" class="form-control form-control-sm mb-2" maxlength="70" placeholder="Titre (ex. Shoppe ta nouvelle identité)">
        <textarea name="promos[<?= $i ?>][text]" class="form-control form-control-sm mb-2" rows="2" maxlength="160" placeholder="Texte court"><?= e($pr['text']) ?></textarea>
        <div class="row g-2 mb-2"><div class="col-5"><input name="promos[<?= $i ?>][button]" value="<?= e($pr['button']) ?>" class="form-control form-control-sm" maxlength="30" placeholder="Bouton (ex. Découvrir)"></div>
          <div class="col-7"><select name="promos[<?= $i ?>][link]" class="form-select form-select-sm" aria-label="Lien du bouton"><?= $linkOpts($pr['link']) ?></select></div></div>
        <?= $imgField('promo_img_' . $i, $pr['img'], 'Photo du bloc.') ?>
      </div></div>
      <?php endforeach; ?>
    </div></div>

    <div class="card vt-card mb-3"><div class="card-header"><span class="vt-num">6</span> Nos marques <span class="text-secondary fw-normal small">(<?= V::MAX_BRANDS ?> au plus, regroupées par univers)</span></div><div class="card-body">
      <div class="row g-2 mb-3">
        <div class="col-md-5"><label class="form-label">Titre de la section</label><input name="brands_title" value="<?= e($v['brands_title']) ?>" class="form-control" maxlength="60" placeholder="Nos marques"></div>
        <div class="col-md-7"><label class="form-label">Phrase d'introduction <span class="text-secondary">(facultatif)</span></label><input name="brands_text" value="<?= e($v['brands_text']) ?>" class="form-control" maxlength="200"></div>
      </div>
      <p class="small text-secondary">L'<b>univers</b> regroupe les marques (ex. « Soins du visage et parapharmacie ») : écrivez-le à l'identique pour chaque marque du même univers. Les univers s'affichent dans l'ordre de saisie. Une marque sans photo s'affiche avec son initiale.</p>
      <datalist id="vtGroups"><?php foreach ($groupNames as $g): ?><option value="<?= e($g) ?>"><?php endforeach; ?></datalist>
      <div class="row g-3">
      <?php foreach ($brands as $i => $b): if ($i === $shownBrands): ?></div><details class="mt-3"><summary class="small fw-semibold">Ajouter d'autres marques (jusqu'à <?= V::MAX_BRANDS ?>)</summary><div class="row g-3 mt-1"><?php endif; ?>
      <div class="col-md-6"><div class="vt-sub">
        <div class="row g-2 mb-2"><div class="col-6"><input name="brands[<?= $i ?>][group]" value="<?= e($b['group']) ?>" list="vtGroups" class="form-control form-control-sm" maxlength="60" placeholder="Univers"></div>
          <div class="col-6"><input name="brands[<?= $i ?>][name]" value="<?= e($b['name']) ?>" class="form-control form-control-sm fw-semibold" maxlength="40" placeholder="Marque (ex. CeraVe)"></div></div>
        <input name="brands[<?= $i ?>][text]" value="<?= e($b['text']) ?>" class="form-control form-control-sm mb-2" maxlength="120" placeholder="Description courte (ex. Hydratation, nettoyage et barrière cutanée.)">
        <textarea name="brands[<?= $i ?>][more]" class="form-control form-control-sm mb-2" rows="2" maxlength="700" placeholder="Présentation de la marque (facultatif, affichée par « En savoir plus »)"><?= e($b['more']) ?></textarea>
        <select name="brands[<?= $i ?>][link]" class="form-select form-select-sm mb-2" aria-label="Clic sur la marque"><?= $brandLinkOpts($b['link']) ?></select>
        <?= $imgField('brand_img_' . $i, $b['img'], 'Photo des produits de la marque.') ?>
      </div></div>
      <?php endforeach; ?>
      <?php if ($shownBrands < V::MAX_BRANDS): ?></div></details><?php else: ?></div><?php endif; ?>
    </div></div>

    <div class="card vt-card mb-3"><div class="card-header"><span class="vt-num">7</span> À propos <span class="text-secondary fw-normal small">(section en bas de l'accueil, lien « À propos » dans l'en-tête)</span></div><div class="card-body row g-3">
      <div class="col-md-4"><label class="form-label">Petit titre</label><input name="about[kicker]" value="<?= e($v['about']['kicker']) ?>" class="form-control" maxlength="40" placeholder="À propos"></div>
      <div class="col-md-8"><label class="form-label">Titre</label><input name="about[title]" value="<?= e($v['about']['title']) ?>" class="form-control" maxlength="90" placeholder="ex. Bienvenue dans l'univers des Divas"></div>
      <div class="col-12"><label class="form-label">Texte <span class="text-secondary">(laissez une ligne vide entre deux paragraphes ; une phrase courte seule devient un intertitre)</span></label><textarea name="about[text]" class="form-control" rows="10" maxlength="5000"><?= e($v['about']['text']) ?></textarea></div>
      <div class="col-12"><label class="form-label">Citation mise en valeur <span class="text-secondary">(facultatif)</span></label><input name="about[quote]" value="<?= e($v['about']['quote']) ?>" class="form-control" maxlength="200" placeholder="ex. Une Diva ne suit pas les tendances, elle impose sa signature."></div>
      <div class="col-12"><label class="form-label">Photo <span class="text-secondary">(facultatif)</span></label><?= $imgField('about_img', $v['about']['img'], 'Portrait vertical de préférence.') ?></div>
    </div></div>

    <div class="card vt-card mb-3"><div class="card-header"><span class="vt-num">8</span> Pied de page</div><div class="card-body row g-3">
      <div class="col-md-6"><label class="form-label">Phrase en écriture dorée</label><input name="footer[script]" value="<?= e($v['footer']['script']) ?>" class="form-control" maxlength="80" placeholder="ex. À une beauté royale à portée de main."></div>
      <div class="col-md-6"><label class="form-label">Titre de l'information</label><input name="footer[info_title]" value="<?= e($v['footer']['info_title']) ?>" class="form-control" maxlength="60" placeholder="ex. Pour le Niger :"></div>
      <div class="col-12"><label class="form-label">Information (livraison, point relais…)</label><textarea name="footer[info]" class="form-control" rows="2" maxlength="300"><?= e($v['footer']['info']) ?></textarea></div>
      <div class="col-md-5"><label class="form-label">Signature</label><input name="footer[sign]" value="<?= e($v['footer']['sign']) ?>" class="form-control" maxlength="60"></div>
      <div class="col-md-7"><label class="form-label">Texte de la signature</label><input name="footer[sign_text]" value="<?= e($v['footer']['sign_text']) ?>" class="form-control" maxlength="120"></div>
    </div></div>
  </div>

  <div class="col-xl-4">
    <div class="card mb-3 position-sticky" style="top:1rem"><div class="card-body">
      <button class="btn btn-success w-100 btn-lg"><i class="bi bi-check2-circle"></i> Enregistrer la vitrine</button>
      <p class="small text-secondary mt-3 mb-2"><i class="bi bi-globe2"></i> <b>Images trouvées sur Internet</b> : collez l'adresse de l'image (clic droit sur l'image → « Copier l'adresse de l'image »). POS Marwa la télécharge et la garde dans la boutique. Utilisez seulement des images dont vous avez le droit d'usage (vos photos, ou des banques d'images libres de droits).</p>
      <p class="small text-secondary mb-0"><i class="bi bi-phone"></i> Sur téléphone, le bouton « Choisir un fichier » ouvre la galerie ou l'appareil photo.</p>
    </div></div>
  </div>
</div>
</form>

<div class="card mb-3"><div class="card-header"><i class="bi bi-box-seam"></i> Modèle de vitrine (sauvegarde, copie vers une autre installation)</div><div class="card-body d-flex flex-wrap gap-3 align-items-end">
  <a class="btn btn-outline-primary" href="<?= e(url('/boutique-admin/vitrine/export')) ?>" data-no-progress><i class="bi bi-download"></i> Exporter la vitrine (.zip)</a>
  <form method="post" action="<?= e(url('/boutique-admin/vitrine/import')) ?>" enctype="multipart/form-data" class="d-flex gap-2 align-items-end flex-wrap" data-confirm="Remplacer la vitrine actuelle par ce modèle ?"><?= csrf_field() ?>
    <div><label class="form-label small mb-1">Importer un modèle (.zip)</label><input type="file" name="modele" accept=".zip,application/zip" class="form-control form-control-sm" required></div>
    <button class="btn btn-outline-secondary btn-sm"><i class="bi bi-upload"></i> Importer</button>
  </form>
  <div class="small text-secondary">Le modèle contient les textes et les images ; les collections sont reliées à vos catégories par leur nom.</div>
</div></div>
