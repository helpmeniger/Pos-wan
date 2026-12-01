<?php
declare(strict_types=1);

namespace App\Controllers;

use App\Core\Audit;
use App\Core\DB;
use App\Core\HttpException;
use App\Core\Request;
use App\Services\SaleService;

final class SaleController extends Controller
{
    /** Un vendeur sans « sales.view_all » ne voit que ses propres ventes. */
    private function scopedSale(int $id): array
    {
        $s = DB::one('SELECT s.*, u.full_name AS cashier, c.name AS customer_name, c.phone AS customer_phone, c.address AS customer_address, c.nif AS customer_nif,
                st.name AS store_name, st.address AS store_address, st.phone AS store_phone, r.name AS register_name, a.full_name AS authorizer, cb.full_name AS canceller
                FROM sales s JOIN users u ON u.id = s.user_id LEFT JOIN customers c ON c.id = s.customer_id JOIN stores st ON st.id = s.store_id
                LEFT JOIN cash_registers r ON r.id = s.register_id LEFT JOIN users a ON a.id = s.authorized_by LEFT JOIN users cb ON cb.id = s.cancelled_by WHERE s.id = ?', [$id]);
        if (!$s) {
            throw new HttpException(404);
        }
        if (!can('sales.view_all') && (int) $s['user_id'] !== (int) $this->user()['id']) {
            throw new HttpException(403);
        }
        return $s;
    }

    /** Regroupements proposés dans l'historique : clé => [libellé, expression SQL (code, jamais l'utilisateur)] */
    /**
     * Regroupements : [libellé, expression du groupe, clé du groupe (pour ouvrir ses ventes), filtre de la liste].
     * Ex. « Caissier / vendeur » : toutes les ventes de Nita, avec un clic pour les lister.
     */
    private const GROUPS = [
        'caissier' => ['Caissier / vendeur', 'u.full_name', 'u.id', 'user'],
        'serveur' => ['Serveur', "COALESCE(w.full_name, '— Vente directe (sans serveur)')", 'w.id', 'waiter'],
        'client' => ['Client', "COALESCE(c.name, '— Client comptoir')", 's.customer_id', 'customer'],
        'paiement' => ['Mode de paiement', '', 'sp.method', 'method'],
        'article' => ['Article vendu', '', 'si.product_id', 'product'],
        'categorie' => ['Catégorie d\'articles', '', 'p.category_id', 'category'],
        'jour' => ['Jour', 'DATE(s.created_at)', 'DATE(s.created_at)', 'jour'],
        'semaine' => ['Semaine', 'DATE_SUB(DATE(s.created_at), INTERVAL WEEKDAY(s.created_at) DAY)', 'DATE_SUB(DATE(s.created_at), INTERVAL WEEKDAY(s.created_at) DAY)', 'semaine'],
        'mois' => ['Mois', "DATE_FORMAT(s.created_at, '%Y-%m')", "DATE_FORMAT(s.created_at, '%Y-%m')", 'mois'],
        'heure' => ['Heure de la journée', 'HOUR(s.created_at)', 'HOUR(s.created_at)', 'hour'],
        'boutique' => ['Boutique', "COALESCE(st.name, '—')", 's.store_id', 'store'],
        'caisse' => ['Caisse', "COALESCE(cr.name, '— Sans caisse')", 's.register_id', 'register'],
        'service' => ['Service (sur place, à emporter, livraison)', "CASE WHEN ro.id IS NULL THEN 'Vente directe' WHEN ro.type = 'takeaway' THEN 'À emporter' WHEN ro.type = 'delivery' THEN 'Livraison' ELSE 'Sur place' END", "CASE WHEN ro.id IS NULL THEN 'direct' ELSE ro.type END", 'service'],
        'table' => ['Table', "COALESCE(rt.name, CASE WHEN ro.type = 'takeaway' THEN '— À emporter' WHEN ro.type = 'delivery' THEN '— Livraison' ELSE '— Sans table' END)", 'rt.id', 'table'],
    ];
    private const SORTS = ['recent' => 's.id DESC', 'ancien' => 's.id ASC', 'montant' => 's.total DESC, s.id DESC', 'caissier' => 'u.full_name, s.id DESC', 'serveur' => 'w.full_name IS NULL, w.full_name, s.id DESC', 'client' => 'c.name IS NULL, c.name, s.id DESC'];

    public function index(): void
    {
        [$from, $to] = date_range('today');
        $where = ['s.created_at BETWEEN ? AND ?'];
        $params = [$from . ' 00:00:00', $to . ' 23:59:59'];
        if (!can('sales.view_all')) {
            $where[] = 's.user_id = ?';
            $params[] = $this->user()['id'];
        } elseif ($uid = (int) Request::query('user', 0)) {
            $where[] = 's.user_id = ?';
            $params[] = $uid;
        }
        if ($status = Request::query('status')) {
            if (in_array($status, ['completed', 'cancelled', 'partially_returned', 'returned'], true)) {
                $where[] = 's.status = ?';
                $params[] = $status;
            }
        }
        if (($q = trim((string) Request::query('q', ''))) !== '') {
            $where[] = '(s.number LIKE ? OR c.name LIKE ? OR c.phone LIKE ? OR ro.customer_name LIKE ? OR ro.customer_phone LIKE ? OR ro.number LIKE ?)';
            $like = '%' . $q . '%';
            array_push($params, $like, $like, $like, $like, $like, $like);
        }
        if (Request::query('credit') === '1') {
            $where[] = 's.credit_amount > 0';
        }
        // Restaurant : serveur, service, table
        if ($wid = (int) Request::query('waiter', 0)) {
            $where[] = 'ro.waiter_id = ?';
            $params[] = $wid;
        }
        $service = (string) Request::query('service', '');
        if ($service === 'direct') {
            $where[] = 's.restaurant_order_id IS NULL';
        } elseif (in_array($service, ['dine_in', 'takeaway', 'delivery'], true)) {
            $where[] = 'ro.type = ?';
            $params[] = $service;
        }
        if ($tid = (int) Request::query('table', 0)) {
            $where[] = 'ro.table_id = ?';
            $params[] = $tid;
        }
        // Filtres ouverts depuis un regroupement : client, boutique, caisse, article, catégorie, heure
        $cust = (string) Request::query('customer', '');
        if ($cust === 'comptoir') {
            $where[] = 's.customer_id IS NULL';
        } elseif ((int) $cust > 0) {
            $where[] = 's.customer_id = ?';
            $params[] = (int) $cust;
        }
        foreach (['store' => 's.store_id', 'register' => 's.register_id'] as $k => $col) {
            if ($v = (int) Request::query($k, 0)) {
                $where[] = "$col = ?";
                $params[] = $v;
            }
        }
        if ($v = (int) Request::query('product', 0)) {
            $where[] = 'EXISTS (SELECT 1 FROM sale_items fi WHERE fi.sale_id = s.id AND fi.product_id = ?)';
            $params[] = $v;
        }
        if ($v = (int) Request::query('category', 0)) {
            $where[] = 'EXISTS (SELECT 1 FROM sale_items fi JOIN products fp ON fp.id = fi.product_id WHERE fi.sale_id = s.id AND fp.category_id = ?)';
            $params[] = $v;
        }
        $hour = Request::query('hour', '');
        if ($hour !== '' && $hour !== null && ctype_digit((string) $hour) && (int) $hour < 24) {
            $where[] = 'HOUR(s.created_at) = ?';
            $params[] = (int) $hour;
        }
        $method = (string) Request::query('method', '');
        if ($method !== '' && isset(payment_methods()[$method])) {
            $where[] = 'EXISTS (SELECT 1 FROM sale_payments spm WHERE spm.sale_id = s.id AND spm.method = ?)';
            $params[] = $method;
        }
        $from_ = 'FROM sales s JOIN users u ON u.id = s.user_id LEFT JOIN customers c ON c.id = s.customer_id
            LEFT JOIN restaurant_orders ro ON ro.id = s.restaurant_order_id LEFT JOIN restaurant_tables rt ON rt.id = ro.table_id LEFT JOIN users w ON w.id = ro.waiter_id
            LEFT JOIN stores st ON st.id = s.store_id LEFT JOIN cash_registers cr ON cr.id = s.register_id
            WHERE ' . implode(' AND ', $where);
        $order = self::SORTS[(string) Request::query('sort', 'recent')] ?? self::SORTS['recent'];
        if (\App\Core\Export::requested() && can('reports.export')) {
            $rows = DB::all("SELECT s.number, s.created_at, u.full_name, w.full_name AS waiter, " . self::GROUPS['service'][1] . " AS service, rt.name AS table_name, COALESCE(c.name, ro.customer_name) AS customer, s.subtotal, s.discount_total, s.tax_total, s.total, s.paid_total, s.credit_amount, s.status $from_ ORDER BY $order", $params);
            $valid = array_filter($rows, fn($r) => $r['status'] !== 'cancelled');
            \App\Core\Export::download("ventes_{$from}_{$to}.csv", 'Historique des ventes', ['N°', 'Date', 'Vendeur', 'Serveur', 'Service', 'Table', 'Client', 'Sous-total', 'Remise', 'TVA incluse', 'Total', 'Payé', 'Crédit', 'Statut'], $rows, [
                'subtitle' => \App\Core\Export::period($from, $to),
                'footer' => ['TOTAL (hors annulées)', '', '', '', '', '', '', array_sum(array_column($valid, 'subtotal')), array_sum(array_column($valid, 'discount_total')), array_sum(array_column($valid, 'tax_total')), array_sum(array_column($valid, 'total')), array_sum(array_column($valid, 'paid_total')), array_sum(array_column($valid, 'credit_amount')), ''],
            ]);
        }
        $p = paginate($from_, $params, 's.*, u.full_name AS cashier, COALESCE(c.name, ro.customer_name) AS customer, w.full_name AS waiter, ro.type AS service_type, rt.name AS table_name, ro.number AS order_number', $order, 30);
        $tot = DB::one("SELECT COUNT(*) n, COALESCE(SUM(CASE WHEN s.status <> 'cancelled' THEN s.total END),0) t $from_", $params);
        // Regroupement (totaux par caissier, serveur, table, service, client, jour ou mode de paiement)
        $group = (string) Request::query('group', '');
        $groups = null;
        if (isset(self::GROUPS[$group])) {
            $joins = 'JOIN users u ON u.id = s.user_id LEFT JOIN customers c ON c.id = s.customer_id
                LEFT JOIN restaurant_orders ro ON ro.id = s.restaurant_order_id LEFT JOIN restaurant_tables rt ON rt.id = ro.table_id LEFT JOIN users w ON w.id = ro.waiter_id
                LEFT JOIN stores st ON st.id = s.store_id LEFT JOIN cash_registers cr ON cr.id = s.register_id';
            $cond = implode(' AND ', $where) . " AND s.status <> 'cancelled'";
            if ($group === 'paiement') {
                $groups = DB::all("SELECT sp.method AS label, sp.method AS k, COUNT(DISTINCT s.id) n, SUM(sp.amount) t, 0 credit
                    FROM sale_payments sp JOIN sales s ON s.id = sp.sale_id $joins WHERE $cond GROUP BY sp.method ORDER BY t DESC", $params);
                foreach ($groups as &$g) {
                    $g['label'] = t(method_label((string) $g['label']));
                }
                unset($g);
            } elseif ($group === 'article' || $group === 'categorie') {
                // Montant des lignes vendues (hors retours) ; une vente de plusieurs articles compte dans chacun
                [$lab, $key] = $group === 'article' ? ['si.product_name', 'si.product_id'] : ["COALESCE(cat.name, '— Sans catégorie')", 'p.category_id'];
                $groups = DB::all("SELECT $lab AS label, $key AS k, COUNT(DISTINCT s.id) n, COALESCE(SUM(si.line_total),0) t, SUM(si.quantity) qty, 0 credit
                    FROM sale_items si JOIN sales s ON s.id = si.sale_id LEFT JOIN products p ON p.id = si.product_id LEFT JOIN categories cat ON cat.id = p.category_id $joins
                    WHERE $cond GROUP BY k, label ORDER BY t DESC LIMIT 300", $params);
            } else {
                [, $expr, $key] = self::GROUPS[$group];
                $sortG = in_array($group, ['jour', 'semaine', 'mois', 'heure'], true) ? 'label' : 't DESC';
                $groups = DB::all("SELECT $expr AS label, $key AS k, COUNT(*) n, COALESCE(SUM(s.total),0) t, COALESCE(SUM(s.credit_amount),0) credit
                    $from_ AND s.status <> 'cancelled' GROUP BY label, k ORDER BY $sortG", $params);
            }
            // Lien « voir ses ventes » : la liste filtrée sur ce groupe (ex. toutes les ventes de Nita)
            foreach ($groups as &$g) {
                $g['link'] = self::groupLink($group, $g['k']);
                if ($group === 'heure') {
                    $g['label'] = sprintf('%02d h – %02d h', (int) $g['label'], ((int) $g['label'] + 1) % 24);
                } elseif ($group === 'semaine') {
                    $g['label'] = 'Semaine du ' . fdate((string) $g['label'], false);
                } elseif ($group === 'mois') {
                    $g['label'] = ['janvier', 'février', 'mars', 'avril', 'mai', 'juin', 'juillet', 'août', 'septembre', 'octobre', 'novembre', 'décembre'][(int) substr((string) $g['label'], 5, 2) - 1] . ' ' . substr((string) $g['label'], 0, 4);
                } elseif ($group === 'jour') {
                    $g['label'] = fdate((string) $g['label'], false);
                }
            }
            unset($g);
        }
        // Libellé du filtre ouvert depuis un regroupement (ex. « Vendeur : Nita »)
        $fl = [];
        $name = fn(string $sql, int $id) => (string) (DB::value($sql, [$id]) ?? '');
        if ((int) Request::query('user', 0)) {
            $fl[] = 'Vendeur : ' . $name('SELECT full_name FROM users WHERE id = ?', (int) Request::query('user'));
        }
        if ((int) Request::query('waiter', 0)) {
            $fl[] = 'Serveur : ' . $name('SELECT full_name FROM users WHERE id = ?', (int) Request::query('waiter'));
        }
        if ($cust === 'comptoir') {
            $fl[] = 'Client comptoir';
        } elseif ((int) $cust > 0) {
            $fl[] = 'Client : ' . $name('SELECT name FROM customers WHERE id = ?', (int) $cust);
        }
        foreach (['product' => ['Article', 'SELECT name FROM products WHERE id = ?'], 'category' => ['Catégorie', 'SELECT name FROM categories WHERE id = ?'],
            'store' => ['Boutique', 'SELECT name FROM stores WHERE id = ?'], 'register' => ['Caisse', 'SELECT name FROM cash_registers WHERE id = ?']] as $k => [$l, $sql]) {
            if ((int) Request::query($k, 0)) {
                $fl[] = $l . ' : ' . $name($sql, (int) Request::query($k));
            }
        }
        if ($hour !== '' && $hour !== null && ctype_digit((string) $hour)) {
            $fl[] = sprintf('Heure : %02d h – %02d h', (int) $hour, ((int) $hour + 1) % 24);
        }
        if ($method !== '' && isset(payment_methods()[$method])) {
            $fl[] = 'Paiement : ' . t(method_label($method));
        }
        $users = can('sales.view_all') ? DB::all('SELECT id, full_name FROM users ORDER BY full_name') : [];
        $resto = \App\Services\BusinessMode::is('restaurant') || feature('restaurant');
        view('sales/index', ['title' => 'Historique des ventes', 'filterLabel' => implode(' · ', $fl), 'p' => $p, 'from' => $from, 'to' => $to, 'tot' => $tot, 'users' => $users,
            'resto' => $resto, 'groups' => $groups, 'group' => $group, 'groupList' => array_filter(self::GROUPS, fn($k) => $resto || !in_array($k, ['serveur', 'service', 'table'], true), ARRAY_FILTER_USE_KEY),
            'waiters' => $resto ? DB::all('SELECT DISTINCT w.id, w.full_name FROM restaurant_orders ro JOIN users w ON w.id = ro.waiter_id ORDER BY w.full_name') : [],
            'tables' => $resto ? DB::all('SELECT t.id, t.name, a.name AS area FROM restaurant_tables t JOIN restaurant_areas a ON a.id = t.area_id WHERE t.active = 1 ORDER BY a.sort_order, t.sort_order, t.name') : [],
            'sorts' => ['recent' => 'Plus récentes', 'ancien' => 'Plus anciennes', 'montant' => 'Montant', 'caissier' => 'Caissier', 'serveur' => 'Serveur', 'client' => 'Client']]);
    }

    /** Paramètres de la liste filtrée sur un groupe (null : pas de filtre possible, ex. vente sans serveur). */
    private static function groupLink(string $group, mixed $k): ?array
    {
        $param = self::GROUPS[$group][3];
        if ($group === 'client') {
            return ['customer' => $k === null ? 'comptoir' : (int) $k, 'group' => null, 'page' => null];
        }
        if ($k === null || $k === '') {
            return null;
        }
        switch ($group) {
            case 'jour':
                return ['from' => (string) $k, 'to' => (string) $k, 'group' => null, 'page' => null];
            case 'semaine':
                return ['from' => (string) $k, 'to' => date('Y-m-d', strtotime($k . ' +6 days')), 'group' => null, 'page' => null];
            case 'mois':
                return ['from' => $k . '-01', 'to' => date('Y-m-t', strtotime($k . '-01')), 'group' => null, 'page' => null];
        }
        return [$param => (string) $k, 'group' => null, 'page' => null];
    }

    public function show(int $id): void
    {
        $s = $this->scopedSale($id);
        view('sales/show', [
            'title' => 'Vente ' . $s['number'],
            's' => $s,
            'items' => DB::all('SELECT si.*, p.reference FROM sale_items si JOIN products p ON p.id = si.product_id WHERE si.sale_id = ?', [$id]),
            'payments' => DB::all('SELECT * FROM sale_payments WHERE sale_id = ?', [$id]),
            'returns' => DB::all('SELECT r.*, u.full_name FROM sale_returns r JOIN users u ON u.id = r.user_id WHERE r.sale_id = ?', [$id]),
            'lots' => DB::all('SELECT sil.*, l.lot_number, l.expiry_date, si.product_name FROM sale_item_lots sil JOIN stock_lots l ON l.id = sil.lot_id JOIN sale_items si ON si.id = sil.sale_item_id WHERE si.sale_id = ?', [$id]),
            'prescription' => DB::one('SELECT p.*, u.full_name AS validator FROM prescriptions p JOIN users u ON u.id = p.validated_by WHERE p.sale_id = ?', [$id]),
            'hasPrinter' => \App\Services\PrintService::targets('receipt', $s['register_id'] ? (int) $s['register_id'] : null) !== [],
        ]);
    }

    /**
     * Ticket thermique. Première impression libre ; toute réimpression exige
     * la permission pos.reprint, est journalisée et porte la mention DUPLICATA.
     */
    /** Un module (certification fiscale) peut interdire l'impression d'un document non certifié. */
    private function printAllowed(int $id, string $kind): void
    {
        if ($blocked = \App\Core\Events::ask('document.print', ['sale_id' => $id, 'kind' => $kind])) {
            throw new HttpException(409, $blocked);
        }
    }

    public function ticket(int $id): void
    {
        $s = $this->scopedSale($id);
        $this->printAllowed($id, 'ticket');
        $dup = (int) $s['print_count'] > 0;
        if ($dup && !can('pos.reprint')) {
            throw new HttpException(403, 'Réimpression non autorisée : demandez à un responsable.');
        }
        DB::run('UPDATE sales SET print_count = print_count + 1 WHERE id = ?', [$id]);
        if ($dup) {
            Audit::log('sale.reprint', 'sale', $id, ['number' => $s['number'], 'count' => (int) $s['print_count'] + 1]);
        }
        $width = setting('ticket_width', '80') === '58' ? 't58' : 't80';
        view('sales/ticket', [
            'title' => 'Ticket ' . $s['number'], 's' => $s, 'dup' => $dup, 'bodyClass' => $width,
            'items' => DB::all('SELECT si.*, p.reference, un.short_name AS unit FROM sale_items si LEFT JOIN products p ON p.id = si.product_id LEFT JOIN units un ON un.id = p.unit_id WHERE si.sale_id = ? ORDER BY si.id', [$id]),
            'payments' => DB::all('SELECT * FROM sale_payments WHERE sale_id = ?', [$id]),
            'autoPrint' => Request::query('auto') === '1', 'backUrl' => self::safeNext(), 'returnAfterPrint' => Request::query('next') !== null,
        ], 'layouts/print');
    }

    /** URL de retour après impression : chemin local uniquement (pas de redirection ouverte). */
    private static function safeNext(): string
    {
        $n = (string) Request::query('next', '');
        if ($n !== '' && str_starts_with($n, '/') && !str_starts_with($n, '//') && !str_contains($n, '\\') && !preg_match('/[\r\n]/', $n)) {
            return $n;
        }
        return url(can('pos.sell') ? '/pos' : '/');
    }

    /** (Ré)impression du ticket sur l'imprimante de caisse configurée. */
    public function printServer(int $id): void
    {
        $s = $this->scopedSale($id);
        $dup = (int) $s['print_count'] > 0;
        if ($dup && !can('pos.reprint')) {
            throw new HttpException(403, 'Réimpression non autorisée : demandez à un responsable.');
        }
        $r = \App\Services\PrintService::printReceipt($id, $dup);
        if (\App\Core\Request::wantsJson()) {
            json_response(['ok' => $r['printed'] > 0, 'printed' => $r['printed'], 'error' => $r['errors'] ? implode(' ', $r['errors']) : ($r['printed'] ? null : 'Aucune imprimante de tickets configurée sur le serveur.')]);
        }
        flash($r['printed'] ? 'success' : 'warning', $r['printed'] ? 'Ticket envoyé à l\'imprimante.' : ($r['errors'] ? implode(' ', $r['errors']) : 'Aucune imprimante de tickets configurée : utilisez « Ticket » (navigateur).'));
        redirect('/sales/' . $id);
    }

    /** Bon de livraison A4 (quantités, sans ou avec prix). */
    public function delivery(int $id): void
    {
        $s = $this->scopedSale($id);
        view('sales/delivery', [
            'title' => 'Bon de livraison BL-' . $s['number'], 's' => $s, 'bodyClass' => 'a4', 'withPrices' => Request::query('prices') === '1',
            'items' => DB::all('SELECT si.*, p.reference, u.short_name AS unit FROM sale_items si JOIN products p ON p.id = si.product_id LEFT JOIN units u ON u.id = p.unit_id WHERE si.sale_id = ?', [$id]),
            'backUrl' => url('/sales/' . $id),
            'toolbarLinks' => [Request::query('prices') === '1' ? [url('/sales/' . $id . '/delivery'), 'Sans les prix', 'eye-slash'] : [url('/sales/' . $id . '/delivery', ['prices' => 1]), 'Avec les prix', 'cash-coin']],
        ], 'layouts/print');
    }

    /** Vérification d'un QR code de ticket / facture / devis (douchette 2D ou saisie). */
    public function verify(): void
    {
        $code = trim((string) Request::query('code', ''));
        $r = $code !== '' ? \App\Services\DocumentRef::verify($code) : null;
        view('sales/verify', ['title' => 'Vérifier un ticket ou une facture', 'code' => $code, 'r' => $r]);
    }

    public function invoice(int $id): void
    {
        $s = $this->scopedSale($id);
        $this->printAllowed($id, 'invoice');
        view('sales/invoice', [
            'title' => 'Facture ' . $s['number'], 's' => $s, 'bodyClass' => 'a4',
            'items' => DB::all('SELECT si.*, p.reference FROM sale_items si JOIN products p ON p.id = si.product_id WHERE si.sale_id = ?', [$id]),
            'payments' => DB::all('SELECT * FROM sale_payments WHERE sale_id = ?', [$id]),
            'backUrl' => url('/sales/' . $id),
            'toolbarLinks' => [[url('/sales/' . $id . '/delivery'), 'Bon de livraison', 'truck']],
        ], 'layouts/print');
    }

    public function cancel(int $id): void
    {
        $this->scopedSale($id);
        $this->attempt(fn() => SaleService::cancel($id, Request::str('reason')), '/sales/' . $id);
        flash('success', 'Vente annulée : stock, caisse et compte client ont été contre-passés.');
        redirect('/sales/' . $id);
    }

    public function returnForm(int $id): void
    {
        $s = $this->scopedSale($id);
        view('sales/return', [
            'title' => 'Retour sur la vente ' . $s['number'], 's' => $s,
            'items' => DB::all('SELECT * FROM sale_items WHERE sale_id = ?', [$id]),
        ]);
    }

    public function returnStore(int $id): void
    {
        $this->scopedSale($id);
        $items = Request::input('qty', []);
        $retId = $this->attempt(fn() => SaleService::createReturn($id, is_array($items) ? $items : [], Request::str('refund_method'), Request::str('reason'), Request::input('restock') === '1'), '/sales/' . $id . '/return');
        flash('success', 'Retour enregistré.');
        redirect('/returns/' . $retId);
    }

    public function returns(): void
    {
        [$from, $to] = date_range('-30 days');
        $p = paginate('FROM sale_returns r JOIN sales s ON s.id = r.sale_id JOIN users u ON u.id = r.user_id LEFT JOIN customers c ON c.id = s.customer_id WHERE r.created_at BETWEEN ? AND ?' . (can('sales.view_all') ? '' : ' AND r.user_id = ' . (int) $this->user()['id']),
            [$from . ' 00:00:00', $to . ' 23:59:59'], 'r.*, s.number AS sale_number, u.full_name, c.name AS customer', 'r.id DESC');
        view('sales/returns', ['title' => 'Retours & avoirs', 'p' => $p, 'from' => $from, 'to' => $to]);
    }

    public function returnReceipt(int $id): void
    {
        $r = DB::one('SELECT r.*, s.number AS sale_number, s.customer_id, s.user_id AS sale_user, u.full_name, c.name AS customer FROM sale_returns r JOIN sales s ON s.id = r.sale_id JOIN users u ON u.id = r.user_id LEFT JOIN customers c ON c.id = s.customer_id WHERE r.id = ?', [$id]);
        if (!$r) {
            throw new HttpException(404);
        }
        if (!can('sales.view_all') && (int) $r['user_id'] !== (int) $this->user()['id']) {
            throw new HttpException(403);
        }
        view('sales/return_receipt', [
            'title' => 'Reçu de remboursement ' . $r['number'], 'r' => $r, 'bodyClass' => setting('ticket_width', '80') === '58' ? 't58' : 't80',
            'items' => DB::all('SELECT ri.*, si.product_name, si.unit_price FROM sale_return_items ri JOIN sale_items si ON si.id = ri.sale_item_id WHERE ri.return_id = ?', [$id]),
            'backUrl' => url('/returns'),
        ], 'layouts/print');
    }
}
