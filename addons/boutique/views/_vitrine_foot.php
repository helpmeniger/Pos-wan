<?php /** Vitrine : section « À propos » (page d'accueil) puis bandeau de pied de page. Variables : $vitrine, $vtHome */ $f = $vitrine['footer']; $ab = $vitrine['about']; ?>
<?php if (!empty($vtHome) && ($ab['title'] !== '' || $ab['text'] !== '')): ?>
<section class="vt-about<?= $ab['img'] ? '' : ' noimg' ?>" id="a-propos"><div class="container"><div class="vt-about-row">
  <?php if ($ab['img']): ?><div class="vt-about-media" data-rv><img src="<?= e(upload_url($ab['img'])) ?>" alt="" loading="lazy"><span class="vt-about-frame" aria-hidden="true"></span></div><?php endif; ?>
  <div class="vt-about-txt">
    <?php if ($ab['kicker'] !== ''): ?><div class="vt-kicker" data-rv><?= e($ab['kicker']) ?></div><?php endif; ?>
    <?php if ($ab['title'] !== ''): ?><h2 class="vt-about-title" data-rv><?= e($ab['title']) ?></h2><?php endif; ?>
    <div class="vt-divider" data-rv aria-hidden="true"><span></span><i class="bi bi-gem"></i><span></span></div>
    <?php foreach (Addons\Boutique\ShopVitrine::paragraphs($ab['text']) as $par):
      $short = mb_strlen($par) <= 90 && !str_contains($par, "\n"); ?>
      <p class="<?= $short ? 'vt-about-hl' : '' ?>" data-rv><?= nl2br(e($par)) ?></p>
    <?php endforeach; ?>
    <?php if ($ab['quote'] !== ''): ?><blockquote class="vt-about-quote" data-rv><i class="bi bi-quote" aria-hidden="true"></i><span class="vt-script"><?= e($ab['quote']) ?></span></blockquote><?php endif; ?>
    <?php if ($vitrine['slogan'] !== ''): ?><p class="vt-about-slogan" data-rv><?= e($vitrine['slogan']) ?></p><?php endif; ?>
  </div>
</div></div></section>
<?php endif; ?>
<?php if ($f['script'] !== '' || $f['info'] !== '' || $f['sign'] !== ''): ?>
<section class="vt-foot"><div class="container"><div class="vt-foot-row">
  <?php if ($f['script'] !== ''): ?><div class="vt-foot-col" data-rv><i class="bi bi-gem vt-foot-gem"></i><p class="vt-script vt-foot-script"><?= e($f['script']) ?></p></div><?php endif; ?>
  <?php if ($f['info'] !== ''): ?><div class="vt-foot-col vt-foot-info" data-rv style="--d:.15s"><i class="bi bi-geo-alt"></i><div><?php if ($f['info_title'] !== ''): ?><b><?= e($f['info_title']) ?></b><br><?php endif; ?><?= nl2br(e($f['info'])) ?></div></div><?php endif; ?>
  <?php if ($f['sign'] !== ''): ?><div class="vt-foot-col" data-rv style="--d:.3s"><p class="vt-script vt-foot-sign"><?= e($f['sign']) ?></p><?php if ($f['sign_text'] !== ''): ?><p class="vt-foot-signtxt"><?= e($f['sign_text']) ?> <i class="bi bi-heart"></i></p><?php endif; ?></div><?php endif; ?>
</div></div></section>
<?php endif; ?>
