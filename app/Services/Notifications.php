<?php
declare(strict_types=1);

namespace App\Services;

use App\Core\DB;

/** Alertes affichées dans la barre supérieure. */
final class Notifications
{
    public static function get(): array
    {
        static $cache = null;
        if ($cache !== null) {
            return $cache;
        }
        $items = [];
        if (can('stock.view')) {
            $low = (int) DB::value("SELECT COUNT(*) FROM products p LEFT JOIN (SELECT product_id, SUM(quantity) q FROM stock_levels GROUP BY product_id) s ON s.product_id = p.id WHERE p.status = 'active' AND p.track_stock = 1 AND p.parent_id IS NULL AND COALESCE(s.q,0) <= p.min_stock");
            if ($low > 0) {
                $items[] = ['bi-exclamation-triangle text-warning', "$low article(s) en stock bas ou en rupture", '/stock?filter=low'];
            }
            if (feature('lots')) {
                $days = (int) setting('expiry_alert_days', '60');
                $exp = (int) DB::value('SELECT COUNT(*) FROM stock_lots WHERE quantity > 0 AND expiry_date IS NOT NULL AND expiry_date <= CURDATE() + INTERVAL ? DAY', [$days]);
                if ($exp > 0) {
                    $items[] = ['bi-calendar-x text-danger', "$exp lot(s) périmé(s) ou proches de la péremption", '/stock/expiry'];
                }
            }
        }
        if (\App\Core\Addons::isActive('zakat') && can('zakat.view') && ($z = \Addons\Zakat\Zakat::alert())) {
            $items[] = $z;
        }
        if (\App\Core\Addons::isActive('pressing') && can('pressing.view')) {
            $late = (int) DB::value("SELECT COUNT(*) FROM pressing_orders WHERE status IN ('received','processing') AND due_date < CURDATE()");
            $soon = (int) DB::value("SELECT COUNT(*) FROM pressing_orders WHERE status IN ('received','processing') AND due_date BETWEEN CURDATE() AND CURDATE() + INTERVAL ? DAY", [max(0, (int) setting('pressing_alerte_jours', '1'))]);
            if ($late > 0) {
                $items[] = ['bi-alarm text-danger', "$late dépôt(s) pressing en retard", '/pressing/suivi?f=late'];
            }
            if ($soon > 0) {
                $items[] = ['bi-hourglass-split text-warning', "$soon dépôt(s) pressing à livrer bientôt", '/pressing/suivi?f=soon'];
            }
        }
        if (\App\Core\Addons::isActive('hotel') && can('hotel.view')) {
            $over = (int) DB::value("SELECT COUNT(*) FROM hotel_stays WHERE status = 'en_cours' AND departure < CURDATE()");
            $late = (int) DB::value("SELECT COUNT(*) FROM hotel_stays WHERE status IN ('reservee','confirmee') AND arrival < CURDATE()");
            $dirty = can('hotel.housekeeping') ? (int) DB::value("SELECT COUNT(*) FROM hotel_rooms WHERE active = 1 AND out_of_order = 0 AND housekeeping IN ('sale','nettoyage')") : 0;
            if ($over > 0) {
                $items[] = ['bi-door-open text-danger', "$over client(s) d'hôtel au-delà de la date de départ", '/hotel/reservations?f=departs'];
            }
            if ($late > 0) {
                $items[] = ['bi-hourglass-split text-warning', "$late réservation(s) d'hôtel dont l'arrivée est dépassée", '/hotel/reservations?f=arrivees'];
            }
            if ($dirty > 0) {
                $items[] = ['bi-stars text-warning', "$dirty chambre(s) à nettoyer", '/hotel/menage'];
            }
        }
        if (\App\Core\Addons::isActive('vision') && can('vision.watch') && class_exists(\Addons\Vision\ParcoursService::class)) {
            try {
                $n = \Addons\Vision\ParcoursService::openAlerts();
                if ($n > 0) {
                    $items[] = ['bi-eye text-danger', "$n article(s) pris en rayon à vérifier (non encaissés)", '/vision/controles'];
                }
                $low = count(\Addons\Vision\ParcoursService::lowShelves());
                if ($low > 0) {
                    $items[] = ['bi-bookshelf text-warning', "$low rayon(s) à réassortir (articles vus par la caméra)", '/vision/controles#rayons'];
                }
            } catch (\Throwable) {
                // module pas encore mis à jour (tables 1.3 absentes) : pas d'alerte, la page reste utilisable
            }
        }
        if (can('customers.view')) {
            $late = (int) DB::value("SELECT COUNT(DISTINCT customer_id) FROM customer_transactions ct JOIN customers c ON c.id = ct.customer_id WHERE ct.type = 'credit_sale' AND ct.due_date < CURDATE() AND c.balance > 0");
            if ($late > 0) {
                $items[] = ['bi-hourglass-split text-danger', "$late client(s) avec crédit échu", '/reports/debts'];
            }
        }
        if (\App\Core\Addons::isActive('ecole')) {
            if (can('ecole.finance')) {
                $n = (int) DB::value("SELECT COUNT(DISTINCT i.id) FROM ecole_echeances e JOIN ecole_inscriptions i ON i.id = e.inscription_id JOIN ecole_annees a ON a.id = i.annee_id
                                      WHERE a.courante = 1 AND i.statut = 'active' AND e.annule = 0 AND e.paye < e.montant AND e.date_limite <= CURDATE()");
                if ($n > 0) {
                    $items[] = ['bi-cash-stack text-danger', "$n inscription(s) avec des frais échus impayés", '/ecole/impayes'];
                }
            }
            if (can('ecole.biometrie') && setting('ecole_visage_actif', '0') === '1') {
                $n = (int) DB::value("SELECT COUNT(*) FROM ecole_passages WHERE statut = 'inconnu' AND vu_a >= CURDATE() - INTERVAL 7 DAY");
                if ($n > 0) {
                    $items[] = ['bi-person-exclamation text-warning', "$n visage(s) inconnu(s) à vérifier", '/ecole/passages'];
                }
            }
        }
        // Pas d'alerte vers des menus masqués par le mode de fonctionnement (ex. : stock en mode Établissement)
        $items = array_values(array_filter($items, fn($i) => !BusinessMode::hides((string) strtok($i[2], '?'))));
        return $cache = $items;
    }
}
