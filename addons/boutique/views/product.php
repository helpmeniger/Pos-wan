<?php
/** Boutique en ligne : page d'un article (adresse à partager, lisible par Google). Variables : $p, $similar, $config. */
$withCart = true;
include __DIR__ . '/_head.php';
$out = $p['avail'] !== null && $p['avail'] <= 0;
$stockTxt = '';
if ($config['stock'] !== 'none' && $p['avail'] !== null) {
    $stockTxt = $out ? '<span class="shop-stock out"><i class="bi bi-x-circle"></i> Rupture de stock</span>'
        : ($config['stock'] === 'qty' ? '<span class="shop-stock"><i class="bi bi-check-circle"></i> ' . e(qty($p['avail'])) . ' en stock</span>'
        : ($p['avail'] <= 5 ? '<span class="shop-stock low"><i class="bi bi-hourglass-split"></i> Plus que ' . e(qty($p['avail'])) . '</span>' : '<span class="shop-stock"><i class="bi bi-check-circle"></i> En stock</span>'));
}
?>
<main class="container py-3 pb-5">
  <nav aria-label="Fil d'Ariane" class="small mb-2"><a href="<?= e(url('/boutique')) ?>" class="shop-back"><i class="bi bi-arrow-left"></i> <?= e($shopTitle) ?></a></nav>
  <article class="row g-4" itemscope itemtype="https://schema.org/Product" data-product-page="<?= (int) $p['id'] ?>">
    <div class="col-md-6"><div class="shop-product-img"><?php if ($p['img']): ?><img src="<?= e($p['img']) ?>" alt="<?= e($p['name']) ?>" itemprop="image"><?php else: ?><div class="shop-ph"><?= e(mb_strtoupper(mb_substr($p['name'], 0, 1))) ?></div><?php endif; ?></div></div>
    <div class="col-md-6 d-flex flex-column">
      <h1 class="h3 fw-bold" itemprop="name"><?= e($p['name']) ?></h1>
      <div class="shop-price fs-3 mb-2"><?= e(money($p['price'])) ?><?php if ($p['old']): ?><del><?= e(money($p['old'])) ?></del><?php endif; ?><?php if ($p['unit'] && $p['decimal']): ?> <small class="text-secondary">/ <?= e($p['unit']) ?></small><?php endif; ?></div>
      <div class="mb-3"><?= $stockTxt ?></div>
      <?php if ($p['desc'] !== ''): ?><div class="shop-desc mb-3" itemprop="description"><?= nl2br(e($p['desc'])) ?></div><?php endif; ?>
      <div class="d-flex gap-2 align-items-center mt-auto">
        <div class="shop-qty"><button type="button" data-p-minus aria-label="Moins">−</button><input type="number" min="1" step="<?= $p['decimal'] ? '0.1' : '1' ?>" value="1" data-p-qty aria-label="Quantité"><button type="button" data-p-plus aria-label="Plus">+</button></div>
        <button type="button" class="btn btn-shop btn-lg flex-grow-1" data-buy="<?= (int) $p['id'] ?>" <?= $out || !$open ? 'disabled' : '' ?>><i class="bi bi-bag-plus"></i> Ajouter au panier</button>
      </div>
      <?php if (!$open): ?><div class="small text-secondary mt-2">Les commandes en ligne sont momentanément suspendues.</div><?php endif; ?>
      <div class="d-flex gap-2 mt-3 flex-wrap">
        <a class="btn btn-sm btn-outline-secondary" href="<?= e(url('/boutique')) ?>"><i class="bi bi-grid"></i> Tous les articles</a>
        <?php if ($whatsapp !== ''): ?><a class="btn btn-sm btn-outline-success" href="https://wa.me/<?= e($whatsapp) ?>?text=<?= rawurlencode('Bonjour, je suis intéressé(e) par : ' . $p['name'] . ' ' . ($canonical ?? '')) ?>" target="_blank" rel="noopener"><i class="bi bi-whatsapp"></i> Poser une question</a><?php endif; ?>
      </div>
    </div>
  </article>
  <?php if ($similar): ?>
  <section class="mt-5">
    <h2 class="shop-h2">Dans la même catégorie</h2>
    <div class="shop-grid">
      <?php foreach ($similar as $s): ?>
      <a class="shop-item text-decoration-none" href="<?= e($s['url']) ?>" style="color:inherit"><div class="shop-img"><?php if ($s['img']): ?><img src="<?= e($s['img']) ?>" alt="<?= e($s['name']) ?>" loading="lazy"><?php else: ?><div class="shop-ph"><?= e(mb_strtoupper(mb_substr($s['name'], 0, 1))) ?></div><?php endif; ?></div>
        <div class="shop-body"><div class="shop-title"><?= e($s['name']) ?></div><div class="shop-price"><?= e(money($s['price'])) ?></div></div></a>
      <?php endforeach; ?>
    </div>
  </section>
  <?php endif; ?>
</main>
<?php include __DIR__ . '/_cart.php'; ?>
<?php include __DIR__ . '/_foot.php'; ?>
<script type="application/json" id="shop-config"><?= json_encode($config, JSON_HEX_TAG | JSON_HEX_AMP | JSON_HEX_APOS | JSON_HEX_QUOT | JSON_UNESCAPED_UNICODE) ?></script>
<script type="application/json" id="shop-catalog"><?= json_encode([$p], JSON_HEX_TAG | JSON_HEX_AMP | JSON_HEX_APOS | JSON_HEX_QUOT | JSON_UNESCAPED_UNICODE) ?></script>
<script src="<?= e(asset('vendor/bootstrap/bootstrap.bundle.min.js')) ?>"></script>
<script src="<?= e(asset('js/progress.js')) ?>"></script>
<script src="<?= e(asset('addons/boutique/shop.js')) ?>"></script>
</body>
</html>
