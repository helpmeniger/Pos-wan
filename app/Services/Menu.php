<?php
declare(strict_types=1);

namespace App\Services;

/** Structure de navigation (menu latéral + écran « Menu de gestion »). */
final class Menu
{
    public static function groups(): array
    {
        return [
            'Gestion des ventes' => [
                ['Caisse', 'bi-cart3', '/pos', 'pos.sell', '#27ae60'],
                ['Historique des ventes', 'bi-receipt', '/sales', 'sales.view', '#e84393'],
                ['Retours & avoirs', 'bi-arrow-counterclockwise', '/returns', 'sales.view', '#00897b'],
                ['Devis', 'bi-file-earmark-ruled', '/quotes', 'quotes.manage', '#3949ab'],
                ['Vérifier un QR code', 'bi-qr-code-scan', '/verify', 'sales.view', '#455a64'],
                ['Ma caisse (ouverture / clôture)', 'bi-safe2', '/cash', 'cash.open_close', '#5dade2'],
                ['Sessions de caisse', 'bi-clock-history', '/cash/sessions', 'cash.view_all', '#8e44ad'],
                ['Clients & crédits', 'bi-people', '/customers', 'customers.view', '#f39c12'],
            ],
            'Restaurant' => [
                ['Plan de salle', 'bi-grid-3x3', '/restaurant', 'restaurant.order', '#e67e22', 'restaurant'],
                ['Écran cuisine / bar', 'bi-fire', '/kitchen', 'restaurant.kitchen', '#c0392b', 'restaurant'],
                ['Commandes restaurant', 'bi-card-checklist', '/restaurant/orders', 'restaurant.order', '#2e86c1', 'restaurant'],
                ['Fiches techniques', 'bi-journal-text', '/restaurant/recipes', 'restaurant.manage', '#16a085', 'restaurant'],
                ['Salles & tables', 'bi-house-gear', '/restaurant/setup', 'restaurant.manage', '#8e44ad', 'restaurant'],
                ['Rapport restaurant', 'bi-bar-chart-steps', '/restaurant/report', 'reports.view', '#d35400', 'restaurant'],
            ],
            'Gestion des articles' => [
                ['Articles', 'bi-box-seam', '/products', 'products.view', '#e67e22'],
                ['Catégories, marques, unités', 'bi-tags', '/categories', 'categories.manage', '#7f8c8d'],
                ['État des stocks', 'bi-boxes', '/stock', 'stock.view', '#1e3a8a'],
                ['Mouvements de stock', 'bi-arrow-left-right', '/stock/movements', 'stock.view', '#2d6a4f'],
                ['Ajout de stock rapide', 'bi-plus-square-fill', '/stock/quick', 'stock.adjust', '#16a34a'],
                ['Import du stock (Excel)', 'bi-file-earmark-excel', '/stock/import', 'stock.adjust', '#1d6f42'],
                ['Ajustement / pertes', 'bi-sliders', '/stock/adjust', 'stock.adjust', '#c0392b'],
                ['Inventaires', 'bi-clipboard-check', '/inventories', 'stock.inventory', '#d4ac0d'],
                ['Transferts', 'bi-truck', '/stock/transfers', 'stock.view', '#2874a6'],
                ['Lots & péremptions', 'bi-calendar-x', '/stock/expiry', 'stock.view', '#e74c3c', 'lots'],
                ['Étiquettes code-barres', 'bi-upc-scan', '/products/labels', 'products.view', '#117a65'],
                ['Import / export', 'bi-file-earmark-spreadsheet', '/products/import', 'products.import', '#1d8348'],
            ],
            'Achats & fournisseurs' => [
                ['Fournisseurs', 'bi-building', '/suppliers', 'purchases.view', '#9b59b6'],
                ['Commandes fournisseurs', 'bi-cart-plus', '/purchases', 'purchases.view', '#2e86c1'],
                ['Réceptions', 'bi-box-arrow-in-down', '/receptions', 'purchases.view', '#16a085'],
                ['Retours fournisseurs', 'bi-box-arrow-up', '/supplier-returns', 'purchases.view', '#a04000'],
            ],
            'Finances & rapports' => [
                ['Tableau de bord', 'bi-speedometer2', '/dashboard', 'dashboard.view', '#0d6efd'],
                ['Dépenses & recettes', 'bi-wallet2', '/expenses', 'expenses.manage', '#d35400'],
                ['Rapports des ventes', 'bi-bar-chart-line', '/reports/sales', 'reports.view', '#e91e63'],
                ['Bénéfices & marges', 'bi-graph-up-arrow', '/reports/profit', 'reports.financial', '#c2185b'],
                ['Rapport TVA', 'bi-percent', '/reports/vat', 'reports.financial', '#5e35b1'],
                ['Valeur du stock', 'bi-cash-stack', '/reports/stock', 'reports.financial', '#455a64'],
                ['Créances & dettes', 'bi-journal-text', '/reports/debts', 'reports.financial', '#6d4c41'],
                ['Registre des ordonnances', 'bi-file-medical', '/reports/prescriptions', 'reports.view', '#00838f', 'pharmacy'],
            ],
            'Configuration' => [
                ['Paramètres entreprise', 'bi-gear', '/settings', 'settings.manage', '#566573'],
                ['Boutiques, entrepôts, caisses', 'bi-shop', '/stores', 'stores.manage', '#28b463'],
                ['Utilisateurs', 'bi-person-badge', '/users', 'users.manage', '#5dade2'],
                ['Rôles & permissions', 'bi-shield-lock', '/roles', 'roles.manage', '#8e44ad'],
                ['Hébergement et synchronisation', 'bi-cloud-arrow-up', '/settings/hosting', 'settings.manage', '#0369a1'],
                ['Imprimantes', 'bi-printer', '/printers', 'settings.manage', '#2c3e50'],
                ['Écran et afficheur client', 'bi-display', '/settings/display', 'settings.manage', '#16a085'],
                ['Écrans : accès direct (TV)', 'bi-tv', '/screens', 'settings.manage', '#0f766e'],
                ['Accès mobile (QR code)', 'bi-qr-code', '/mobile', 'settings.manage', '#117a65'],
                ['Appareils connectés', 'bi-phone', '/devices', 'users.manage', '#7d3c98'],
                ['Mon mot de passe / PIN', 'bi-key', '/account/password', null, '#f1c40f'],
            ],
            'Système & maintenance' => [
                ['Modules complémentaires', 'bi-puzzle', '/addons', 'addons.manage', '#6c3483'],
                ['Mise à jour du logiciel', 'bi-cloud-arrow-up', '/update', 'system.update', '#1f618d'],
                ['Sauvegardes', 'bi-hdd-stack', '/backups', 'backup.manage', '#b03a2e'],
                ['Vérification de la base', 'bi-database-check', '/system/database', 'backup.manage', '#0e7490'],
                ['Licence et activation', 'bi-key-fill', '/licence', 'licence.manage', '#b7950b'],
                ['Journal d\'audit', 'bi-journal-check', '/audit', 'audit.view', '#34495e'],
            ],
        ];
    }

    /**
     * Ordre et icône des catégories du menu latéral. Les groupes des modules s'y rangent par leur nom ;
     * un groupe inconnu se place avant « Configuration », dans l'ordre d'installation.
     */
    public const CATEGORIES = [
        'Assistant' => 'bi-stars', 'Établissement' => 'bi-mortarboard', 'Gestion des ventes' => 'bi-cart3', 'Restaurant' => 'bi-cup-hot', 'Hôtel' => 'bi-building', 'Clinique' => 'bi-hospital',
        'Pressing' => 'bi-basket2', 'ONG' => 'bi-globe-europe-africa', 'Ressources humaines' => 'bi-person-vcard', 'Archives' => 'bi-archive', 'FISCAL CONNECT' => 'bi-shield-check', 'MARWA PAY' => 'bi-credit-card-2-front', 'Gestion des articles' => 'bi-box-seam', 'Achats & fournisseurs' => 'bi-truck',
        'Trésorerie & banques' => 'bi-bank', 'Comptabilité' => 'bi-journal-bookmark', 'Finances & rapports' => 'bi-graph-up',
        'Configuration' => 'bi-gear', 'Système & maintenance' => 'bi-tools',
    ];
    /** Écrans qui n'ont de sens que sur le serveur local de la boutique (imprimantes réseau, QR du Wi-Fi, caméras IP, assistance). */
    public const LOCAL_ONLY = ['/printers', '/mobile', '/vision/cameras', '/vision/surveillance', '/assist'];
    /** Anciens noms de groupes utilisés par des modules : rangés dans la catégorie actuelle. */
    private const ALIASES = ['Caisse' => 'Trésorerie & banques', 'Finances' => 'Finances & rapports'];

    public static function icon(string $group): string
    {
        return self::CATEGORIES[$group] ?? ['Caisse' => 'bi-cart3', 'Finances' => 'bi-graph-up'][$group] ?? 'bi-folder2';
    }

    /** Menu filtré selon les permissions et fonctionnalités actives (modules complémentaires inclus). */
    public static function visible(): array
    {
        $out = [];
        $groups = self::groups();
        foreach (\App\Core\Addons::menu() as $g => $items) {
            $g = self::ALIASES[$g] ?? $g;
            $groups[$g] = array_merge($groups[$g] ?? [], $items);
        }
        // Rangement : catégories connues dans leur ordre, groupes de modules inconnus avant la configuration
        $known = array_keys(self::CATEGORIES);
        $cfg = array_search('Configuration', $known, true);
        uksort($groups, function ($a, $b) use ($known, $cfg) {
            $ia = array_search($a, $known, true);
            $ib = array_search($b, $known, true);
            return ($ia === false ? $cfg - 0.5 : $ia) <=> ($ib === false ? $cfg - 0.5 : $ib);
        });
        // Mode SaaS : mise à jour et licence gérées par le service, remplacées par « Mon abonnement »
        if (\App\Saas\Saas::isTenant()) {
            $groups['Système & maintenance'] = array_values(array_filter($groups['Système & maintenance'] ?? [], fn($i) => !in_array($i[2], ['/update', '/licence'], true)));
            $groups['Système & maintenance'][] = ['Mon abonnement', 'bi-credit-card-2-front', '/abonnement', null, '#b7950b'];
        }
        // Hébergement en ligne : ce qui exige le réseau local de la boutique n'est pas proposé
        $offline = SyncService::isOnline() ? self::LOCAL_ONLY : [];
        foreach ($groups as $g => $items) {
            $f = array_values(array_filter($items, fn($i) => ($i[3] === null || can($i[3])) && (!isset($i[5]) || feature($i[5])) && !BusinessMode::hides($i[2]) && !in_array($i[2], $offline, true) && ($i[2] !== '/kitchen' || RestaurantService::kitchenEnabled())));
            if ($f) {
                $out[$g] = $f;
            }
        }
        // Mode Établissement : le groupe de l'établissement en tête, aucun intitulé commercial
        if (BusinessMode::is('ecole') && isset($out['Établissement'])) {
            $out = ['Établissement' => $out['Établissement']] + $out;
            $noms = ['Gestion des ventes' => 'Caisse', 'Finances & rapports' => 'Finances'];
            $out = array_combine(array_map(fn($g) => $noms[$g] ?? $g, array_keys($out)), array_values($out));
        }
        // Mode Organisation : les modules de l'organisation en tête
        if (BusinessMode::is('organisation')) {
            $first = array_intersect_key($out, array_flip(['ONG', 'Ressources humaines', 'Archives']));
            $out = $first + $out;
        }
        return $out;
    }
}
