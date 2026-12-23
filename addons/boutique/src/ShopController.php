<?php
declare(strict_types=1);

namespace Addons\Boutique;

use App\Controllers\Controller;
use App\Core\BusinessException;
use App\Core\HttpException;
use App\Core\Request;

/** Pages publiques de la boutique en ligne (aucune connexion requise). */
final class ShopController extends Controller
{
    private function shared(): array
    {
        return ['shopTitle' => ShopService::title(), 'tagline' => ShopService::setting('tagline'), 'color' => self::color(),
            'logo' => upload_url(setting('company_logo')), 'phone' => (string) (setting('company_phone') ?? ''), 'whatsapp' => preg_replace('/[^\d]/', '', ShopService::setting('whatsapp')),
            'address' => (string) (setting('company_address') ?? ''), 'open' => ShopService::isOpen(), 'account' => ShopAccount::current(),
            // Référencement : pages privées (panier, compte, reçu) jamais indexées ; boutique entière masquée si le réglage est coupé
            'robots' => 'noindex, nofollow', 'canonical' => null, 'googleVerify' => preg_replace('/[^A-Za-z0-9_\-]/', '', ShopService::setting('google_verify')),
            'ogImage' => null, 'jsonLd' => null, 'vitrine' => ShopVitrine::active() ? ShopVitrine::get() : null];
    }

    private function seo(array $extra): array
    {
        return ['robots' => ShopService::indexable() ? 'index, follow, max-image-preview:large' : 'noindex, nofollow'] + $extra;
    }

    /** Données structurées « Magasin » (schema.org) : nom, adresse, téléphone, logo — lues par Google. */
    private function storeLd(array $sh): array
    {
        $ld = ['@context' => 'https://schema.org', '@type' => 'Store', 'name' => $sh['shopTitle'], 'url' => ShopService::absoluteUrl('/boutique')];
        if ($sh['tagline'] !== '') {
            $ld['description'] = $sh['tagline'];
        }
        if ($sh['phone'] !== '') {
            $ld['telephone'] = $sh['phone'];
        }
        if ($sh['address'] !== '') {
            $ld['address'] = ['@type' => 'PostalAddress', 'streetAddress' => $sh['address']];
        }
        if (!empty($sh['logo'])) {
            $ld['logo'] = $ld['image'] = $this->abs($sh['logo']);
        }
        return $ld;
    }

    /** Adresse complète d'un fichier déjà préfixé (photo, logo). */
    private function abs(string $path): string
    {
        $base = ShopService::absoluteUrl('/');
        return preg_replace('#^(https?://[^/]+).*$#', '$1', $base) . $path;
    }

    private static function color(): string
    {
        $c = ShopService::setting('color', '#0d6efd');
        return preg_match('/^#[0-9a-f]{6}$/i', $c) ? $c : '#0d6efd';
    }

    private function guard(): void
    {
        if (!ShopService::enabled()) {
            http_response_code(503);
            view('boutique::closed', $this->shared(), null);
        }
    }

    public function index(): void
    {
        $this->guard();
        header('Cache-Control: no-store');
        $catalog = ShopService::catalog();
        $sh = $this->shared();
        $img = array_values(array_filter(array_column($catalog, 'img')))[0] ?? ($sh['logo'] ?: null);
        view('boutique::shop', $this->seo(['canonical' => ShopService::absoluteUrl('/boutique'), 'ogImage' => $img ? $this->abs($img) : null, 'jsonLd' => $this->storeLd($sh)]) + $sh
            + ['catalog' => $catalog, 'categories' => ShopService::categories($catalog), 'config' => $this->config()], null);
    }

    /** Page d'un article : adresse propre à partager, lisible par Google (titre, photo, prix, disponibilité). */
    public function product(int $id): void
    {
        $this->guard();
        $p = ShopService::product($id) ?? throw new HttpException(404);
        header('Cache-Control: no-store');
        $sh = $this->shared();
        $cur = currency();
        $url = ShopService::absoluteUrl('/boutique/article/' . $id);
        $ld = ['@context' => 'https://schema.org', '@type' => 'Product', 'name' => $p['name'], 'url' => $url, 'sku' => (string) $id,
            'offers' => ['@type' => 'Offer', 'url' => $url, 'price' => number_format((float) $p['price'], $cur['decimals'], '.', ''), 'priceCurrency' => $cur['code'],
                'availability' => 'https://schema.org/' . ($p['avail'] !== null && $p['avail'] <= 0 ? 'OutOfStock' : 'InStock'),
                'seller' => ['@type' => 'Organization', 'name' => $sh['shopTitle']]]];
        if ($p['desc'] !== '') {
            $ld['description'] = mb_substr($p['desc'], 0, 5000);
        }
        if ($p['img']) {
            $ld['image'] = $this->abs($p['img']);
        }
        $similar = array_slice(array_values(array_filter(ShopService::catalog(), fn ($x) => $x['id'] !== $p['id'] && $p['root'] !== null && $x['root'] === $p['root'])), 0, 8);
        view('boutique::product', $this->seo(['canonical' => $url, 'ogImage' => $p['img'] ? $this->abs($p['img']) : null, 'jsonLd' => $ld]) + $sh
            + ['p' => $p, 'similar' => $similar, 'pageTitle' => $p['name'], 'pageDesc' => mb_substr($p['desc'] !== '' ? $p['desc'] : $p['name'] . ' — ' . money($p['price']) . ' · ' . $sh['shopTitle'], 0, 160),
                'config' => $this->config()], null);
    }

    /** Plan du site pour les moteurs de recherche (boutique + chaque article en ligne). */
    public function sitemap(): void
    {
        if (!ShopService::indexable()) {
            throw new HttpException(404);
        }
        header('Content-Type: application/xml; charset=utf-8');
        header('Cache-Control: public, max-age=3600');
        $dates = [];
        foreach (\App\Core\DB::all('SELECT id, COALESCE(updated_at, created_at) d FROM products') as $r) {
            $dates[(int) $r['id']] = substr((string) $r['d'], 0, 10);
        }
        $x = '<?xml version="1.0" encoding="UTF-8"?>' . "\n" . '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">' . "\n";
        $x .= '  <url><loc>' . e(ShopService::absoluteUrl('/boutique')) . '</loc><changefreq>daily</changefreq><priority>1.0</priority></url>' . "\n";
        foreach (ShopService::catalog() as $p) {
            $x .= '  <url><loc>' . e(ShopService::absoluteUrl('/boutique/article/' . $p['id'])) . '</loc>'
                . (!empty($dates[$p['id']]) ? '<lastmod>' . e($dates[$p['id']]) . '</lastmod>' : '')
                . ($p['img'] ? '<image:image><image:loc>' . e($this->abs($p['img'])) . '</image:loc></image:image>' : '') . '</url>' . "\n";
        }
        echo $x . '</urlset>' . "\n";
        exit;
    }

    /** robots.txt : seule la boutique est ouverte aux moteurs de recherche (jamais la caisse ni la gestion). */
    public function robots(): void
    {
        header('Content-Type: text/plain; charset=utf-8');
        header('Cache-Control: public, max-age=3600');
        $p = base_path_prefix();
        $txt = "User-agent: *\n";
        if (ShopService::indexable()) {
            $txt .= "Allow: $p/boutique\nDisallow: $p/boutique/panier\nDisallow: $p/boutique/compte\nDisallow: $p/boutique/commande\nDisallow: $p/boutique/stock\nDisallow: $p/boutique/photo\nDisallow: /\n\nSitemap: "
                . ShopService::absoluteUrl('/boutique/sitemap.xml') . "\n";
        } else {
            $txt .= "Disallow: /\n";
        }
        echo $txt;
        exit;
    }

    // ------------------------------------------------------------------ recherche par photo

    /** Empreintes des articles en ligne (la photo du client est comparée dans son navigateur). */
    public function photoIndex(): void
    {
        if (!ShopService::enabled() || !ShopPhoto::enabled()) {
            json_response(['ok' => false, 'error' => 'Recherche par photo indisponible.'], 404);
        }
        $v = ShopPhoto::version();
        header('Cache-Control: no-cache');
        header('ETag: "' . $v . '"');
        if (trim((string) ($_SERVER['HTTP_IF_NONE_MATCH'] ?? ''), '" ') === $v) {
            http_response_code(304);
            exit;
        }
        json_response(['ok' => true, 'version' => $v, 'model' => ShopPhoto::MODEL, 'refs' => ShopPhoto::index()]);
    }

    /** Fichiers du moteur de reconnaissance (liste fermée), mis en cache par le navigateur. */
    public function engine(): void
    {
        $rel = preg_replace('#^.*/boutique/photo/moteur/#', '', (string) parse_url((string) ($_SERVER['REQUEST_URI'] ?? ''), PHP_URL_PATH));
        $file = ShopPhoto::engineFiles()[$rel] ?? throw new HttpException(404);
        $etag = '"' . substr(sha1($rel . filesize($file) . filemtime($file)), 0, 16) . '"';
        header('Cache-Control: public, max-age=2592000');
        header('ETag: ' . $etag);
        if (trim((string) ($_SERVER['HTTP_IF_NONE_MATCH'] ?? '')) === $etag) {
            http_response_code(304);
            exit;
        }
        header('Content-Type: ' . (str_ends_with($rel, '.js') ? 'text/javascript' : (str_ends_with($rel, '.txt') ? 'application/json' : 'application/octet-stream')));
        header('Content-Length: ' . filesize($file));
        readfile($file);
        exit;
    }

    public function checkout(): void
    {
        $this->guard();
        header('Cache-Control: no-store');
        view('boutique::checkout', $this->shared() + ['config' => $this->config()], null);
    }

    private function config(): array
    {
        $c = currency();
        return ['base' => base_path_prefix(), 'csrf' => csrf_token(), 'currency' => $c, 'stock' => ShopService::setting('stock_display', 'badge'),
            'delivery' => ShopService::setting('delivery', '1') === '1', 'fee' => (float) ShopService::setting('delivery_fee', '0'),
            'min' => (float) ShopService::setting('min_order', '0'), 'open' => ShopService::isOpen(),
            'photo' => ShopPhoto::enabled() ? ['index' => url('/boutique/photo/index'), 'engine' => url('/boutique/photo/moteur/'), 'script' => asset('addons/boutique/shop-photo.js')] : null,
            'account' => ($a = ShopAccount::current()) ? ['name' => $a['name'], 'phone' => $a['phone'], 'email' => (string) $a['email'], 'address' => (string) $a['address']] : null];
    }

    /** Disponibilités et prix à jour des articles du panier. */
    public function stock(): void
    {
        header('Cache-Control: no-store');
        $ids = array_map('intval', explode(',', (string) Request::query('ids', '')));
        json_response(['ok' => true, 'open' => ShopService::isOpen(), 'items' => ShopService::stockFor($ids)]);
    }

    public function order(): void
    {
        try {
            $r = ShopService::placeOrder(Request::json());
        } catch (BusinessException $e) {
            json_response(['ok' => false, 'error' => $e->getMessage()], 422);
        }
        json_response(['ok' => true, 'number' => $r['number'], 'total' => $r['total'], 'url' => url('/boutique/commande/' . $r['id'], ['t' => $r['token']])]);
    }

    // ------------------------------------------------------------------ compte client

    private function msg(string $type, string $text): void
    {
        \App\Core\Session::set('shop_msg', [$type, $text]);
    }

    private function accountAction(callable $fn, string $ok): never
    {
        try {
            $fn();
            $this->msg('success', $ok);
        } catch (BusinessException $e) {
            $this->msg('danger', $e->getMessage());
        }
        redirect('/boutique/compte');
    }

    public function account(): void
    {
        $this->guard();
        header('Cache-Control: no-store');
        $a = ShopAccount::current();
        $msg = \App\Core\Session::get('shop_msg');
        \App\Core\Session::forget('shop_msg');
        view('boutique::account', $this->shared() + ['msg' => $msg, 'orders' => $a ? ShopAccount::orders((int) $a['id']) : [], 'stats' => $a ? ShopAccount::stats((int) $a['id']) : null,
            'statuses' => ShopService::STATUSES], null);
    }

    public function accountRegister(): void
    {
        $this->accountAction(function () {
            $id = ShopAccount::register($_POST);
            ShopAccount::claim($id, (string) Request::input('orders', ''));
        }, 'Votre compte est créé. Vos commandes passées sur cet appareil et les prochaines apparaissent ici.');
    }

    public function accountLogin(): void
    {
        $this->accountAction(function () {
            ShopAccount::login(Request::str('phone'), (string) Request::input('password', ''));
            ShopAccount::claim((int) ShopAccount::current()['id'], (string) Request::input('orders', ''));
        }, 'Bienvenue !');
    }

    /** Client connecté : rattache les commandes passées sur cet appareil (lien secret + même téléphone). */
    public function accountClaim(): void
    {
        $a = ShopAccount::current();
        if (!$a) {
            json_response(['ok' => false], 401);
        }
        json_response(['ok' => true, 'claimed' => ShopAccount::claim((int) $a['id'], Request::json()['orders'] ?? [])]);
    }

    public function accountLogout(): void
    {
        ShopAccount::logout();
        redirect('/boutique');
    }

    public function accountUpdate(): void
    {
        $a = ShopAccount::current();
        if (!$a) {
            redirect('/boutique/compte');
        }
        $this->accountAction(fn () => ShopAccount::update((int) $a['id'], $_POST), 'Vos informations sont enregistrées.');
    }

    public function accountDelete(): void
    {
        $a = ShopAccount::current();
        if (!$a) {
            redirect('/boutique/compte');
        }
        $this->accountAction(fn () => ShopAccount::delete((int) $a['id'], (string) Request::input('password', '')), 'Votre compte a été supprimé.');
    }

    /** Reçu de commande et suivi (lien secret envoyé au client). */
    public function receipt(int $id): void
    {
        $o = ShopService::forCustomer($id, (string) Request::query('t', ''));
        if (!$o) {
            throw new HttpException(404);
        }
        header('Cache-Control: no-store');
        header('Referrer-Policy: no-referrer');
        $https = (($_SERVER['HTTPS'] ?? '') === 'on') || (($_SERVER['HTTP_X_FORWARDED_PROTO'] ?? '') === 'https');
        $self = ($https ? 'https' : 'http') . '://' . ($_SERVER['HTTP_HOST'] ?? 'localhost') . url('/boutique/commande/' . $id, ['t' => $o['token']]);
        view('boutique::receipt', $this->shared() + ['o' => $o, 'self' => $self, 'statuses' => ShopService::STATUSES,
            'scripts' => ['vendor/qrcode/qrcode.js', 'js/qr.js']], null);
    }
}
