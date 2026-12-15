<?php
declare(strict_types=1);

namespace Addons\Boutique;

use App\Core\BusinessException;
use App\Core\DB;

/**
 * Recherche par photo dans la boutique en ligne.
 *
 * Apprentissage : dans POS Marwa (Réglages de la boutique), le navigateur du gérant calcule l'empreinte de la photo
 * de chaque fiche article publiée (MobileNet v2, même moteur et même format que le module « Reconnaissance par
 * photo ») et l'envoie ici : 512 octets par empreinte, jamais la photo elle-même.
 * Recherche : le navigateur du client calcule l'empreinte de SA photo et la compare à l'index public. Sa photo
 * ne quitte pas son appareil (loi n° 2017-28 : aucune donnée personnelle collectée).
 * Les photos apprises à la caisse par le module Reconnaissance (s'il est installé) enrichissent l'index.
 */
final class ShopPhoto
{
    public const MODEL = 'mnv2-p512';
    private const VARIANTS = ['photo', 'miroir', 'zoom'];

    /** Dossier du moteur (TensorFlow.js + MobileNet v2) livré avec le module Reconnaissance par photo. */
    public static function engineDir(): string
    {
        return BASE_PATH . '/addons/vision/public';
    }

    public static function engineAvailable(): bool
    {
        return is_file(self::engineDir() . '/tf.min.js') && is_file(self::engineDir() . '/modele/modele.txt');
    }

    /** Fichiers du moteur servis par la boutique (liste fermée : rien d'autre n'est lisible). @return array<string,string> chemin public → fichier */
    public static function engineFiles(): array
    {
        $dir = self::engineDir();
        $out = [];
        if (is_file($dir . '/tf.min.js')) {
            $out['tf.min.js'] = $dir . '/tf.min.js';
        }
        foreach (glob($dir . '/modele/*') ?: [] as $f) {
            if (preg_match('/^(modele\.txt|poids-\d{2}\.bin)$/', basename($f))) {
                $out['modele/' . basename($f)] = $f;
            }
        }
        return $out;
    }

    public static function enabled(): bool
    {
        return ShopService::setting('photo_search', '1') === '1' && self::engineAvailable();
    }

    private static function visionRefs(): bool
    {
        static $has = null;
        return $has ??= (bool) DB::value("SELECT 1 FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'vision_refs'");
    }

    /** Signature de la photo d'une fiche : change quand la photo est remplacée (nouveau fichier). */
    public static function signature(?string $image): string
    {
        return mb_substr((string) $image, 0, 255);
    }

    /** Articles en ligne dont la photo n'est pas encore apprise (ou a changé). @return list<array{id:int,name:string,img:string,sig:string}> */
    public static function pending(int $limit = 3000): array
    {
        $learned = [];
        foreach (DB::all('SELECT product_id, MIN(image_sig) AS sig FROM shop_photo_refs WHERE model = ? GROUP BY product_id', [self::MODEL]) as $r) {
            $learned[(int) $r['product_id']] = (string) $r['sig'];
        }
        $out = [];
        foreach (self::onlineWithImage() as $p) {
            $sig = self::signature($p['image']);
            if (($learned[(int) $p['id']] ?? null) !== $sig) {
                $out[] = ['id' => (int) $p['id'], 'name' => $p['name'], 'img' => upload_url($p['image']), 'sig' => $sig];
                if (count($out) >= $limit) {
                    break;
                }
            }
        }
        return $out;
    }

    /** @return list<array{id:int,name:string,image:string}> */
    private static function onlineWithImage(): array
    {
        $ids = array_column(ShopService::catalog(), 'id');
        if (!$ids) {
            return [];
        }
        return DB::all("SELECT id, name, image FROM products WHERE id IN (" . implode(',', array_map('intval', $ids)) . ") AND image IS NOT NULL AND image <> '' ORDER BY id");
    }

    /** Tableau de bord de l'apprentissage (page Réglages). */
    public static function stats(): array
    {
        $online = self::onlineWithImage();
        $pending = count(self::pending());
        return [
            'engine' => self::engineAvailable(), 'enabled' => self::enabled(),
            'with_image' => count($online), 'learned' => count($online) - $pending, 'pending' => $pending,
            'refs' => (int) DB::value('SELECT COUNT(*) FROM shop_photo_refs WHERE model = ?', [self::MODEL]),
            'vision_refs' => self::visionRefs() ? (int) DB::value("SELECT COUNT(*) FROM vision_refs WHERE model = ?", [self::MODEL]) : 0,
        ];
    }

    /**
     * Enregistre les empreintes calculées par le navigateur du gérant.
     * @param list<array{id:int|string,sig:string,vecs:array<string,string>}> $items vecs : variante → base64 de 512 octets
     */
    public static function learn(array $items): int
    {
        if (count($items) > 50) {
            throw new BusinessException('50 articles au plus par envoi.');
        }
        $online = array_flip(array_column(ShopService::catalog(), 'id'));
        $n = 0;
        DB::transaction(function () use ($items, $online, &$n) {
            foreach ($items as $it) {
                $id = (int) ($it['id'] ?? 0);
                if (!isset($online[$id]) || !is_array($it['vecs'] ?? null)) {
                    continue;
                }
                $image = DB::value('SELECT image FROM products WHERE id = ?', [$id]);
                $sig = self::signature(is_string($image) ? $image : null);
                if ($sig === '' || (string) ($it['sig'] ?? '') !== $sig) {
                    continue; // photo changée entre-temps : elle sera réapprise au prochain passage
                }
                $rows = [];
                foreach ($it['vecs'] as $variant => $b64) {
                    $bin = base64_decode((string) $b64, true);
                    if (!in_array($variant, self::VARIANTS, true) || $bin === false || strlen($bin) !== 512) {
                        throw new BusinessException('Empreinte invalide pour l\'article n° ' . $id . '.');
                    }
                    $rows[] = [$variant, $bin];
                }
                if (!$rows) {
                    continue;
                }
                DB::run('DELETE FROM shop_photo_refs WHERE product_id = ?', [$id]);
                foreach ($rows as [$variant, $bin]) {
                    DB::insert('shop_photo_refs', ['product_id' => $id, 'vec' => $bin, 'model' => self::MODEL, 'variant' => $variant, 'image_sig' => $sig]);
                }
                $n++;
            }
        });
        return $n;
    }

    public static function forget(): void
    {
        DB::run('DELETE FROM shop_photo_refs');
    }

    /** Version de l'index (cache du navigateur du client). */
    public static function version(): string
    {
        $a = DB::one('SELECT COUNT(*) n, COALESCE(MAX(id), 0) m FROM shop_photo_refs');
        $b = self::visionRefs() ? DB::one('SELECT COUNT(*) n, COALESCE(MAX(id), 0) m FROM vision_refs WHERE model = ?', [self::MODEL]) : ['n' => 0, 'm' => 0];
        return substr(sha1(implode('|', [$a['n'], $a['m'], $b['n'], $b['m'], ShopService::setting('out_of_stock', 'show')])), 0, 16);
    }

    /**
     * Index public : empreintes des articles EN LIGNE seulement (article masqué = absent).
     * @return list<array{0:int,1:string}> [id de l'article, empreinte en base64]
     */
    public static function index(): array
    {
        $ids = array_column(ShopService::catalog(), 'id');
        if (!$ids) {
            return [];
        }
        $in = implode(',', array_map('intval', $ids));
        $rows = DB::all("SELECT product_id, vec FROM shop_photo_refs WHERE model = ? AND product_id IN ($in) ORDER BY product_id, id", [self::MODEL]);
        if (self::visionRefs()) {
            // Photos apprises à la caisse (image entière, pas l'article détouré) : 20 au plus par article
            foreach (DB::all("SELECT product_id, vec FROM vision_refs WHERE model = ? AND product_id IN ($in) ORDER BY product_id, id DESC", [self::MODEL]) as $r) {
                $k = (int) $r['product_id'];
                $seen[$k] = ($seen[$k] ?? 0) + 1;
                if ($seen[$k] <= 20) {
                    $rows[] = $r;
                }
            }
        }
        return array_map(fn ($r) => [(int) $r['product_id'], base64_encode((string) $r['vec'])], $rows);
    }
}
