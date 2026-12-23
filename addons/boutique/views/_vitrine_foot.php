<?php /** Vitrine : bandeau de pied de page (phrase dorée, information de livraison, signature). Variable : $vitrine */ $f = $vitrine['footer']; ?>
<?php if ($f['script'] !== '' || $f['info'] !== '' || $f['sign'] !== ''): ?>
<section class="vt-foot"><div class="container"><div class="vt-foot-row">
  <?php if ($f['script'] !== ''): ?><div class="vt-foot-col" data-rv><i class="bi bi-gem vt-foot-gem"></i><p class="vt-script vt-foot-script"><?= e($f['script']) ?></p></div><?php endif; ?>
  <?php if ($f['info'] !== ''): ?><div class="vt-foot-col vt-foot-info" data-rv style="--d:.15s"><i class="bi bi-geo-alt"></i><div><?php if ($f['info_title'] !== ''): ?><b><?= e($f['info_title']) ?></b><br><?php endif; ?><?= nl2br(e($f['info'])) ?></div></div><?php endif; ?>
  <?php if ($f['sign'] !== ''): ?><div class="vt-foot-col" data-rv style="--d:.3s"><p class="vt-script vt-foot-sign"><?= e($f['sign']) ?></p><?php if ($f['sign_text'] !== ''): ?><p class="vt-foot-signtxt"><?= e($f['sign_text']) ?> <i class="bi bi-heart"></i></p><?php endif; ?></div><?php endif; ?>
</div></div></section>
<?php endif; ?>
