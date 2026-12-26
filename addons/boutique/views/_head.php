<?php /** En-tête commun des pages publiques de la boutique. Variables : $shopTitle, $color, $pageTitle, $pageDesc, $robots, $canonical, $ogImage, $jsonLd */ ?>
<!doctype html>
<html <?= html_attrs() ?>>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title><?= e(($pageTitle ?? '') !== '' ? $pageTitle . ' · ' . $shopTitle : $shopTitle) ?></title>
<meta name="description" content="<?= e($pageDesc ?? $tagline ?? '') ?>">
<meta name="robots" content="<?= e($robots ?? 'noindex, nofollow') ?>">
<?php if (!empty($googleVerify)): ?><meta name="google-site-verification" content="<?= e($googleVerify) ?>">
<?php endif; ?><?php if (!empty($canonical)): ?><link rel="canonical" href="<?= e($canonical) ?>">
<meta property="og:url" content="<?= e($canonical) ?>">
<?php endif; ?>
<meta name="theme-color" content="<?= e($color) ?>">
<meta property="og:type" content="<?= !empty($p['id']) ? 'product' : 'website' ?>">
<meta property="og:site_name" content="<?= e($shopTitle) ?>">
<meta property="og:title" content="<?= e(($pageTitle ?? '') !== '' ? $pageTitle : $shopTitle) ?>">
<meta property="og:description" content="<?= e($pageDesc ?? $tagline ?? '') ?>">
<?php if (!empty($ogImage)): ?><meta property="og:image" content="<?= e($ogImage) ?>">
<meta name="twitter:card" content="summary_large_image">
<?php endif; ?>
<?php if (!empty($jsonLd)): ?><script type="application/ld+json"><?= json_encode($jsonLd, JSON_HEX_TAG | JSON_HEX_AMP | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES) ?></script>
<?php endif; ?>
<?php if (!empty($logo)): ?><link rel="icon" href="<?= e($logo) ?>"><?php else: ?><link rel="icon" href="<?= e(asset('img/icons/icon-32.png')) ?>"><?php endif; ?>
<link rel="stylesheet" href="<?= e(bootstrap_css()) ?>">
<link rel="stylesheet" href="<?= e(asset('vendor/bootstrap-icons/bootstrap-icons.min.css')) ?>">
<link rel="stylesheet" href="<?= e(asset('addons/boutique/shop.css')) ?>">
</head>
<?php /* Couleur choisie dans les Réglages : posée sur <body class="shop"> lui-même (la feuille de style y fixe le bleu
   par défaut, qui l'emportait sur :root) ; reprise par les éléments Bootstrap (liens, cases cochées, focus). */ ?>
<body class="shop<?= !empty($vitrine) ? ' vt vt-' . e($vitrine['style']) : '' ?>" style="--shop:<?= e($color) ?>;<?= !empty($vitrine) ? '--vt-accent:' . e($vitrine['accent']) . ';--vt-bg:' . e($vitrine['bg']) . ';' : '' ?>--shop-rgb:<?= implode(',', array_map('hexdec', str_split(ltrim($color, '#'), 2))) ?>">
<header class="shop-header">
  <div class="container d-flex align-items-center gap-2 py-2">
    <a class="shop-brand" href="<?= e(url('/boutique')) ?>">
      <?php if (!empty($logo)): ?><img src="<?= e($logo) ?>" alt="" class="shop-logo"><?php else: ?><span class="shop-logo shop-logo-txt"><?= e(mb_strtoupper(mb_substr($shopTitle, 0, 1))) ?></span><?php endif; ?>
      <span class="shop-name"><?= e($shopTitle) ?></span>
    </a>
    <?php if (!empty($withSearch)): ?><div class="shop-search flex-grow-1 d-none d-md-block"><i class="bi bi-search"></i><input type="search" class="form-control" placeholder="Rechercher un article…" data-search aria-label="Rechercher"><button type="button" class="shop-photo-btn" data-photo-search hidden title="Rechercher par photo" aria-label="Rechercher par photo"><i class="bi bi-camera"></i></button></div><?php else: ?><div class="flex-grow-1"></div><?php endif; ?>
    <?php if (!empty($vitrine) && ($vitrine['about']['title'] !== '' || $vitrine['about']['text'] !== '')): ?><a class="vt-navlink d-none d-lg-inline<?= empty($withSearch) ? ' ms-auto' : '' ?>" href="<?= e(url('/boutique')) ?>#a-propos"><?= e($vitrine['about']['kicker'] ?: 'À propos') ?></a><?php endif; ?>
    <a class="btn shop-cart-btn<?= empty($withCart) ? ' ms-auto' : '' ?>" href="<?= e(url('/boutique/compte')) ?>" aria-label="Mon compte"><i class="bi bi-person<?= !empty($account) ? '-check' : '' ?>"></i><span class="d-none d-sm-inline ms-1"><?= !empty($account) ? e(explode(' ', $account['name'])[0]) : 'Mon compte' ?></span></a>
    <?php if (!empty($withCart)): ?><button type="button" class="btn shop-cart-btn" data-open-cart aria-label="Panier"><i class="bi bi-bag"></i><span class="d-none d-sm-inline ms-1">Panier</span><span class="shop-badge" data-cart-count hidden>0</span></button><?php endif; ?>
  </div>
  <?php if (!empty($withSearch)): ?><div class="container d-md-none pb-2"><div class="shop-search"><i class="bi bi-search"></i><input type="search" class="form-control" placeholder="Rechercher un article…" data-search aria-label="Rechercher"><button type="button" class="shop-photo-btn" data-photo-search hidden title="Rechercher par photo" aria-label="Rechercher par photo"><i class="bi bi-camera"></i></button></div></div><?php endif; ?>
</header>
<?php if (empty($open)): ?><div class="shop-closed"><i class="bi bi-moon-stars"></i> Les commandes en ligne sont momentanément suspendues. Vous pouvez consulter les articles<?= $phone !== '' ? ' ou appeler le ' . e($phone) : '' ?>.</div><?php endif; ?>
