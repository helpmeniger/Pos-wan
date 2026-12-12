<?php
/** Commandes en ligne : liste à traiter (nouvelles → validées → encaissées → livrées), actualisée automatiquement. */
?>
<div class="d-flex flex-wrap gap-2 align-items-center mb-3">
  <div class="input-group input-group-sm w-auto"><span class="input-group-text"><i class="bi bi-globe2"></i> Votre boutique</span><input class="form-control" value="<?= e($shopUrl) ?>" readonly size="34" aria-label="Adresse de la boutique"><a class="btn btn-outline-primary" href="<?= e($shopUrl) ?>" target="_blank" rel="noopener" data-no-progress><i class="bi bi-box-arrow-up-right"></i> Ouvrir</a></div>
  <span class="small text-secondary ms-auto" id="shop-live-status" aria-live="polite"><i class="bi bi-broadcast"></i> Actualisation automatique</span>
  <a class="btn btn-sm btn-outline-secondary" href="<?= e(url('/boutique-admin/clients')) ?>"><i class="bi bi-people"></i> Clients</a>
  <?php if (can('boutique.manage')): ?><a class="btn btn-sm btn-outline-secondary" href="<?= e(url('/boutique-admin/reglages')) ?>"><i class="bi bi-sliders"></i> Réglages</a><?php endif; ?>
</div>
<form class="d-flex gap-2 mb-3" method="get"><input type="hidden" name="f" value="<?= e($f) ?>"><input name="q" value="<?= e($q) ?>" class="form-control form-control-sm" placeholder="N° de commande, nom ou téléphone du client" style="max-width:360px"><button class="btn btn-sm btn-primary"><i class="bi bi-search"></i></button></form>
<div id="shop-live" data-stamp="<?= (int) $stamp ?>" data-url="<?= e(url('/boutique-admin', array_filter(['f' => $f, 'q' => $q, 'page' => $p['page'] ?? null, 'partial' => '1']))) ?>">
<?= App\Core\View::partial('boutique::_orders_live', get_defined_vars()) ?>
</div>
