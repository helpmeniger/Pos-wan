<?php
declare(strict_types=1);

namespace Addons\Zakat;

use App\Core\Addons;
use App\Core\Audit;
use App\Core\Auth;
use App\Core\BusinessException;
use App\Core\DB;
use App\Services\CashService;
use App\Services\ExpenseService;
use App\Services\Sequence;

/**
 * Zakat du commerce (zakat al-tijâra, « 'urûḍ at-tijâra ») calculée avec les données de POS Marwa.
 *
 * Règle appliquée (avis majoritaire des écoles, dont l'école malikite suivie au Niger, et norme AAOIFI n° 35) :
 *   assiette = liquidités (caisses, banques, coffres, mobile money)
 *            + marchandises destinées à la vente, estimées à leur valeur marchande le jour du calcul
 *            + créances dont le paiement est attendu
 *            − dettes exigibles (fournisseurs, avances reçues des clients, autres dettes à payer)
 *   Les biens d'exploitation (local, matériel, véhicules, mobilier) ne sont pas soumis à la zakat.
 *   Les intérêts bancaires (riba) ne sont pas une richesse licite : ils sont écartés de l'assiette et à donner en totalité.
 *   Zakat due si l'assiette atteint le nisab (85 g d'or ou 595 g d'argent) au terme d'une année lunaire (hawl) :
 *   2,5 % de l'assiette (2,577 % si l'on compte en année solaire, plus longue de 11 jours).
 * La zakat ne se calcule pas sur le chiffre d'affaires : celui-ci est affiché à titre d'information seulement.
 */
final class Zakat
{
    public const GRAMMES = ['or' => 85.0, 'argent' => 595.0];
    public const TAUX = ['lunaire' => 0.025, 'solaire' => 0.02577];
    public const VALEURS_STOCK = [
        'gros' => 'Valeur marchande : prix de gros (prix de vente à défaut)',
        'vente' => 'Valeur marchande : prix de vente au détail',
        'revient' => 'Prix de revient (estimation basse)',
    ];
    public const GENRES = [
        'liquidite' => 'Liquidités (argent hors POS : épargne du commerce, autre caisse…)',
        'marchandise' => 'Marchandises hors POS (dépôt non suivi, marchandises en route…)',
        'creance' => 'Créance à recevoir (prêt accordé, avance faite…)',
        'dette' => 'Dette exigible (salaires dus, loyer, impôts, emprunt à rembourser cette année…)',
        'immobilisation' => 'Bien d\'exploitation (local, matériel, véhicule…) : non soumis, pour mémoire',
    ];
    /** Les huit catégories de bénéficiaires (Coran, sourate 9 « At-Tawba », verset 60). */
    public const CATEGORIES = [
        'fuqara' => 'Les pauvres (al-fuqarâ)',
        'masakin' => 'Les nécessiteux (al-masâkîn)',
        'amilin' => 'Ceux qui collectent la zakat (al-âmilîna alayhâ)',
        'muallafa' => 'Ceux dont les cœurs sont à gagner (al-muallafati qulûbuhum)',
        'riqab' => 'L\'affranchissement des captifs (fi-r-riqâb)',
        'gharimin' => 'Les endettés (al-ghârimîn)',
        'sabilillah' => 'Dans le sentier d\'Allah (fî sabîli-llâh)',
        'ibn_sabil' => 'Le voyageur en détresse (ibn as-sabîl)',
    ];

    // ------------------------------------------------------------------ calendrier

    /** Date de l'hégire (calendrier Umm al-Qura), ex. « 15 joumada al oula 1448 AH » ; vide si l'extension intl manque. */
    public static function hijri(string $ymd): string
    {
        if (!class_exists(\IntlDateFormatter::class) || $ymd === '') {
            return '';
        }
        $f = new \IntlDateFormatter('fr_FR@calendar=islamic-umalqura', \IntlDateFormatter::LONG, \IntlDateFormatter::NONE, 'UTC', \IntlDateFormatter::TRADITIONAL);
        $s = $f->format(new \DateTimeImmutable($ymd . ' 12:00:00', new \DateTimeZone('UTC')));
        return is_string($s) ? $s : '';
    }

    /** Fin du hawl : même date l'année (lunaire ou solaire) suivante. */
    public static function hawlEnd(string $start, string $annee): string
    {
        if ($annee === 'lunaire' && class_exists(\IntlCalendar::class)) {
            $cal = \IntlCalendar::createInstance('UTC', 'fr_FR@calendar=islamic-umalqura');
            $cal->setTime((float) strtotime($start . ' 12:00:00 UTC') * 1000);
            $cal->add(\IntlCalendar::FIELD_YEAR, 1);
            return gmdate('Y-m-d', (int) ($cal->getTime() / 1000));
        }
        return date('Y-m-d', strtotime($start . ($annee === 'lunaire' ? ' +354 days' : ' +1 year')));
    }

    // ------------------------------------------------------------------ réglages

    public static function settings(): array
    {
        $s = [
            'debut_hawl' => (string) setting('zakat_debut_hawl', ''),
            'annee' => setting('zakat_annee', 'lunaire') === 'solaire' ? 'solaire' : 'lunaire',
            'nisab_base' => setting('zakat_nisab_base', 'or') === 'argent' ? 'argent' : 'or',
            'prix_or_g' => (float) setting('zakat_prix_or_g', '0'),
            'prix_argent_g' => (float) setting('zakat_prix_argent_g', '0'),
            'prix_date' => (string) setting('zakat_prix_date', ''),
            'valeur_stock' => (string) setting('zakat_valeur_stock', 'gros'),
            'douteuses_jours' => max(30, (int) setting('zakat_creances_douteuses_jours', '365')),
            'inclure_douteuses' => setting('zakat_inclure_douteuses', '0') === '1',
            'capital_initial' => setting('zakat_capital_initial', '') === '' ? null : (float) setting('zakat_capital_initial'),
        ];
        if (!isset(self::VALEURS_STOCK[$s['valeur_stock']])) {
            $s['valeur_stock'] = 'gros';
        }
        return $s;
    }

    public static function amount(mixed $v, bool $allowEmpty = false): ?float
    {
        $t = str_replace([' ', "\u{00A0}", "\u{202F}", ','], ['', '', '', '.'], trim((string) $v));
        if ($t === '') {
            if ($allowEmpty) {
                return null;
            }
            throw new BusinessException('Montant manquant.');
        }
        if (!preg_match('/^\d+(\.\d{1,2})?$/', $t)) {
            throw new BusinessException('Montant invalide : « ' . trim((string) $v) . ' ».');
        }
        return round((float) $t, 2);
    }

    private static function date(mixed $v, string $what): string
    {
        $d = trim((string) $v);
        $dt = \DateTimeImmutable::createFromFormat('!Y-m-d', $d);
        if (!$dt || $dt->format('Y-m-d') !== $d) {
            throw new BusinessException($what . ' : date invalide.');
        }
        return $d;
    }

    public static function saveSettings(array $in): void
    {
        $start = self::date($in['debut_hawl'] ?? '', 'Début de l\'année de zakat (hawl)');
        if ($start > date('Y-m-d')) {
            throw new BusinessException('Le début du hawl ne peut pas être dans le futur.');
        }
        $or = self::amount($in['prix_or_g'] ?? '', true);
        $ag = self::amount($in['prix_argent_g'] ?? '', true);
        $base = ($in['nisab_base'] ?? 'or') === 'argent' ? 'argent' : 'or';
        if (($base === 'or' && !$or) || ($base === 'argent' && !$ag)) {
            throw new BusinessException('Indiquez le prix d\'un gramme ' . ($base === 'or' ? 'd\'or' : 'd\'argent') . ' : il fixe le nisab.');
        }
        $vs = (string) ($in['valeur_stock'] ?? 'gros');
        $jours = (int) ($in['douteuses_jours'] ?? 365);
        $capital = self::amount($in['capital_initial'] ?? '', true);
        $old = self::settings();
        setting_set('zakat_debut_hawl', $start);
        setting_set('zakat_annee', ($in['annee'] ?? '') === 'solaire' ? 'solaire' : 'lunaire');
        setting_set('zakat_nisab_base', $base);
        setting_set('zakat_prix_or_g', $or === null ? '' : (string) $or);
        setting_set('zakat_prix_argent_g', $ag === null ? '' : (string) $ag);
        if ($or !== ($old['prix_or_g'] ?: null) || $ag !== ($old['prix_argent_g'] ?: null) || $old['prix_date'] === '') {
            setting_set('zakat_prix_date', date('Y-m-d'));
        }
        setting_set('zakat_valeur_stock', isset(self::VALEURS_STOCK[$vs]) ? $vs : 'gros');
        setting_set('zakat_creances_douteuses_jours', (string) max(30, min(3650, $jours)));
        setting_set('zakat_inclure_douteuses', !empty($in['inclure_douteuses']) ? '1' : '0');
        setting_set('zakat_capital_initial', $capital === null ? '' : (string) $capital);
        Audit::log('zakat.reglages', 'setting', null, ['debut_hawl' => $start, 'nisab' => $base, 'or' => $or, 'argent' => $ag, 'stock' => $vs]);
    }

    // ------------------------------------------------------------------ éléments saisis à la main

    public static function lines(bool $activeOnly = true): array
    {
        return DB::all('SELECT * FROM zakat_lignes' . ($activeOnly ? ' WHERE active = 1' : '') . ' ORDER BY FIELD(kind, \'liquidite\', \'marchandise\', \'creance\', \'dette\', \'immobilisation\'), label');
    }

    public static function saveLine(array $in, ?int $id = null): int
    {
        $kind = (string) ($in['kind'] ?? '');
        if (!isset(self::GENRES[$kind])) {
            throw new BusinessException('Choisissez le genre de l\'élément.');
        }
        $label = trim((string) ($in['label'] ?? ''));
        if (mb_strlen($label) < 2) {
            throw new BusinessException('Donnez un libellé à l\'élément.');
        }
        $data = ['kind' => $kind, 'label' => mb_substr($label, 0, 150), 'amount' => self::amount($in['amount'] ?? ''),
            'note' => mb_substr(trim((string) ($in['note'] ?? '')), 0, 255) ?: null, 'user_id' => Auth::id()];
        if ($id) {
            if (!DB::one('SELECT id FROM zakat_lignes WHERE id = ?', [$id])) {
                throw new BusinessException('Élément introuvable.');
            }
            DB::update('zakat_lignes', $data + ['active' => !empty($in['active']) ? 1 : 0], 'id = ?', [$id]);
        } else {
            $id = DB::insert('zakat_lignes', $data);
        }
        Audit::log('zakat.element', 'zakat_ligne', $id, ['genre' => $kind, 'montant' => $data['amount']]);
        return $id;
    }

    // ------------------------------------------------------------------ calcul

    private static function priceExpr(string $basis): string
    {
        return match ($basis) {
            'vente' => 'p.sale_price',
            'revient' => 'p.cost_price',
            default => 'COALESCE(NULLIF(p.wholesale_price, 0), p.sale_price)',
        };
    }

    /**
     * Calcul de la zakat au jour d'aujourd'hui avec les soldes actuels de POS Marwa.
     * Chaque montant est accompagné de son origine pour que le contribuable puisse le vérifier.
     */
    public static function compute(): array
    {
        $s = self::settings();
        $today = date('Y-m-d');
        $bank = Addons::isActive('banques');
        $lines = self::lines();
        $manual = fn(string $k) => array_values(array_filter($lines, fn($l) => $l['kind'] === $k));
        $sumManual = fn(string $k) => round(array_sum(array_column($manual($k), 'amount')), 2);
        $start = $s['debut_hawl'] !== '' ? $s['debut_hawl'] : null;
        $from = $start ?? date('Y-m-d', strtotime('-354 days'));

        // 1. Liquidités
        $liq = [];
        $open = DB::all("SELECT s.id, r.name FROM cash_sessions s JOIN cash_registers r ON r.id = s.register_id WHERE s.status = 'open'");
        $cashOpen = 0.0;
        foreach ($open as $o) {
            $cashOpen += CashService::expectedCash((int) $o['id']);
        }
        $liq[] = ['Espèces dans les caisses ouvertes (' . count($open) . ')', round($cashOpen, 2), 'Fond de caisse + mouvements en espèces des sessions en cours'];
        if ($bank) {
            $pending = 0.0;
            foreach (\Addons\Banques\BankService::sessions(true, 1000) as $c) {
                $pending += (float) $c['remaining'];
            }
            $liq[] = ['Clôtures de caisse pas encore versées', round($pending, 2), 'Argent compté à la clôture, pas encore déposé en banque, au coffre…'];
            foreach (DB::all('SELECT name, kind, balance FROM bank_accounts WHERE active = 1 ORDER BY name') as $a) {
                $liq[] = [$a['name'], round((float) $a['balance'], 2), 'Banques et coffres (' . $a['kind'] . ')'];
            }
        }
        foreach ($manual('liquidite') as $m) {
            $liq[] = [$m['label'], (float) $m['amount'], 'Saisi à la main' . ($m['note'] ? ' — ' . $m['note'] : '')];
        }
        // Intérêts (riba) reçus pendant le hawl : écartés de la richesse et à donner en totalité
        $riba = $bank ? round((float) DB::value("SELECT COALESCE(SUM(amount), 0) FROM bank_transactions WHERE type = 'interets' AND cancelled_at IS NULL AND op_date >= ?", [$from]), 2) : 0.0;

        // 2. Marchandises : valeur marchande du stock, sans les lots périmés ou rappelés (invendables)
        $price = self::priceExpr($s['valeur_stock']);
        $stock = round((float) DB::value("SELECT COALESCE(SUM(sl.quantity * $price), 0) FROM stock_levels sl JOIN products p ON p.id = sl.product_id WHERE sl.quantity > 0"), 2);
        $dead = round((float) DB::value("SELECT COALESCE(SUM(l.quantity * $price), 0) FROM stock_lots l JOIN products p ON p.id = l.product_id WHERE l.quantity > 0 AND (l.recalled = 1 OR (l.expiry_date IS NOT NULL AND l.expiry_date < ?))", [$today]), 2);
        $dead = min($dead, $stock);
        $nbArticles = (int) DB::value('SELECT COUNT(DISTINCT product_id) FROM stock_levels WHERE quantity > 0');
        $mar = [['Stock (' . $nbArticles . ' article(s))', $stock, self::VALEURS_STOCK[$s['valeur_stock']]]];
        if ($dead > 0) {
            $mar[] = ['Lots périmés ou rappelés (invendables)', -$dead, 'Retirés : sans valeur marchande'];
        }
        foreach ($manual('marchandise') as $m) {
            $mar[] = [$m['label'], (float) $m['amount'], 'Saisi à la main' . ($m['note'] ? ' — ' . $m['note'] : '')];
        }

        // 3. Créances : clients qui doivent (douteuses à part), avances faites aux fournisseurs
        $limit = date('Y-m-d', strtotime('-' . $s['douteuses_jours'] . ' days'));
        $clients = DB::all('SELECT c.id, c.name, c.balance, (SELECT MAX(t.created_at) FROM customer_transactions t WHERE t.customer_id = c.id) AS last_move
            FROM customers c WHERE c.balance > 0 ORDER BY c.balance DESC');
        $good = $doubt = 0.0;
        $doubtList = [];
        foreach ($clients as $c) {
            $isDoubt = $c['last_move'] !== null && substr((string) $c['last_move'], 0, 10) < $limit;
            if ($isDoubt) {
                $doubt += (float) $c['balance'];
                $doubtList[] = ['name' => $c['name'], 'balance' => (float) $c['balance'], 'last' => substr((string) $c['last_move'], 0, 10)];
            } else {
                $good += (float) $c['balance'];
            }
        }
        $cre = [['Créances clients (' . (count($clients) - count($doubtList)) . ' client(s))', round($good, 2), 'Ventes à crédit dont le paiement est attendu']];
        if ($doubt > 0) {
            $cre[] = ['Créances douteuses (' . count($doubtList) . ' client(s), aucun mouvement depuis plus de ' . $s['douteuses_jours'] . ' jours)',
                $s['inclure_douteuses'] ? round($doubt, 2) : 0.0, $s['inclure_douteuses'] ? 'Comptées (réglage)' : 'Non comptées : la zakat se paiera sur ce qui sera encaissé'];
        }
        $advance = round((float) DB::value('SELECT COALESCE(-SUM(balance), 0) FROM suppliers WHERE balance < 0'), 2);
        if ($advance > 0) {
            $cre[] = ['Avances versées aux fournisseurs', $advance, 'Fournisseurs dont le solde est en votre faveur'];
        }
        foreach ($manual('creance') as $m) {
            $cre[] = [$m['label'], (float) $m['amount'], 'Saisi à la main' . ($m['note'] ? ' — ' . $m['note'] : '')];
        }

        // 4. Dettes exigibles
        $dts = [['Dettes fournisseurs', round((float) DB::value('SELECT COALESCE(SUM(balance), 0) FROM suppliers WHERE balance > 0'), 2), 'Factures fournisseurs non réglées'],
            ['Avances et avoirs des clients', round((float) DB::value('SELECT COALESCE(-SUM(balance), 0) FROM customers WHERE balance < 0'), 2), 'Argent reçu des clients qui leur reste dû']];
        foreach ($manual('dette') as $m) {
            $dts[] = [$m['label'], (float) $m['amount'], 'Saisi à la main' . ($m['note'] ? ' — ' . $m['note'] : '')];
        }

        $tot = fn(array $rows) => round(array_sum(array_column($rows, 1)), 2);
        $liquidites = max(0.0, round($tot($liq) - $riba, 2));
        $marchandises = max(0.0, $tot($mar));
        $creances = $tot($cre);
        $dettes = $tot($dts);
        $actifs = round($liquidites + $marchandises + $creances, 2);
        $base = max(0.0, round($actifs - $dettes, 2));

        // Nisab et hawl
        $gram = $s['nisab_base'] === 'or' ? $s['prix_or_g'] : $s['prix_argent_g'];
        $nisab = $gram > 0 ? round($gram * self::GRAMMES[$s['nisab_base']], 2) : null;
        $rate = self::TAUX[$s['annee']];
        $end = $start ? self::hawlEnd($start, $s['annee']) : null;
        $reached = $nisab !== null ? $base >= $nisab : null;
        $zakat = $reached ? round($base * $rate, 0) : 0.0;
        $daysLeft = $end ? (int) round((strtotime($end) - strtotime($today)) / 86400) : null;
        if (!$start || $nisab === null) {
            $etat = 'reglages';
        } elseif (!$reached) {
            $etat = 'sous_nisab';
        } elseif ($daysLeft > 0) {
            $etat = 'en_cours';
        } else {
            $etat = 'due';
        }

        return [
            'date' => $today, 'hijri' => self::hijri($today), 'settings' => $s,
            'hawl_start' => $start, 'hawl_end' => $end, 'hawl_start_hijri' => $start ? self::hijri($start) : '', 'hawl_end_hijri' => $end ? self::hijri($end) : '',
            'days_left' => $daysLeft, 'etat' => $etat,
            'liq' => $liq, 'mar' => $mar, 'cre' => $cre, 'dts' => $dts, 'riba' => $riba, 'doubtful' => $doubtList,
            'immobilisations' => $manual('immobilisation'), 'immobilisations_total' => $sumManual('immobilisation'),
            'liquidites' => $liquidites, 'marchandises' => $marchandises, 'creances' => $creances, 'dettes' => $dettes,
            'actifs' => $actifs, 'base' => $base, 'gram' => $gram, 'nisab' => $nisab, 'reached' => $reached, 'rate' => $rate, 'zakat' => $zakat,
            'price_old' => $s['prix_date'] !== '' && $s['prix_date'] < date('Y-m-d', strtotime('-30 days')),
            'flux' => self::flows($from, $today), 'capital' => self::capital(),
            'banques' => $bank,
        ];
    }

    /** Entrées et sorties d'argent et de marchandises pendant le hawl (information ; la zakat ne porte pas sur ces flux). */
    public static function flows(string $from, string $to): array
    {
        $p = [$from . ' 00:00:00', $to . ' 23:59:59'];
        $ventes = DB::one("SELECT COUNT(*) AS n, COALESCE(SUM(total), 0) AS total, COALESCE(SUM(cost_total), 0) AS cost FROM sales WHERE status <> 'cancelled' AND created_at BETWEEN ? AND ?", $p);
        $retours = (float) DB::value('SELECT COALESCE(SUM(total), 0) FROM sale_returns WHERE created_at BETWEEN ? AND ?', $p);
        $achats = (float) DB::value('SELECT COALESCE(SUM(total), 0) FROM receptions WHERE created_at BETWEEN ? AND ?', $p);
        $dep = (float) DB::value("SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE type = 'expense' AND status = 'valid' AND expense_date BETWEEN ? AND ?", [$from, $to]);
        $rec = (float) DB::value("SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE type = 'income' AND status = 'valid' AND expense_date BETWEEN ? AND ?", [$from, $to]);
        $zk = (float) DB::value('SELECT COALESCE(SUM(amount), 0) FROM zakat_versements WHERE cancelled_at IS NULL AND paid_on BETWEEN ? AND ?', [$from, $to]);
        $ca = round((float) $ventes['total'] - $retours, 2);
        return ['from' => $from, 'to' => $to, 'ventes_n' => (int) $ventes['n'], 'ventes' => round((float) $ventes['total'], 2), 'retours' => round($retours, 2),
            'ca' => $ca, 'cout' => round((float) $ventes['cost'], 2), 'marge' => round((float) $ventes['total'] - (float) $ventes['cost'], 2),
            'achats' => round($achats, 2), 'depenses' => round($dep, 2), 'recettes' => round($rec, 2), 'zakat_versee' => round($zk, 2),
            'entrees' => round($ca + $rec, 2), 'sorties' => round($achats + $dep, 2)];
    }

    /** Capital du début : assiette du dernier calcul arrêté, sinon montant saisi dans les réglages. */
    public static function capital(): ?array
    {
        $last = DB::one('SELECT number, calc_date, base FROM zakat_calculs ORDER BY calc_date DESC, id DESC LIMIT 1');
        if ($last) {
            return ['amount' => (float) $last['base'], 'source' => 'Assiette du calcul ' . $last['number'] . ' du ' . date('d/m/Y', strtotime((string) $last['calc_date']))];
        }
        $c = self::settings()['capital_initial'];
        return $c === null ? null : ['amount' => $c, 'source' => 'Capital saisi dans les réglages'];
    }

    // ------------------------------------------------------------------ calcul arrêté et versements

    /** Arrête la zakat de l'année : photographie du calcul, puis le hawl suivant commence à la fin de celui-ci. */
    public static function close(string $note = ''): int
    {
        $c = self::compute();
        if ($c['etat'] === 'reglages') {
            throw new BusinessException('Complétez d\'abord les réglages : début du hawl et prix du gramme d\'or ou d\'argent.');
        }
        if ($c['price_old']) {
            throw new BusinessException('Le prix du gramme date de plus de 30 jours : mettez-le à jour avant d\'arrêter la zakat (le nisab en dépend).');
        }
        $s = $c['settings'];
        return DB::transaction(function () use ($c, $s, $note) {
            $id = DB::insert('zakat_calculs', [
                'number' => Sequence::next('zakat'), 'calc_date' => $c['date'], 'hawl_start' => $c['hawl_start'], 'hawl_end' => $c['hawl_end'],
                'annee' => $s['annee'], 'nisab_base' => $s['nisab_base'], 'gram_price' => $c['gram'], 'nisab' => $c['nisab'],
                'liquidites' => $c['liquidites'], 'marchandises' => $c['marchandises'], 'creances' => $c['creances'], 'dettes' => $c['dettes'],
                'riba' => $c['riba'], 'base' => $c['base'], 'rate' => $c['rate'], 'zakat_due' => $c['zakat'], 'chiffre_affaires' => $c['flux']['ca'],
                'details' => json_encode(array_intersect_key($c, array_flip(['hijri', 'hawl_start_hijri', 'hawl_end_hijri', 'liq', 'mar', 'cre', 'dts', 'doubtful', 'immobilisations', 'immobilisations_total', 'actifs', 'reached', 'etat', 'flux', 'capital', 'settings'])), JSON_UNESCAPED_UNICODE),
                'note' => mb_substr(trim($note), 0, 255) ?: null, 'user_id' => Auth::id(),
            ]);
            // Année suivante : elle commence à la fin de ce hawl (même date de l'hégire chaque année) ; une zakat arrêtée
            // en avance ou en retard ne décale pas l'échéance
            setting_set('zakat_debut_hawl', $c['hawl_end']);
            Audit::log('zakat.arrete', 'zakat_calcul', $id, ['assiette' => $c['base'], 'zakat' => $c['zakat'], 'nisab' => $c['nisab']]);
            return $id;
        });
    }

    public static function calculs(): array
    {
        return DB::all('SELECT c.*, u.full_name AS user_name, COALESCE((SELECT SUM(v.amount) FROM zakat_versements v WHERE v.calcul_id = c.id AND v.cancelled_at IS NULL), 0) AS paid
            FROM zakat_calculs c LEFT JOIN users u ON u.id = c.user_id ORDER BY c.calc_date DESC, c.id DESC');
    }

    public static function calcul(int $id): array
    {
        $c = DB::one('SELECT c.*, u.full_name AS user_name FROM zakat_calculs c LEFT JOIN users u ON u.id = c.user_id WHERE c.id = ?', [$id]);
        if (!$c) {
            throw new BusinessException('Calcul introuvable.');
        }
        $c['details'] = json_decode((string) $c['details'], true) ?: [];
        $c['versements'] = DB::all('SELECT v.*, u.full_name AS user_name FROM zakat_versements v LEFT JOIN users u ON u.id = v.user_id WHERE v.calcul_id = ? ORDER BY v.paid_on, v.id', [$id]);
        $c['paid'] = round(array_sum(array_map(fn($v) => $v['cancelled_at'] ? 0 : (float) $v['amount'], $c['versements'])), 2);
        $c['remaining'] = max(0.0, round((float) $c['zakat_due'] - $c['paid'], 2));
        return $c;
    }

    /**
     * Versement de zakat. S'il sort de l'argent de la caisse ou d'un compte suivi par POS Marwa, il est aussi enregistré
     * en dépense (catégorie « Zakat ») pour que la caisse reste juste.
     */
    public static function pay(int $calculId, array $in): int
    {
        $c = self::calcul($calculId);
        $amount = self::amount($in['amount'] ?? '');
        if ($amount <= 0) {
            throw new BusinessException('Le montant doit être supérieur à zéro.');
        }
        if ($amount > $c['remaining'] + 0.004) {
            throw new BusinessException('Montant supérieur au reste à verser : ' . money($c['remaining']) . '.');
        }
        $cat = (string) ($in['categorie'] ?? '');
        if (!isset(self::CATEGORIES[$cat])) {
            throw new BusinessException('Choisissez la catégorie de bénéficiaires.');
        }
        $date = self::date($in['paid_on'] ?? date('Y-m-d'), 'Date du versement');
        if ($date > date('Y-m-d')) {
            throw new BusinessException('Date du versement dans le futur.');
        }
        $method = (string) ($in['method'] ?? 'cash');
        if (!isset(payment_methods()[$method])) {
            throw new BusinessException('Mode de paiement non autorisé.');
        }
        $asExpense = !empty($in['depense']);
        $fromRegister = $asExpense && !empty($in['de_la_caisse']) && $method === 'cash';
        return DB::transaction(function () use ($c, $amount, $cat, $date, $method, $asExpense, $fromRegister, $in) {
            $expenseId = null;
            if ($asExpense) {
                $catId = (int) DB::value("SELECT id FROM expense_categories WHERE name = 'Zakat'");
                if (!$catId) {
                    $catId = DB::insert('expense_categories', ['name' => 'Zakat', 'type' => 'expense']);
                }
                $expenseId = ExpenseService::create('expense', $catId, $amount, $method, $date, 'Zakat ' . $c['number'] . ' — ' . self::CATEGORIES[$cat], $fromRegister);
            }
            $id = DB::insert('zakat_versements', [
                'calcul_id' => $c['id'], 'amount' => $amount, 'paid_on' => $date, 'categorie' => $cat,
                'beneficiaire' => mb_substr(trim((string) ($in['beneficiaire'] ?? '')), 0, 150) ?: null, 'method' => $method,
                'expense_id' => $expenseId, 'note' => mb_substr(trim((string) ($in['note'] ?? '')), 0, 255) ?: null, 'user_id' => Auth::id(),
            ]);
            Audit::log('zakat.versement', 'zakat_versement', $id, ['calcul' => $c['number'], 'montant' => $amount, 'categorie' => $cat, 'depense' => $expenseId]);
            return $id;
        });
    }

    /** Annulation d'un versement mal saisi : il reste dans l'historique, barré ; sa dépense est contrepassée. */
    public static function cancelPayment(int $id, string $reason): void
    {
        if (trim($reason) === '') {
            throw new BusinessException('Le motif est obligatoire.');
        }
        DB::transaction(function () use ($id, $reason) {
            $v = DB::one('SELECT * FROM zakat_versements WHERE id = ? FOR UPDATE', [$id]);
            if (!$v || $v['cancelled_at']) {
                throw new BusinessException('Versement introuvable ou déjà annulé.');
            }
            if ($v['expense_id']) {
                ExpenseService::reverse((int) $v['expense_id'], 'Annulation du versement de zakat : ' . $reason);
            }
            DB::update('zakat_versements', ['cancelled_at' => date('Y-m-d H:i:s'), 'cancelled_by' => Auth::id(), 'cancel_reason' => mb_substr(trim($reason), 0, 255)], 'id = ?', [$id]);
            Audit::log('zakat.versement_annule', 'zakat_versement', $id, ['motif' => $reason]);
        });
    }

    /** Alerte de la barre supérieure : échéance proche ou dépassée sans calcul arrêté. */
    public static function alert(): ?array
    {
        $start = (string) setting('zakat_debut_hawl', '');
        if ($start === '') {
            return null;
        }
        $end = self::hawlEnd($start, setting('zakat_annee', 'lunaire') === 'solaire' ? 'solaire' : 'lunaire');
        $days = (int) round((strtotime($end) - strtotime(date('Y-m-d'))) / 86400);
        if ($days > 15) {
            return null;
        }
        return $days > 0 ? ['bi-moon-stars text-info', "Zakat : fin du hawl dans $days jour(s) (" . date('d/m/Y', strtotime($end)) . ')', '/zakat']
            : ['bi-moon-stars text-warning', 'Zakat : le hawl est achevé, calculez et arrêtez la zakat', '/zakat'];
    }
}
