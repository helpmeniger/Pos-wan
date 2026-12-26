<?php
declare(strict_types=1);

namespace Addons\Boutique;

use App\Controllers\Controller;
use App\Core\Audit;
use App\Core\DB;
use App\Core\HttpException;
use App\Core\Request;

/** Commandes en ligne dans POS Marwa : vérification, validation, encaissement, livraison ; réglages. */
final class ShopAdminController extends Controller
{
    public function index(): void
    {
        $f = (string) Request::query('f', 'todo');
        $where = ['1=1'];
        $params = [];
        if ($f === 'todo') {
            $where[] = "o.status IN ('new','confirmed','paid')";
        } elseif (isset(ShopService::STATUSES[$f])) {
            $where[] = 'o.status = ?';
            $params[] = $f;
        }
        if (($q = trim((string) Request::query('q', ''))) !== '') {
            $like = '%' . str_replace(['%', '_'], ['\%', '\_'], $q) . '%';
            $where[] = '(o.number LIKE ? OR o.customer_name LIKE ? OR o.phone LIKE ?)';
            array_push($params, $like, $like, $like);
        }
        $p = paginate('FROM shop_orders o WHERE ' . implode(' AND ', $where), $params,
            'o.*, (SELECT COUNT(*) FROM shop_order_items i WHERE i.order_id = o.id) AS nb_lines',
            "FIELD(o.status, 'new', 'confirmed', 'paid', 'delivered', 'cancelled'), o.id DESC");
        $today = date('Y-m-d');
        $stats = ['today' => (int) DB::value('SELECT COUNT(*) FROM shop_orders WHERE DATE(created_at) = ?', [$today]),
            'sales_today' => (float) DB::value("SELECT COALESCE(SUM(total),0) FROM shop_orders WHERE status IN ('paid','delivered') AND DATE(paid_at) = ?", [$today])];
        $data = ['title' => 'Commandes en ligne', 'p' => $p, 'f' => $f, 'q' => $q, 'counts' => ShopService::counts(), 'stats' => $stats,
            'statuses' => ShopService::STATUSES, 'shopUrl' => $this->shopUrl(), 'stamp' => ShopService::stamp()];
        if (Request::query('partial') === '1') {
            // Actualisation en direct : seulement les tuiles et la liste, sans mise en page ni cache
            unset($_GET['partial']);
            \App\Core\Session::release();
            header('Cache-Control: no-store, private');
            header('X-Shop-Stamp: ' . $data['stamp']);
            view('boutique::_orders_live', $data, null);
        }
        view('boutique::admin_index', $data);
    }

    private function shopUrl(): string
    {
        $https = (($_SERVER['HTTPS'] ?? '') === 'on') || (($_SERVER['HTTP_X_FORWARDED_PROTO'] ?? '') === 'https');
        return ($https ? 'https' : 'http') . '://' . ($_SERVER['HTTP_HOST'] ?? 'localhost') . url('/boutique');
    }

    public function show(int $id): void
    {
        $o = ShopService::order($id) ?? throw new HttpException(404);
        $u = $this->user();
        view('boutique::admin_show', ['title' => 'Commande ' . $o['number'], 'o' => $o, 'check' => ShopService::check($o), 'statuses' => ShopService::STATUSES,
            'session' => \App\Services\CashService::currentSession($u), 'hasRegister' => (bool) $u['register_id'], 'methods' => payment_methods(),
            'providers' => function_exists('mobile_money_providers') ? mobile_money_providers() : []]);
    }

    public function confirm(int $id): void
    {
        $this->attempt(fn () => ShopService::confirm($id), '/boutique-admin/' . $id);
        flash('success', 'Commande validée. Préparez les articles puis encaissez.');
        redirect('/boutique-admin/' . $id);
    }

    public function pay(int $id): void
    {
        // « mobile_money|Airtel Money » : mode et opérateur choisis ensemble
        [$method, $provider] = array_pad(explode('|', Request::str('method', 'cash'), 2), 2, null);
        $r = $this->attempt(fn () => ShopService::pay($id, $method, Request::num('tendered'), Request::str('reference') ?: null, $provider ? mobile_money_provider($provider) : null), '/boutique-admin/' . $id);
        flash('success', 'Commande encaissée : vente ' . $r['number'] . ' créée, stock mis à jour.' . ($r['change'] > 0 ? ' Monnaie à rendre : ' . money($r['change']) . '.' : ''));
        redirect('/boutique-admin/' . $id);
    }

    public function deliver(int $id): void
    {
        $this->attempt(fn () => ShopService::deliver($id), '/boutique-admin/' . $id);
        flash('success', 'Commande remise au client.');
        redirect('/boutique-admin/' . $id);
    }

    public function cancel(int $id): void
    {
        $this->attempt(fn () => ShopService::cancel($id, Request::str('reason')), '/boutique-admin/' . $id);
        flash('success', 'Commande annulée : les quantités réservées sont de nouveau disponibles en ligne.');
        redirect('/boutique-admin/' . $id);
    }

    /**
     * Suivi en direct des commandes (alerte « nouvelle commande », actualisation de la liste).
     * Requête très légère, appelée toutes les quelques secondes : compatible hébergement mutualisé (o2switch),
     * sans connexion maintenue ouverte. « stamp » change à chaque nouvelle commande ou changement de statut.
     */
    public function feed(): void
    {
        \App\Core\Session::release(); // ne bloque pas les autres pages du même utilisateur
        header('Cache-Control: no-store, private');
        header('X-LiteSpeed-Cache-Control: no-cache');
        $c = ShopService::counts();
        json_response(['ok' => true, 'new' => $c['new'], 'todo' => $c['new'] + $c['confirmed'] + $c['paid'], 'counts' => $c,
            'last' => (int) DB::value("SELECT COALESCE(MAX(id),0) FROM shop_orders WHERE status = 'new'"), 'stamp' => ShopService::stamp()]);
    }

    // ------------------------------------------------------------------ réglages

    private const KEYS = ['enabled' => 'bool', 'title' => 'text', 'tagline' => 'text', 'color' => 'color', 'register_id' => 'register', 'delivery' => 'bool',
        'delivery_fee' => 'number', 'min_order' => 'number', 'stock_display' => ['badge', 'qty', 'none'], 'require_open' => 'bool', 'out_of_stock' => ['show', 'hide'], 'whatsapp' => 'text',
        'seo_index' => 'bool', 'google_verify' => 'token', 'photo_search' => 'bool'];

    /** Clients inscrits sur la boutique en ligne. */
    public function accounts(): void
    {
        $p = paginate("FROM shop_accounts a", [], "a.id, a.name, a.phone, a.email, a.address, a.created_at, a.last_login_at,
            (SELECT COUNT(*) FROM shop_orders o WHERE o.account_id = a.id) AS orders,
            (SELECT COALESCE(SUM(o.total), 0) FROM shop_orders o WHERE o.account_id = a.id AND o.status IN ('paid','delivered')) AS spent,
            (SELECT MAX(o.created_at) FROM shop_orders o WHERE o.account_id = a.id) AS last_order", 'a.id DESC', 40);
        view('boutique::admin_accounts', ['title' => 'Clients de la boutique en ligne', 'p' => $p]);
    }

    public function settings(): void
    {
        $q = trim((string) Request::query('q', ''));
        $params = [];
        $where = "p.status = 'active' AND p.sellable = 1";
        if ($q !== '') {
            $where .= ' AND (p.name LIKE ? OR p.reference LIKE ?)';
            $like = '%' . str_replace(['%', '_'], ['\%', '\_'], $q) . '%';
            array_push($params, $like, $like);
        }
        $p = paginate('FROM products p LEFT JOIN shop_products sp ON sp.product_id = p.id LEFT JOIN categories c ON c.id = p.category_id WHERE ' . $where, $params,
            'p.id, p.name, p.reference, p.image, p.sale_price, p.promo_price, p.description, p.requires_prescription, p.is_controlled, c.name AS category, COALESCE(sp.hidden,0) AS hidden, COALESCE(sp.featured,0) AS featured, sp.web_description',
            'COALESCE(sp.featured,0) DESC, p.name', 30);
        $online = (int) DB::value("SELECT COUNT(*) FROM products p LEFT JOIN shop_products sp ON sp.product_id = p.id WHERE p.status = 'active' AND p.sellable = 1 AND COALESCE(sp.hidden,0) = 0");
        view('boutique::admin_settings', ['title' => 'Boutique en ligne : réglages', 'p' => $p, 'q' => $q, 'online' => $online, 'shopUrl' => $this->shopUrl(),
            'registers' => DB::all('SELECT r.id, r.name, s.name AS store, w.name AS warehouse FROM cash_registers r JOIN stores s ON s.id = r.store_id JOIN warehouses w ON w.id = r.warehouse_id WHERE r.active = 1 ORDER BY r.id'),
            'current' => ShopService::register(), 'photo' => ShopPhoto::stats(), 'sitemap' => ShopService::absoluteUrl('/boutique/sitemap.xml'),
            'scripts' => ['vendor/qrcode/qrcode.js', 'js/qr.js', 'addons/boutique/shop-photo.js', 'addons/boutique/shop-admin.js']]);
    }

    public function settingsSave(): void
    {
        foreach (self::KEYS as $k => $type) {
            $v = Request::str($k);
            if ($type === 'bool') {
                $v = Request::input($k) === '1' ? '1' : '0';
            } elseif ($type === 'number') {
                $v = (string) max(0, round((float) str_replace([' ', ','], ['', '.'], $v), 2));
            } elseif ($type === 'color') {
                $v = preg_match('/^#[0-9a-f]{6}$/i', $v) ? strtolower($v) : '#0d6efd';
            } elseif ($type === 'token') {
                // Code de vérification Google Search Console : seul le code (ou la balise <meta> complète collée) est gardé
                $v = preg_match('/content="([^"]+)"/', $v, $m) ? $m[1] : $v;
                $v = mb_substr(preg_replace('/[^A-Za-z0-9_\-]/', '', $v), 0, 100);
            } elseif ($type === 'register') {
                $v = DB::value('SELECT id FROM cash_registers WHERE id = ? AND active = 1', [(int) $v]) ? (string) (int) $v : '';
            } elseif (is_array($type)) {
                $v = in_array($v, $type, true) ? $v : $type[0];
            } else {
                $v = mb_substr($v, 0, 200);
            }
            setting_set('shop_' . $k, $v);
        }
        Audit::log('shop.settings');
        flash('success', 'Réglages de la boutique en ligne enregistrés.');
        redirect('/boutique-admin/reglages');
    }

    // ------------------------------------------------------------------ vitrine (page d'accueil de la boutique)

    public function vitrine(): void
    {
        $cats = DB::all('SELECT id, name, parent_id FROM categories WHERE active = 1 ORDER BY sort_order, name');
        view('boutique::admin_vitrine', ['title' => 'Boutique en ligne : vitrine', 'v' => ShopVitrine::get(), 'cats' => $cats, 'shopUrl' => $this->shopUrl(),
            'color' => ShopService::setting('color', '#0d6efd'), 'scripts' => ['addons/boutique/shop-admin.js']]);
    }

    public function vitrineSave(): void
    {
        $errors = [];
        $old = ShopVitrine::get();
        // Image d'un bloc : nouveau fichier, sinon adresse web, sinon image actuelle (ou retirée)
        $pick = function (string $key, ?string $current, int $dim, string $label) use (&$errors): ?string {
            if (Request::input($key . '_del') === '1') {
                return null;
            }
            try {
                $f = $_FILES[$key] ?? null;
                if (is_array($f) && ($f['error'] ?? UPLOAD_ERR_NO_FILE) !== UPLOAD_ERR_NO_FILE) {
                    return ShopVitrine::upload($f, $dim);
                }
                $url = trim(Request::str($key . '_url'));
                if ($url !== '') {
                    return ShopVitrine::fromUrl($url, $dim);
                }
            } catch (\App\Core\BusinessException $e) {
                $errors[] = $label . ' : ' . $e->getMessage();
            }
            return $current;
        };
        $in = ['on' => Request::input('on') === '1', 'style' => Request::str('style'), 'accent' => Request::str('accent'), 'bg' => Request::str('bg'),
            'hero' => (array) Request::input('hero', []), 'footer' => (array) Request::input('footer', []),
            'badges' => array_values((array) Request::input('badges', [])), 'collections' => [], 'promos' => [], 'brands' => [],
            'slogan' => Request::str('slogan'), 'brands_title' => Request::str('brands_title'), 'brands_text' => Request::str('brands_text'),
            'about' => (array) Request::input('about', [])];
        $in['about']['img'] = $pick('about_img', $old['about']['img'], 1200, 'Photo « À propos »');
        $in['hero']['img'] = $pick('hero_img', $old['hero']['img'], 1600, 'Photo du bandeau');
        foreach (array_slice(array_values((array) Request::input('collections', [])), 0, ShopVitrine::MAX_COLLECTIONS) as $i => $c) {
            $c = (array) $c;
            $c['img'] = $pick('col_img_' . $i, $old['collections'][$i]['img'] ?? null, 600, 'Collection ' . ($i + 1));
            $in['collections'][] = $c;
        }
        foreach (array_slice(array_values((array) Request::input('promos', [])), 0, ShopVitrine::MAX_PROMOS) as $i => $c) {
            $c = (array) $c;
            $c['img'] = $pick('promo_img_' . $i, $old['promos'][$i]['img'] ?? null, 1000, 'Bloc ' . ($i + 1));
            $in['promos'][] = $c;
        }
        foreach (array_slice(array_values((array) Request::input('brands', [])), 0, ShopVitrine::MAX_BRANDS) as $i => $c) {
            $c = (array) $c;
            $c['img'] = $pick('brand_img_' . $i, $old['brands'][$i]['img'] ?? null, 800, 'Marque ' . trim((string) ($c['name'] ?? ($i + 1))));
            $in['brands'][] = $c;
        }
        ShopVitrine::save($in);
        Audit::log('shop.vitrine');
        if ($errors) {
            flash('warning', 'Vitrine enregistrée, mais certaines images n\'ont pas pu être ajoutées : ' . implode(' · ', $errors));
        } else {
            flash('success', 'Vitrine enregistrée.');
        }
        redirect('/boutique-admin/vitrine');
    }

    public function vitrineExport(): void
    {
        $file = ShopVitrine::export();
        Audit::log('shop.vitrine_export');
        header('Content-Type: application/zip');
        header('Content-Disposition: attachment; filename="vitrine-boutique-' . date('Y-m-d') . '.zip"');
        header('Content-Length: ' . filesize($file));
        readfile($file);
        @unlink($file);
        exit;
    }

    public function vitrineImport(): void
    {
        $f = $_FILES['modele'] ?? null;
        try {
            if (!is_array($f) || ($f['error'] ?? UPLOAD_ERR_NO_FILE) !== UPLOAD_ERR_OK) {
                throw new \App\Core\BusinessException('Choisissez le fichier .zip du modèle de vitrine.');
            }
            if ($f['size'] > 40 * 1048576 || strtolower(pathinfo((string) $f['name'], PATHINFO_EXTENSION)) !== 'zip') {
                throw new \App\Core\BusinessException('Le modèle doit être un fichier .zip de moins de 40 Mo.');
            }
            $n = ShopVitrine::import($f['tmp_name']);
        } catch (\App\Core\BusinessException $e) {
            flash('danger', $e->getMessage());
            redirect('/boutique-admin/vitrine');
        }
        Audit::log('shop.vitrine_import', null, null, ['images' => $n]);
        flash('success', 'Modèle de vitrine importé (' . $n . ' image(s)). Vérifiez les collections reliées à vos catégories, puis activez la vitrine.');
        redirect('/boutique-admin/vitrine');
    }

    // ------------------------------------------------------------------ recherche par photo : apprentissage

    /** Articles en ligne dont la photo reste à apprendre (le navigateur du gérant calcule les empreintes). */
    public function photoPending(): void
    {
        header('Cache-Control: no-store');
        json_response(['ok' => true, 'items' => ShopPhoto::pending(), 'engine' => url('/boutique/photo/moteur/')]);
    }

    public function photoLearn(): void
    {
        try {
            $n = ShopPhoto::learn((array) (Request::json()['items'] ?? []));
        } catch (\App\Core\BusinessException $e) {
            json_response(['ok' => false, 'error' => $e->getMessage()], 422);
        }
        json_response(['ok' => true, 'learned' => $n, 'stats' => ShopPhoto::stats()]);
    }

    public function photoForget(): void
    {
        ShopPhoto::forget();
        Audit::log('shop.photo_forget');
        flash('success', 'Empreintes effacées : les photos des articles vont être réapprises.');
        redirect('/boutique-admin/reglages', ['apprendre' => 1]);
    }

    /** Article : visible en ligne, à la une, texte en ligne. */
    public function product(int $id): void
    {
        if (!DB::value('SELECT 1 FROM products WHERE id = ?', [$id])) {
            throw new HttpException(404);
        }
        $row = ['hidden' => Request::input('online') === '1' ? 0 : 1, 'featured' => Request::input('featured') === '1' ? 1 : 0,
            'web_description' => trim(mb_substr(Request::str('web_description'), 0, 2000)) ?: null];
        DB::run('INSERT INTO shop_products (product_id, hidden, featured, web_description) VALUES (?, ?, ?, ?) ON DUPLICATE KEY UPDATE hidden = VALUES(hidden), featured = VALUES(featured), web_description = VALUES(web_description)',
            [$id, $row['hidden'], $row['featured'], $row['web_description']]);
        Audit::log('shop.product', 'product', $id, $row);
        if (Request::wantsJson()) {
            json_response(['ok' => true, 'description' => $row['web_description']]);
        }
        flash('success', 'Article mis à jour.');
        redirect('/boutique-admin/reglages', array_filter(['q' => Request::str('q'), 'page' => Request::str('page')]));
    }
}
