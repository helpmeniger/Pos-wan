<?php
/** Vitrine (haut de la page d'accueil) : bandeau photo, engagements, collections, blocs promotionnels. Variables : $vitrine, $whatsapp, $shopTitle */
$vt = $vitrine;
$h = $vt['hero'];
$go = function (string $link, string $msg = '') use ($whatsapp, $shopTitle): string {
    if ($link === 'whatsapp' && $whatsapp !== '') {
        return 'href="https://wa.me/' . e($whatsapp) . '?text=' . rawurlencode('Bonjour ' . $shopTitle . ', ' . $msg) . '" target="_blank" rel="noopener"';
    }
    if (str_starts_with($link, 'cat:')) {
        return 'href="#catalogue" data-go-cat="' . (int) substr($link, 4) . '"';
    }
    return 'href="#catalogue" data-go="catalog"';
};
?>
<section class="vt-hero<?= $h['img'] ? '' : ' vt-hero-noimg' ?>">
  <?php if ($h['img']): ?><div class="vt-hero-media"><img src="<?= e(upload_url($h['img'])) ?>" alt="<?= e(trim($h['title'] . ' ' . $h['script'])) ?>" fetchpriority="high"></div><?php endif; ?>
  <div class="vt-hero-txt">
    <?php if ($h['kicker'] !== ''): ?><div class="vt-kicker vt-in" style="--d:.05s"><?= e($h['kicker']) ?></div><?php endif; ?>
    <h1 class="vt-title"><?php if ($h['title'] !== ''): ?><span class="vt-in" style="--d:.15s"><?= e($h['title']) ?></span><?php endif; ?>
      <?php if ($h['script'] !== ''): ?> <span class="vt-script vt-in" style="--d:.45s"><?= e($h['script']) ?></span><?php endif; ?></h1>
    <?php if ($h['text'] !== ''): ?><p class="vt-lead vt-in" style="--d:.7s"><?= e($h['text']) ?></p><?php endif; ?>
    <div class="vt-divider vt-in" style="--d:.8s" aria-hidden="true"><span></span><i class="bi bi-gem"></i><span></span></div>
    <div class="vt-cta vt-in" style="--d:.95s">
      <a href="#catalogue" data-go="catalog" class="vt-btn vt-btn-gold"><?= e($h['button']) ?> <i class="bi bi-arrow-right"></i></a>
      <?php if ($whatsapp !== ''): ?><a href="https://wa.me/<?= e($whatsapp) ?>" target="_blank" rel="noopener" class="vt-btn vt-btn-ghost"><i class="bi bi-whatsapp"></i> WhatsApp</a><?php endif; ?>
    </div>
  </div>
</section>

<?php if ($vt['badges']): ?>
<section class="vt-badges" aria-label="Nos engagements"><div class="container"><div class="vt-badges-row" style="--n:<?= count($vt['badges']) ?>">
  <?php foreach ($vt['badges'] as $i => $b): ?><div class="vt-badge" data-rv style="--d:<?= $i * .12 ?>s"><i class="bi bi-<?= e($b['icon']) ?>"></i><span><?= e($b['text']) ?></span></div><?php endforeach; ?>
</div></div></section>
<?php endif; ?>

<?php if ($vt['slogan'] !== ''): ?>
<section class="vt-slogan" aria-label="Notre signature"><div class="container">
  <p class="vt-slogan-txt"><?php foreach (Addons\Boutique\ShopVitrine::sentences($vt['slogan']) as $i => $ph): ?><?= $i ? '<i class="bi bi-gem" aria-hidden="true"></i>' : '' ?><span data-rv style="--d:<?= $i * .35 ?>s"><?= e($ph) ?></span><?php endforeach; ?></p>
</div></section>
<?php endif; ?>

<?php if ($vt['collections']): ?>
<section class="vt-cols" aria-label="Collections"><div class="container">
  <div class="vt-cols-row">
    <?php foreach ($vt['collections'] as $i => $c): ?>
    <a class="vt-col" <?= $go($c['cat'] ? 'cat:' . $c['cat'] : 'catalog') ?> data-rv style="--d:<?= $i * .08 ?>s">
      <span class="vt-col-ring"><?php if ($c['img']): ?><img src="<?= e(upload_url($c['img'])) ?>" alt="" loading="lazy"><?php else: ?><i class="bi bi-stars"></i><?php endif; ?></span>
      <span class="vt-col-label"><?= e($c['label']) ?></span>
    </a>
    <?php endforeach; ?>
  </div>
</div></section>
<?php endif; ?>

<?php if ($vt['promos']): ?>
<section class="vt-promos"><div class="container"><div class="vt-promos-grid">
  <?php foreach ($vt['promos'] as $i => $p): $dark = in_array($i, [0, 3], true); ?>
  <article class="vt-promo<?= $dark ? ' dark' : '' ?><?= $p['img'] ? '' : ' noimg' ?>" data-rv style="--d:<?= ($i % 2) * .15 ?>s">
    <div class="vt-promo-txt">
      <h2><?= e($p['title']) ?></h2>
      <?php if ($p['text'] !== ''): ?><p><?= e($p['text']) ?></p><?php endif; ?>
      <?php if ($p['button'] !== ''): ?><a class="vt-btn vt-btn-gold vt-btn-sm" <?= $go($p['link']) ?>><?= e($p['button']) ?> <i class="bi bi-arrow-right"></i></a><?php endif; ?>
    </div>
    <?php if ($p['img']): ?><div class="vt-promo-img"><img src="<?= e(upload_url($p['img'])) ?>" alt="" loading="lazy"></div><?php endif; ?>
  </article>
  <?php endforeach; ?>
</div></div></section>
<?php endif; ?>

<?php if ($vt['brands']): $gi = 0; ?>
<section class="vt-brands" id="marques" aria-label="<?= e($vt['brands_title'] ?: 'Nos marques') ?>"><div class="container">
  <div class="vt-sec-title" data-rv><span><?= e($vt['brands_title'] ?: 'Nos marques') ?></span></div>
  <?php if ($vt['brands_text'] !== ''): ?><p class="vt-brands-intro" data-rv><?= e($vt['brands_text']) ?></p><?php endif; ?>
  <?php $groups = Addons\Boutique\ShopVitrine::brandGroups($vt); ?>
  <?php if (count($groups) > 1): ?><nav class="vt-brand-tabs" aria-label="Univers"><?php foreach (array_keys($groups) as $k => $g): if ($g === '') continue; ?><a href="#univers-<?= $k + 1 ?>"><?= e($g) ?></a><?php endforeach; ?></nav><?php endif; ?>
  <?php foreach ($groups as $g => $list): $gi++; ?>
  <div class="vt-brand-group" id="univers-<?= $gi ?>">
    <?php if ($g !== ''): ?><h3 class="vt-brand-gtitle" data-rv><span class="vt-brand-gnum"><?= $gi ?></span><?= e($g) ?></h3><?php endif; ?>
    <div class="vt-brand-grid">
      <?php foreach ($list as $j => $b):
        $attr = $b['link'] === 'search' ? 'href="#catalogue" data-go-search="' . e($b['name']) . '"' : $go($b['link'], 'je souhaite commander un produit ' . $b['name'] . '.'); ?>
      <article class="vt-brand" data-rv style="--d:<?= ($j % 4) * .08 ?>s">
        <a class="vt-brand-media" <?= $attr ?> aria-label="<?= e($b['name']) ?>">
          <?php if ($b['img']): ?><img src="<?= e(upload_url($b['img'])) ?>" alt="Produits <?= e($b['name']) ?>" loading="lazy"><?php else: ?><span class="vt-brand-mono" aria-hidden="true"><?= e(mb_strtoupper(mb_substr($b['name'], 0, 1))) ?></span><?php endif; ?>
        </a>
        <div class="vt-brand-body">
          <h4><a <?= $attr ?>><?= e($b['name']) ?></a></h4>
          <?php if ($b['text'] !== ''): ?><p><?= e($b['text']) ?></p><?php endif; ?>
          <?php if ($b['more'] !== ''): ?><details class="vt-brand-more"><summary>En savoir plus</summary><p><?= e($b['more']) ?></p></details><?php endif; ?>
        </div>
      </article>
      <?php endforeach; ?>
    </div>
  </div>
  <?php endforeach; ?>
</div></section>
<?php endif; ?>
