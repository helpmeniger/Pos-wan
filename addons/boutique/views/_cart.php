<?php /** Panier (tiroir) et bouton flottant : page d'accueil et page d'un article. */ ?>
<!-- Panier -->
<div class="offcanvas offcanvas-end shop-drawer" tabindex="-1" id="shopCart" aria-labelledby="shopCartTitle">
  <div class="offcanvas-header"><h5 class="offcanvas-title fw-bold" id="shopCartTitle"><i class="bi bi-bag"></i> Mon panier</h5><button type="button" class="btn-close" data-bs-dismiss="offcanvas" aria-label="Fermer"></button></div>
  <div class="offcanvas-body d-flex flex-column">
    <div class="flex-grow-1" data-cart-lines></div>
    <div class="shop-cart-total border-top pt-3">
      <div class="d-flex justify-content-between fs-5 fw-bold"><span>Total articles</span><span data-cart-total>0</span></div>
      <div class="small text-secondary mb-2" data-cart-hint></div>
      <a class="btn btn-shop btn-lg w-100" href="<?= e(url('/boutique/panier')) ?>" data-checkout><i class="bi bi-lock"></i> Commander</a>
    </div>
  </div>
</div>
<button type="button" class="shop-fab d-md-none" data-open-cart aria-label="Panier"><i class="bi bi-bag"></i><span class="shop-badge" data-cart-count hidden>0</span><span class="shop-fab-total" data-cart-total-fab></span></button>
<div class="shop-toast" data-toast role="status" aria-live="polite"></div>
