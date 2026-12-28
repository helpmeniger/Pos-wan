<?php
declare(strict_types=1);

namespace App\Controllers;

use App\Core\Audit;
use App\Core\DB;
use App\Core\Request;
use App\Core\Upload;
use App\Services\Catalog;
use App\Services\InstallService;

final class SettingsController extends Controller
{
    /** Paramètres modifiables : clé => [libellé, type, options] */
    private const FIELDS = [
        'company_name' => ['Nom commercial', 'text'],
        'company_address' => ['Adresse', 'text'],
        'company_phone' => ['Téléphone', 'text'],
        'company_email' => ['E-mail', 'text'],
        'company_nif' => ['NIF', 'text'],
        'company_rccm' => ['RCCM', 'text'],
        'ticket_footer' => ['Pied de ticket', 'textarea'],
        'invoice_footer' => ['Pied de facture (mentions légales)', 'textarea'],
        'ticket_width' => ['Largeur du ticket', 'select', ['80' => '80 mm', '58' => '58 mm']],
        'ticket_template' => ['Modèle du ticket de caisse', 'select', ['1' => '1 — Classique', '2' => '2 — Compact', '3' => '3 — Moderne']],
        'invoice_template' => ['Modèle de facture / devis A4', 'select', ['1' => '1 — Classique', '2' => '2 — Moderne (bandeau couleur)', '3' => '3 — Épuré']],
        'ticket_font_size' => ['Ticket : taille du texte', 'select', ['11' => 'Petite (économe en papier)', '12' => 'Normale', '14' => 'Grande', '16' => 'Très grande']],
        'ticket_font' => ['Ticket : police', 'select', ['mono' => 'Machine à écrire (Courier)', 'sans' => 'Arial (plus nette sur imprimante thermique)']],
        'ticket_title_size' => ['Ticket : taille du titre principal (nom de l\'entreprise)', 'select', ['1.35' => 'Normale', '1.7' => 'Grande', '2.1' => 'Très grande']],
        'ticket_total_size' => ['Ticket : taille du total à payer', 'select', ['1.35' => 'Normale', '1.7' => 'Grande', '2.1' => 'Très grande']],
        'ticket_title_bold' => ['Ticket : titre principal en gras', 'bool'],
        'ticket_subtitle_bold' => ['Ticket : sous-titres en gras (n° du ticket, date, caissier, rubriques)', 'bool'],
        'ticket_items_bold' => ['Ticket : nom des articles en gras', 'bool'],
        'ticket_dark' => ['Ticket : impression foncée (tout le texte en gras, pour une imprimante pâle)', 'bool'],
        'receipt_qr' => ['QR code de vérification en bas des tickets et factures', 'bool'],
        'pos_quick_validate' => ['Caisse : « Valider » encaisse directement en espèces (fenêtre de paiement via le bouton Espèces)', 'bool'],
        'quote_validity_days' => ['Validité des devis (jours)', 'number'],
        'default_locale' => ['Langue par défaut', 'select', 'LANG'],
        'menu_style' => ['Présentation du menu de gestion', 'select', ['liste' => 'Liste (menu latéral)', 'tuiles' => 'Tuiles (écran « Menu de gestion » en icônes)']],
        'menu_position' => ['Position du menu de gestion (liste)', 'select', ['right' => 'À droite', 'left' => 'À gauche']],
        'support_contact' => ['Assistance affichée sur l\'écran de connexion (téléphones séparés par /)', 'text'],
        'pos_auto_print' => ['Impression automatique du ticket après vente (édition Bureau : directement sur l\'imprimante par défaut de Windows, sans fenêtre d\'impression ; sur un autre poste, sans fenêtre seulement avec une imprimante de caisse déclarée dans Imprimantes)', 'bool'],
        'restaurant_kitchen' => ['Restaurant : envoyer les commandes en cuisine (bons par poste, écran cuisine/bar, impression). Décoché : les commandes sont servies directement, sans bon cuisine', 'bool'],
        'restaurant_print_kitchen' => ['Restaurant : impression automatique des bons cuisine (navigateur)', 'bool'],
        'restaurant_default_station' => ['Restaurant : poste par défaut des catégories sans poste (« aucun » = servi sans ticket)', 'text'],
        'restaurant_send_on_pay' => ['Restaurant : envoyer en cuisine les articles non envoyés au moment de l\'encaissement', 'bool'],
        'max_discount_percent' => ['Seuil de remise sans autorisation (%)', 'number'],
        'default_tax_rate' => ['Taux de taxe par défaut des nouveaux articles (%)', 'number'],
        'allow_negative_stock' => ['Autoriser la vente en stock négatif (déconseillé)', 'bool'],
        'require_cash_session' => ['Exiger une caisse ouverte pour vendre', 'bool'],
        'cash_ask_opening' => ['Caisse : demander le fond de caisse à l\'ouverture (décoché : la caisse s\'ouvre directement avec un fond de 0)', 'bool'],
        'cash_auto_close' => ['Caisse : clôture automatique chaque jour à 23h59 si le caissier ne l\'a pas clôturée (espèces non comptées, à vérifier le lendemain)', 'bool'],
        'cancel_max_hours' => ['Délai maximal d\'annulation d\'une vente (heures)', 'number'],
        'return_max_days' => ['Délai maximal de retour (jours)', 'number'],
        'credit_default_days' => ['Échéance par défaut des crédits clients (jours)', 'number'],
        'expiry_alert_days' => ['Alerte de péremption (jours avant)', 'number'],
        'loyalty_amount_per_point' => ['Fidélité : 1 point par tranche de (F)', 'number'],
        'pin_login_enabled' => ['Connexion rapide par code PIN', 'bool'],
        'rfid_enabled' => ['Connexion par badge RFID (lecteur USB clavier requis)', 'bool'],
        'backup_keep' => ['Nombre de sauvegardes conservées', 'number'],
    ];

    public function index(): void
    {
        $shortcuts = json_decode((string) setting('pos_shortcuts', ''), true) ?: PosController::defaultShortcuts();
        view('settings/index', ['title' => 'Paramètres', 'fields' => self::FIELDS, 'types' => Catalog::BUSINESS_TYPES, 'features' => Catalog::FEATURES, 'shortcuts' => $shortcuts,
            'methods' => ['cash' => 'Espèces', 'card' => 'Carte bancaire', 'mobile_money' => 'Mobile money (Airtel Money, Moov Money, Zamani Cash…)', 'transfer' => 'Virement', 'cheque' => 'Chèque']]);
    }

    public function update(): void
    {
        $changes = [];
        foreach (self::FIELDS as $key => [$label, $type]) {
            $opts = self::FIELDS[$key][2] ?? null;
            if ($opts === 'LANG') {
                $opts = array_map(fn($l) => $l[0], \App\Core\Lang::LANGUAGES);
            }
            if ($type === 'bool') {
                $val = Request::input($key) === '1' ? '1' : '0';
            } else {
                $val = Request::str($key);
                if ($type === 'number') {
                    if ($val === '' || !is_numeric(str_replace(',', '.', $val)) || (float) str_replace(',', '.', $val) < 0) {
                        $this->fail("« $label » doit être un nombre positif.", '/settings');
                    }
                    $val = (string) (float) str_replace(',', '.', $val);
                } elseif ($type === 'select' && !isset($opts[$val])) {
                    continue;
                }
                $val = mb_substr($val, 0, 1000);
            }
            if (setting($key) !== $val) {
                $changes[$key] = $val;
                setting_set($key, $val);
            }
        }
        $st = mb_strtolower(trim((string) setting('restaurant_default_station', 'cuisine')));
        if (!preg_match('/^[a-z0-9_-]{1,30}$/', $st)) {
            $st = 'cuisine';
        }
        setting_set('restaurant_default_station', $st);
        if ((float) setting('max_discount_percent') > 100) {
            setting_set('max_discount_percent', '100');
        }
        $methods = array_values(array_intersect(['cash', 'card', 'mobile_money', 'transfer', 'cheque'], (array) Request::input('payment_methods', [])));
        setting_set('payment_methods', implode(',', $methods ?: ['cash']));
        // Raccourcis clavier de la caisse (touches F1-F12 ou lettre)
        $sc = [];
        foreach (array_keys(PosController::defaultShortcuts()) as $k) {
            $v = Request::str('sc_' . $k);
            if (preg_match('/^(F([1-9]|1[0-2])|[A-Za-z])$/', $v)) {
                $sc[$k] = $v;
            }
        }
        if ($sc) {
            setting_set('pos_shortcuts', json_encode($sc + PosController::defaultShortcuts()));
        }
        Audit::log('settings.update', null, null, $changes ?: null);
        flash('success', 'Paramètres enregistrés.');
        if (isset($changes['pos_auto_print']) && ($b = \App\Services\Bureau::impression($changes['pos_auto_print'] === '1'))) {
            if ($b['rouvrir']) {
                flash('warning', $changes['pos_auto_print'] === '1'
                    ? 'Impression sans fenêtre : fermez la fenêtre de POS Marwa puis rouvrez-la (icône du bureau) pour que les tickets partent directement sur l\'imprimante par défaut de Windows.'
                    : 'Fermez la fenêtre de POS Marwa puis rouvrez-la : la boîte d\'impression s\'affichera de nouveau avant chaque ticket.');
            }
        }
        redirect('/settings');
    }

    /** Devise : valeurs standard du catalogue ou personnalisées. */
    public function currency(): void
    {
        $code = Request::str('currency_code');
        if (!isset(Catalog::CURRENCIES[$code])) {
            $this->fail('Devise inconnue.', '/settings');
        }
        [$name, $symbol, $dec, $pos] = Catalog::CURRENCIES[$code];
        if (Request::input('custom') === '1') {
            $symbol = mb_substr(Request::str('currency_symbol') ?: $symbol, 0, 10);
            $name = mb_substr(Request::str('currency_name') ?: $name, 0, 50);
            $dec = max(0, min(3, Request::int('currency_decimals', $dec)));
            $pos = Request::str('currency_position') === 'before' ? 'before' : 'after';
        }
        foreach (['currency_code' => $code, 'currency_symbol' => $symbol, 'currency_name' => $name, 'currency_decimals' => (string) $dec, 'currency_position' => $pos] as $k => $v) {
            setting_set($k, (string) $v);
        }
        Audit::log('settings.currency', null, null, ['code' => $code, 'symbol' => $symbol]);
        flash('success', 'Devise enregistrée. Les montants déjà enregistrés ne sont pas convertis.');
        redirect('/settings');
    }

    /** TVA : mode (aucune, générale, par article), taux général, libellé. */
    public function vat(): void
    {
        $mode = Request::str('vat_mode');
        if (!isset(\App\Services\Tax::MODES[$mode])) {
            $this->fail('Mode de TVA invalide.', '/settings');
        }
        $raw = str_replace(',', '.', Request::str('vat_rate'));
        if ($mode === 'general' && (!is_numeric($raw) || (float) $raw <= 0 || (float) $raw > 100)) {
            $this->fail('Indiquez un taux de TVA général entre 0 et 100 %.', '/settings');
        }
        $label = mb_substr(trim(Request::str('vat_label')), 0, 15) ?: 'TVA';
        $old = ['mode' => setting('vat_mode'), 'rate' => setting('vat_rate')];
        setting_set('vat_mode', $mode);
        if (is_numeric($raw)) {
            setting_set('vat_rate', (string) round((float) $raw, 2));
        }
        setting_set('vat_label', $label);
        Audit::log('settings.vat', null, null, ['from' => $old, 'mode' => $mode, 'rate' => setting('vat_rate')]);
        flash('success', 'TVA enregistrée. Elle s\'applique aux nouvelles ventes ; les ventes passées gardent leur TVA d\'origine.');
        redirect('/settings');
    }

    /** Langues des documents imprimés : langue principale, seconde langue, documents concernés, lexiques. */
    public function docLangs(): void
    {
        $langs = \App\Core\Lang::DOC_LANGUAGES;
        $main = Request::str('doc_lang_main');
        $second = Request::str('doc_lang_second');
        $scope = Request::str('doc_lang_scope');
        $main = isset($langs[$main]) ? $main : '';
        $second = isset($langs[$second]) && $second !== $main ? $second : '';
        setting_set('doc_lang_main', $main);
        setting_set('doc_lang_second', $second);
        setting_set('doc_lang_scope', isset(\App\Services\DocLang::SCOPES[$scope]) ? $scope : 'all');
        $lex = (array) Request::input('lexicon', []);
        foreach (array_keys($langs) as $code) {
            if ($code === 'fr' || !array_key_exists($code, $lex) || !is_string($lex[$code])) {
                continue;
            }
            $lines = \App\Core\Lang::parseLexicon(mb_substr($lex[$code], 0, 20000));
            setting_set('doc_lexicon_' . $code, implode("\n", array_map(fn($k, $v) => $k . ' = ' . $v, array_keys($lines), $lines)));
        }
        Audit::log('settings.doc_langs', null, null, ['main' => $main, 'second' => $second, 'scope' => setting('doc_lang_scope')]);
        flash('success', $main === '' && $second === '' ? 'Langues des documents : les documents sont imprimés dans la langue de l\'utilisateur, comme avant.' : 'Langues des documents enregistrées. Vérifiez le résultat avec les aperçus.');
        redirect('/settings#langues-documents');
    }

    /** Aperçu des trois modèles de ticket ou de facture sur une vente fictive. */
    public function templatePreview(): void
    {
        $type = \App\Core\Request::query('type') === 'invoice' ? 'invoice' : 'ticket';
        view('settings/template_preview', [
            'title' => $type === 'ticket' ? 'Modèles de ticket' : 'Modèles de facture', 'type' => $type,
            'bodyClass' => $type === 'ticket' ? (setting('ticket_width', '80') === '58' ? 't58 preview' : 't80 preview') : 'a4 preview',
            'backUrl' => url('/settings'),
        ], 'layouts/print');
    }

    /** Liste des opérateurs de mobile money proposés à l'encaissement. */
    public function mobileMoney(): void
    {
        $list = [];
        foreach (preg_split('/[\r\n,]+/', (string) Request::input('providers', '')) ?: [] as $p) {
            $p = trim($p);
            if ($p !== '' && mb_strlen($p) <= 50 && !in_array($p, $list, true)) {
                $list[] = $p;
            }
        }
        setting_set('mobile_money_providers', implode(',', array_slice($list, 0, 20)));
        Audit::log('settings.mobile_money', null, null, ['providers' => $list]);
        flash('success', count($list) . ' opérateur(s) de mobile money enregistré(s).');
        redirect('/settings');
    }

    public function mode(): void
    {
        $modes = Request::input('modes');
        $modes = is_array($modes) ? array_map('strval', $modes) : [Request::str('mode')]; // ancien formulaire : un seul mode
        $this->attempt(fn() => \App\Services\BusinessMode::set($modes, Request::input('show_all') === '1'), '/settings');
        flash('success', 'Mode de fonctionnement : ' . \App\Services\BusinessMode::label() . '. La caisse et les menus sont adaptés.');
        redirect('/settings');
    }

    public function business(): void
    {
        $type = Request::str('business_type');
        if (!isset(Catalog::BUSINESS_TYPES[$type])) {
            $this->fail('Type d\'activité invalide.', '/settings');
        }
        if (Request::input('apply_defaults') === '1') {
            InstallService::applyBusinessType($type);
        } else {
            setting_set('business_type', $type);
            foreach (array_keys(Catalog::FEATURES) as $f) {
                setting_set('feature_' . $f, in_array($f, (array) Request::input('features', []), true) ? '1' : '0');
            }
        }
        Audit::log('settings.business', null, null, ['type' => $type, 'features' => (array) Request::input('features', [])]);
        flash('success', 'Activité et modules mis à jour.');
        redirect('/settings');
    }

    public function logo(): void
    {
        $path = $this->attempt(fn() => Upload::image($_FILES['logo'] ?? [], 'company'), '/settings');
        Upload::delete(setting('company_logo'));
        setting_set('company_logo', $path);
        Audit::log('settings.logo');
        flash('success', 'Logo mis à jour.');
        redirect('/settings');
    }

    /** Archive les données de démonstration (articles, clients, fournisseurs préfixés [DÉMO]). */
    public function archiveDemo(): void
    {
        DB::transaction(function () {
            DB::run("UPDATE products SET status = 'archived' WHERE description LIKE '[DÉMO]%'");
            DB::run("UPDATE customers SET active = 0 WHERE name LIKE '[DÉMO]%' AND balance = 0");
            DB::run("UPDATE suppliers SET active = 0 WHERE name LIKE '[DÉMO]%' AND balance = 0");
            setting_set('demo_data', '0');
        });
        Audit::log('settings.demo_archived');
        flash('success', 'Données de démonstration archivées. Pensez aussi à ajuster leur stock à zéro si nécessaire.');
        redirect('/settings');
    }

    // ------------------------------------------------------------------ boutiques / entrepôts / caisses
    public function stores(): void
    {
        view('settings/stores', [
            'title' => 'Boutiques, entrepôts et caisses',
            'stores' => DB::all('SELECT * FROM stores ORDER BY id'),
            'warehouses' => DB::all('SELECT w.*, s.name AS store FROM warehouses w LEFT JOIN stores s ON s.id = w.store_id ORDER BY w.id'),
            'registers' => DB::all('SELECT r.*, s.name AS store, w.name AS warehouse, (SELECT COUNT(*) FROM cash_sessions WHERE register_id = r.id AND status = \'open\') AS open FROM cash_registers r JOIN stores s ON s.id = r.store_id JOIN warehouses w ON w.id = r.warehouse_id ORDER BY r.id'),
        ]);
    }

    public function storeStore(): void
    {
        if ($err = \App\Saas\Subscription::limitError('stores')) {
            $this->fail($err, '/stores');
        }
        $name = Request::str('name');
        $code = strtoupper(Request::str('code'));
        if ($name === '' || !preg_match('/^[A-Z0-9_-]{1,20}$/', $code) || DB::value('SELECT 1 FROM stores WHERE code = ?', [$code])) {
            $this->fail('Nom ou code de boutique invalide / déjà utilisé.', '/stores');
        }
        $id = DB::insert('stores', ['name' => mb_substr($name, 0, 150), 'code' => $code, 'address' => Request::str('address') ?: null, 'phone' => Request::str('phone') ?: null]);
        Audit::log('store.create', 'store', $id);
        flash('success', 'Boutique créée. Ajoutez-lui un entrepôt et une caisse.');
        redirect('/stores');
    }

    public function warehouseStore(): void
    {
        $name = Request::str('name');
        $code = strtoupper(Request::str('code'));
        if ($name === '' || !preg_match('/^[A-Z0-9_-]{1,20}$/', $code) || DB::value('SELECT 1 FROM warehouses WHERE code = ?', [$code])) {
            $this->fail('Nom ou code d\'entrepôt invalide / déjà utilisé.', '/stores');
        }
        $id = DB::insert('warehouses', ['name' => mb_substr($name, 0, 150), 'code' => $code, 'store_id' => Request::int('store_id') ?: null, 'is_sales_point' => Request::input('is_sales_point') === '1' ? 1 : 0]);
        Audit::log('warehouse.create', 'warehouse', $id);
        flash('success', 'Entrepôt créé.');
        redirect('/stores');
    }

    public function registerStore(): void
    {
        if ($err = \App\Saas\Subscription::limitError('registers')) {
            $this->fail($err, '/stores');
        }
        $name = Request::str('name');
        $storeId = Request::int('store_id');
        $whId = Request::int('warehouse_id');
        if ($name === '' || !DB::value('SELECT 1 FROM stores WHERE id = ?', [$storeId]) || !DB::value('SELECT 1 FROM warehouses WHERE id = ?', [$whId])) {
            $this->fail('Caisse invalide.', '/stores');
        }
        $id = DB::insert('cash_registers', ['name' => mb_substr($name, 0, 100), 'store_id' => $storeId, 'warehouse_id' => $whId]);
        Audit::log('register.create', 'cash_register', $id);
        flash('success', 'Caisse créée. Affectez-la à un utilisateur (Utilisateurs).');
        redirect('/stores');
    }

    public function storeUpdate(int $id): void
    {
        $s = DB::one('SELECT * FROM stores WHERE id = ?', [$id]) ?? $this->fail('Boutique introuvable.', '/stores');
        $name = Request::str('name');
        $code = strtoupper(Request::str('code'));
        if ($name === '' || !preg_match('/^[A-Z0-9_-]{1,20}$/', $code) || DB::value('SELECT 1 FROM stores WHERE code = ? AND id <> ?', [$code, $id])) {
            $this->fail('Nom ou code de boutique invalide / déjà utilisé.', '/stores');
        }
        $active = Request::input('active') === '1' ? 1 : 0;
        if (!$active && (int) $s['active'] === 1) {
            if ((int) DB::value('SELECT COUNT(*) FROM stores WHERE active = 1') <= 1) {
                $this->fail('Impossible de désactiver la dernière boutique active.', '/stores');
            }
            if (DB::value('SELECT 1 FROM cash_registers WHERE store_id = ? AND active = 1', [$id])) {
                $this->fail('Désactivez d\'abord les caisses de cette boutique.', '/stores');
            }
        }
        DB::update('stores', ['name' => mb_substr($name, 0, 150), 'code' => $code, 'address' => Request::str('address') ?: null, 'phone' => Request::str('phone') ?: null, 'active' => $active], 'id = ?', [$id]);
        Audit::log('store.update', 'store', $id, ['before' => array_intersect_key($s, array_flip(['name', 'code', 'address', 'phone', 'active']))]);
        flash('success', 'Boutique modifiée.');
        redirect('/stores');
    }

    public function warehouseUpdate(int $id): void
    {
        $w = DB::one('SELECT * FROM warehouses WHERE id = ?', [$id]) ?? $this->fail('Entrepôt introuvable.', '/stores');
        $name = Request::str('name');
        $code = strtoupper(Request::str('code'));
        if ($name === '' || !preg_match('/^[A-Z0-9_-]{1,20}$/', $code) || DB::value('SELECT 1 FROM warehouses WHERE code = ? AND id <> ?', [$code, $id])) {
            $this->fail('Nom ou code d\'entrepôt invalide / déjà utilisé.', '/stores');
        }
        $storeId = Request::int('store_id') ?: null;
        if ($storeId && !DB::value('SELECT 1 FROM stores WHERE id = ?', [$storeId])) {
            $this->fail('Boutique invalide.', '/stores');
        }
        $active = Request::input('active') === '1' ? 1 : 0;
        if (!$active && (int) $w['active'] === 1) {
            if ((int) DB::value('SELECT COUNT(*) FROM warehouses WHERE active = 1') <= 1) {
                $this->fail('Impossible de désactiver le dernier entrepôt actif.', '/stores');
            }
            if ($r = DB::value('SELECT name FROM cash_registers WHERE warehouse_id = ? AND active = 1 LIMIT 1', [$id])) {
                $this->fail('Cet entrepôt fournit le stock de la caisse « ' . $r . ' » : rattachez-la à un autre entrepôt ou désactivez-la d\'abord.', '/stores');
            }
        }
        DB::update('warehouses', ['name' => mb_substr($name, 0, 150), 'code' => $code, 'store_id' => $storeId, 'is_sales_point' => Request::input('is_sales_point') === '1' ? 1 : 0, 'active' => $active], 'id = ?', [$id]);
        Audit::log('warehouse.update', 'warehouse', $id, ['before' => array_intersect_key($w, array_flip(['name', 'code', 'store_id', 'is_sales_point', 'active']))]);
        flash('success', 'Entrepôt modifié.' . (!$active ? ' Son stock est conservé ; il n\'apparaît plus dans les listes.' : ''));
        redirect('/stores');
    }

    public function registerUpdate(int $id): void
    {
        $r = DB::one('SELECT * FROM cash_registers WHERE id = ?', [$id]) ?? $this->fail('Caisse introuvable.', '/stores');
        $name = Request::str('name');
        $storeId = Request::int('store_id');
        $whId = Request::int('warehouse_id');
        if ($name === '' || !DB::value('SELECT 1 FROM stores WHERE id = ?', [$storeId]) || !DB::value('SELECT 1 FROM warehouses WHERE id = ? AND active = 1', [$whId])) {
            $this->fail('Caisse invalide.', '/stores');
        }
        $active = Request::input('active') === '1' ? 1 : 0;
        $open = (bool) DB::value("SELECT 1 FROM cash_sessions WHERE register_id = ? AND status = 'open'", [$id]);
        if ($open && ($storeId !== (int) $r['store_id'] || $whId !== (int) $r['warehouse_id'] || !$active)) {
            $this->fail('Cette caisse est ouverte : clôturez-la avant de changer sa boutique, son entrepôt ou de la désactiver.', '/stores');
        }
        if ($active && !(int) $r['active'] && ($err = \App\Saas\Subscription::limitError('registers'))) {
            $this->fail($err, '/stores');
        }
        DB::update('cash_registers', ['name' => mb_substr($name, 0, 100), 'store_id' => $storeId, 'warehouse_id' => $whId, 'active' => $active], 'id = ?', [$id]);
        Audit::log('register.update', 'cash_register', $id, ['before' => array_intersect_key($r, array_flip(['name', 'store_id', 'warehouse_id', 'active']))]);
        flash('success', 'Caisse modifiée.');
        redirect('/stores');
    }

    /** Suppression d'une caisse jamais utilisée ; sinon seule la désactivation est possible (historique conservé). */
    public function registerDelete(int $id): void
    {
        $r = DB::one('SELECT * FROM cash_registers WHERE id = ?', [$id]) ?? $this->fail('Caisse introuvable.', '/stores');
        $used = (int) DB::value('SELECT COUNT(*) FROM cash_sessions WHERE register_id = ?', [$id]) + (int) DB::value('SELECT COUNT(*) FROM sales WHERE register_id = ?', [$id]);
        if ($used > 0) {
            $this->fail('La caisse « ' . $r['name'] . ' » a déjà servi (sessions ou ventes) : elle ne peut pas être supprimée sans perdre l\'historique. Désactivez-la (Modifier → décocher « Active »).', '/stores');
        }
        DB::transaction(function () use ($id) {
            DB::run('UPDATE users SET register_id = NULL WHERE register_id = ?', [$id]);
            DB::run('UPDATE printers SET register_id = NULL WHERE register_id = ?', [$id]);
            DB::run('DELETE FROM held_sales WHERE register_id = ?', [$id]);
            DB::run('DELETE FROM cash_registers WHERE id = ?', [$id]);
        });
        Audit::log('register.delete', 'cash_register', $id, ['name' => $r['name']]);
        flash('success', 'Caisse « ' . $r['name'] . ' » supprimée. Vérifiez la caisse affectée aux utilisateurs concernés.');
        redirect('/stores');
    }

    // ------------------------------------------------------------------ journal d'audit
    public function audit(): void
    {
        [$from, $to] = date_range('-7 days');
        $where = 'a.created_at BETWEEN ? AND ?';
        $params = [$from . ' 00:00:00', $to . ' 23:59:59'];
        if (($act = trim((string) Request::query('action', ''))) !== '') {
            $where .= ' AND a.action LIKE ?';
            $params[] = $act . '%';
        }
        if ($uid = (int) Request::query('user', 0)) {
            $where .= ' AND a.user_id = ?';
            $params[] = $uid;
        }
        $p = paginate("FROM audit_logs a LEFT JOIN users u ON u.id = a.user_id WHERE $where", $params, 'a.*, u.full_name', 'a.id DESC', 50);
        view('settings/audit', ['title' => 'Journal d\'audit', 'p' => $p, 'from' => $from, 'to' => $to, 'users' => DB::all('SELECT id, full_name FROM users ORDER BY full_name'),
            'failed' => DB::all('SELECT ip, username, COUNT(*) AS n, MAX(created_at) AS last FROM login_attempts WHERE success = 0 AND created_at > NOW() - INTERVAL 7 DAY GROUP BY ip, username ORDER BY n DESC LIMIT 10')]);
    }
}
