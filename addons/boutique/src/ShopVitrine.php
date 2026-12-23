<?php
declare(strict_types=1);

namespace Addons\Boutique;

use App\Core\BusinessException;
use App\Core\DB;
use App\Core\Upload;

/**
 * Vitrine de la boutique en ligne : page d'accueil composée par le gérant (bandeau avec photo, engagements,
 * collections en cercles, blocs promotionnels, pied de page), aux couleurs de l'entreprise.
 * Tout est enregistré dans le réglage « shop_vitrine » (JSON) ; les images dans uploads/boutique/vitrine.
 */
final class ShopVitrine
{
    public const DIR = 'boutique/vitrine';
    public const MAX_BADGES = 4;
    public const MAX_COLLECTIONS = 8;
    public const MAX_PROMOS = 4;
    public const STYLES = ['elegant' => 'Élégant (titres à empattements, écriture manuscrite dorée)', 'moderne' => 'Moderne (titres sobres)'];
    /** Icônes proposées pour les engagements (Bootstrap Icons). */
    public const ICONS = ['truck' => 'Livraison', 'shield-check' => 'Paiement sécurisé', 'people' => 'Communauté', 'headset' => 'Service client', 'gift' => 'Cadeau',
        'gem' => 'Diamant', 'star' => 'Étoile', 'heart' => 'Cœur', 'award' => 'Qualité', 'geo-alt' => 'Point relais', 'clock' => 'Rapidité',
        'credit-card' => 'Carte', 'phone' => 'Mobile money', 'whatsapp' => 'WhatsApp', 'arrow-repeat' => 'Échange'];
    public const LINKS = ['catalog' => 'Voir tous les articles', 'whatsapp' => 'Écrire sur WhatsApp'];

    /** Vitrine vide (valeurs par défaut). */
    public static function blank(): array
    {
        return ['on' => false, 'style' => 'elegant', 'accent' => '#c9a24a', 'bg' => '#fbf4ee',
            'hero' => ['img' => null, 'kicker' => '', 'title' => '', 'script' => '', 'text' => '', 'button' => 'Découvrir la boutique'],
            'badges' => [], 'collections' => [], 'promos' => [],
            'footer' => ['script' => '', 'info_title' => '', 'info' => '', 'sign' => '', 'sign_text' => '']];
    }

    public static function get(): array
    {
        $raw = json_decode((string) setting('shop_vitrine', ''), true);
        return is_array($raw) ? self::clean($raw, false) : self::blank();
    }

    /** La vitrine remplace le bandeau simple de la boutique. */
    public static function active(): bool
    {
        $v = self::get();
        return $v['on'] && ($v['hero']['title'] !== '' || $v['hero']['img'] !== null);
    }

    /**
     * Données nettoyées : textes bornés, couleurs et icônes contrôlées, images limitées au dossier de la vitrine
     * (un chemin venu d'un formulaire ou d'un fichier importé ne peut pas désigner un autre fichier).
     */
    public static function clean(array $in, bool $strictCats = true): array
    {
        $b = self::blank();
        $t = fn ($v, int $max) => trim(mb_substr(preg_replace('/[\x00-\x08\x0B\x0C\x0E-\x1F\x7F]/u', '', (string) $v) ?? '', 0, $max));
        $col = fn ($v, string $d) => is_string($v) && preg_match('/^#[0-9a-f]{6}$/i', $v) ? strtolower($v) : $d;
        $img = fn ($v) => is_string($v) && preg_match('#^' . preg_quote(self::DIR, '#') . '/[a-f0-9]{32}\.(jpg|png|webp)$#', $v) && is_file(UPLOADS_PATH . '/' . $v) ? $v : null;
        $cats = $strictCats ? array_map('intval', array_column(DB::all('SELECT id FROM categories WHERE active = 1'), 'id')) : null;
        $cat = fn ($v) => ($id = (int) $v) > 0 && ($cats === null || in_array($id, $cats, true)) ? $id : null;
        $link = function ($v) use ($cat) {
            $v = (string) $v;
            if (isset(self::LINKS[$v])) {
                return $v;
            }
            return str_starts_with($v, 'cat:') && $cat(substr($v, 4)) ? 'cat:' . (int) substr($v, 4) : 'catalog';
        };
        $h = (array) ($in['hero'] ?? []);
        $f = (array) ($in['footer'] ?? []);
        $out = ['on' => !empty($in['on']), 'style' => isset(self::STYLES[$in['style'] ?? '']) ? $in['style'] : 'elegant',
            'accent' => $col($in['accent'] ?? null, $b['accent']), 'bg' => $col($in['bg'] ?? null, $b['bg']),
            'hero' => ['img' => $img($h['img'] ?? null), 'kicker' => $t($h['kicker'] ?? '', 60), 'title' => $t($h['title'] ?? '', 60), 'script' => $t($h['script'] ?? '', 40),
                'text' => $t($h['text'] ?? '', 200), 'button' => $t($h['button'] ?? '', 40) ?: $b['hero']['button']],
            'badges' => [], 'collections' => [], 'promos' => [],
            'footer' => ['script' => $t($f['script'] ?? '', 80), 'info_title' => $t($f['info_title'] ?? '', 60), 'info' => $t($f['info'] ?? '', 300),
                'sign' => $t($f['sign'] ?? '', 60), 'sign_text' => $t($f['sign_text'] ?? '', 120)]];
        foreach (array_slice(array_values((array) ($in['badges'] ?? [])), 0, self::MAX_BADGES) as $x) {
            $x = (array) $x;
            if (($txt = $t($x['text'] ?? '', 90)) !== '') {
                $out['badges'][] = ['icon' => isset(self::ICONS[$x['icon'] ?? '']) ? $x['icon'] : 'star', 'text' => $txt];
            }
        }
        foreach (array_slice(array_values((array) ($in['collections'] ?? [])), 0, self::MAX_COLLECTIONS) as $x) {
            $x = (array) $x;
            if (($lab = $t($x['label'] ?? '', 40)) !== '') {
                $out['collections'][] = ['label' => $lab, 'img' => $img($x['img'] ?? null), 'cat' => $cat($x['cat'] ?? 0)];
            }
        }
        foreach (array_slice(array_values((array) ($in['promos'] ?? [])), 0, self::MAX_PROMOS) as $x) {
            $x = (array) $x;
            if (($ti = $t($x['title'] ?? '', 70)) !== '') {
                $out['promos'][] = ['title' => $ti, 'text' => $t($x['text'] ?? '', 160), 'button' => $t($x['button'] ?? '', 30), 'img' => $img($x['img'] ?? null), 'link' => $link($x['link'] ?? 'catalog')];
            }
        }
        return $out;
    }

    public static function save(array $v): void
    {
        $v = self::clean($v);
        setting_set('shop_vitrine', json_encode($v, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES));
        self::purge($v);
    }

    /** Toutes les images utilisées par une vitrine. */
    public static function images(array $v): array
    {
        return array_values(array_filter(array_merge([$v['hero']['img']], array_column($v['collections'], 'img'), array_column($v['promos'], 'img'))));
    }

    /** Supprime les images de la vitrine qui ne servent plus. */
    private static function purge(array $v): void
    {
        $keep = array_flip(self::images($v));
        foreach (glob(UPLOADS_PATH . '/' . self::DIR . '/*.{jpg,png,webp}', GLOB_BRACE) ?: [] as $f) {
            if (!isset($keep[self::DIR . '/' . basename($f)]) && filemtime($f) < time() - 60) {
                @unlink($f);
            }
        }
    }

    // ------------------------------------------------------------------ images

    /** Image envoyée depuis l'ordinateur ou le téléphone du gérant. */
    public static function upload(array $file, int $maxDim): string
    {
        return Upload::image($file, self::DIR, $maxDim, 8 * 1048576);
    }

    /** Fichier image local (importé d'un modèle .zip, ou téléchargé) : contrôlé et ré-encodé comme un envoi. */
    public static function fromFile(string $path, int $maxDim): string
    {
        $mime = (new \finfo(FILEINFO_MIME_TYPE))->file($path) ?: '';
        $ext = ['image/jpeg' => 'jpg', 'image/png' => 'png', 'image/webp' => 'webp', 'image/gif' => 'gif'][$mime] ?? null;
        if ($ext === null) {
            throw new BusinessException('Le fichier n\'est pas une image (JPG, PNG, WEBP, GIF).');
        }
        return Upload::image(['name' => 'image.' . $ext, 'tmp_name' => $path, 'size' => (int) filesize($path), 'error' => UPLOAD_ERR_OK], self::DIR, $maxDim, 8 * 1048576);
    }

    /**
     * Image trouvée sur Internet (adresse collée par le gérant) : téléchargée par le serveur puis enregistrée
     * dans la boutique, car les pages de la boutique n'affichent que des images servies par POS Marwa.
     * Protections : http(s) seulement, adresses du réseau local refusées (y compris après redirection),
     * 8 Mo et 15 secondes au plus, contenu vérifié et ré-encodé.
     */
    public static function fromUrl(string $url, int $maxDim): string
    {
        $file = self::download($url);
        try {
            return self::fromFile($file, $maxDim);
        } finally {
            @unlink($file);
        }
    }

    /** Adresse web acceptable ? Renvoie [hôte, port, adresse IP publique] ou lève une erreur. */
    public static function checkUrl(string $url): array
    {
        $p = parse_url(trim($url));
        $scheme = strtolower((string) ($p['scheme'] ?? ''));
        $host = strtolower(trim((string) ($p['host'] ?? ''), '[]'));
        if (!in_array($scheme, ['http', 'https'], true) || $host === '' || isset($p['user']) || isset($p['pass'])) {
            throw new BusinessException('Adresse d\'image invalide : elle doit commencer par https:// (ou http://).');
        }
        $port = (int) ($p['port'] ?? ($scheme === 'https' ? 443 : 80));
        if (!in_array($port, [80, 443, 8080, 8443], true)) {
            throw new BusinessException('Adresse d\'image refusée (port inhabituel).');
        }
        $ips = filter_var($host, FILTER_VALIDATE_IP) ? [$host] : (gethostbynamel($host) ?: []);
        if (!$ips) {
            throw new BusinessException('Site introuvable : vérifiez l\'adresse de l\'image.');
        }
        foreach ($ips as $ip) {
            if (!filter_var($ip, FILTER_VALIDATE_IP, FILTER_FLAG_NO_PRIV_RANGE | FILTER_FLAG_NO_RES_RANGE)) {
                throw new BusinessException('Adresse refusée : les images du réseau local ne peuvent pas être importées par ce moyen. Envoyez le fichier.');
            }
        }
        return [$host, $port, $ips[0]];
    }

    private static function download(string $url): string
    {
        if (!function_exists('curl_init')) {
            throw new BusinessException('Import par adresse web indisponible sur ce serveur (extension cURL absente) : enregistrez l\'image puis envoyez le fichier.');
        }
        $tmp = tempnam(sys_get_temp_dir(), 'pmv');
        for ($hop = 0; $hop < 4; $hop++) {
            [$host, $port, $ip] = self::checkUrl($url);
            $fh = fopen($tmp, 'wb');
            $size = 0;
            $ch = curl_init($url);
            curl_setopt_array($ch, [
                CURLOPT_RESOLVE => [$host . ':' . $port . ':' . $ip], // l'adresse contrôlée est celle utilisée (pas de seconde résolution DNS)
                CURLOPT_FOLLOWLOCATION => false, CURLOPT_CONNECTTIMEOUT => 8, CURLOPT_TIMEOUT => 15,
                CURLOPT_PROTOCOLS => CURLPROTO_HTTP | CURLPROTO_HTTPS,
                CURLOPT_USERAGENT => 'Mozilla/5.0 (compatible; POS-Marwa-Boutique/1.4)',
                CURLOPT_HTTPHEADER => ['Accept: image/avif;q=0,image/webp,image/png,image/jpeg,image/*;q=0.8'],
                CURLOPT_HEADER => false,
                CURLOPT_WRITEFUNCTION => function ($c, $data) use ($fh, &$size) {
                    $size += strlen($data);
                    return $size > 8 * 1048576 ? 0 : fwrite($fh, $data);
                },
            ]);
            $ok = curl_exec($ch);
            $code = (int) curl_getinfo($ch, CURLINFO_RESPONSE_CODE);
            $next = (string) curl_getinfo($ch, CURLINFO_REDIRECT_URL);
            $err = curl_error($ch);
            curl_close($ch);
            fclose($fh);
            if ($code >= 300 && $code < 400 && $next !== '') {
                $url = $next;
                continue;
            }
            if ($size > 8 * 1048576) {
                @unlink($tmp);
                throw new BusinessException('Image trop lourde (plus de 8 Mo).');
            }
            if ($ok === false || $code !== 200) {
                @unlink($tmp);
                throw new BusinessException('Téléchargement impossible (' . ($code ?: $err ?: 'pas de réponse') . '). Ouvrez l\'image dans le navigateur, puis « Copier l\'adresse de l\'image ».');
            }
            return $tmp;
        }
        @unlink($tmp);
        throw new BusinessException('Trop de redirections pour cette adresse d\'image.');
    }

    // ------------------------------------------------------------------ modèle (.zip) : exporter / importer

    /** Fichier .zip : vitrine.json + images (pour sauvegarder la vitrine ou la recopier sur une autre installation). */
    public static function export(): string
    {
        if (!class_exists(\ZipArchive::class)) {
            throw new BusinessException('Export indisponible : extension PHP « zip » absente.');
        }
        $v = self::get();
        $zipPath = tempnam(sys_get_temp_dir(), 'pmz');
        $zip = new \ZipArchive();
        $zip->open($zipPath, \ZipArchive::OVERWRITE);
        $map = [];
        foreach (self::images($v) as $i => $img) {
            $name = 'images/' . basename($img);
            $zip->addFile(UPLOADS_PATH . '/' . $img, $name);
            $map[$img] = $name;
        }
        $swap = function ($x) use ($map) { return $x !== null && isset($map[$x]) ? $map[$x] : $x; };
        $v['hero']['img'] = $swap($v['hero']['img']);
        foreach (['collections', 'promos'] as $k) {
            foreach ($v[$k] as $j => $it) {
                $v[$k][$j]['img'] = $swap($it['img']);
            }
        }
        // Les catégories sont propres à chaque installation : leur nom accompagne le numéro pour les retrouver à l'import
        $names = array_column(DB::all('SELECT id, name FROM categories'), 'name', 'id');
        foreach ($v['collections'] as $j => $it) {
            $v['collections'][$j]['cat_name'] = $it['cat'] ? ($names[$it['cat']] ?? null) : null;
        }
        foreach ($v['promos'] as $j => $it) {
            $v['promos'][$j]['cat_name'] = str_starts_with($it['link'], 'cat:') ? ($names[(int) substr($it['link'], 4)] ?? null) : null;
        }
        $zip->addFromString('vitrine.json', json_encode(['format' => 'pos-marwa-vitrine', 'version' => 1, 'vitrine' => $v], JSON_PRETTY_PRINT | JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES));
        $zip->close();
        return $zipPath;
    }

    /**
     * Importe un modèle .zip (vitrine.json + images/). Les images sont contrôlées et ré-encodées une à une ;
     * les catégories sont retrouvées par leur nom. Renvoie le nombre d'images importées.
     */
    public static function import(string $zipFile): int
    {
        if (!class_exists(\ZipArchive::class)) {
            throw new BusinessException('Import indisponible : extension PHP « zip » absente.');
        }
        $zip = new \ZipArchive();
        if ($zip->open($zipFile) !== true) {
            throw new BusinessException('Fichier .zip illisible.');
        }
        try {
            if ($zip->numFiles > 60) {
                throw new BusinessException('Modèle refusé : trop de fichiers.');
            }
            $json = json_decode((string) $zip->getFromName('vitrine.json', 2 * 1048576), true);
            if (!is_array($json) || ($json['format'] ?? '') !== 'pos-marwa-vitrine' || !is_array($json['vitrine'] ?? null)) {
                throw new BusinessException('Ce fichier n\'est pas un modèle de vitrine POS Marwa (vitrine.json absent).');
            }
            $v = $json['vitrine'];
            $count = 0;
            $done = [];
            $take = function ($name, int $maxDim) use ($zip, &$count, &$done) {
                if (!is_string($name) || !preg_match('#^images/[A-Za-z0-9._-]{1,80}$#', $name)) {
                    return null;
                }
                if (isset($done[$name])) {
                    return $done[$name];
                }
                $st = $zip->statName($name);
                if (!$st || $st['size'] > 8 * 1048576) {
                    return null;
                }
                $tmp = tempnam(sys_get_temp_dir(), 'pmi');
                file_put_contents($tmp, (string) $zip->getFromName($name));
                try {
                    $path = self::fromFile($tmp, $maxDim);
                    $count++;
                    return $done[$name] = $path;
                } catch (BusinessException) {
                    return null; // image refusée : la vitrine est importée sans elle
                } finally {
                    @unlink($tmp);
                }
            };
            $byName = [];
            foreach (DB::all('SELECT id, name FROM categories WHERE active = 1') as $c) {
                $byName[mb_strtolower(trim($c['name']))] = (int) $c['id'];
            }
            $findCat = fn ($name) => is_string($name) ? ($byName[mb_strtolower(trim($name))] ?? null) : null;
            $v['hero'] = (array) ($v['hero'] ?? []);
            $v['hero']['img'] = $take($v['hero']['img'] ?? null, 1600);
            foreach ((array) ($v['collections'] ?? []) as $j => $it) {
                $v['collections'][$j]['img'] = $take($it['img'] ?? null, 600);
                $v['collections'][$j]['cat'] = $findCat($it['cat_name'] ?? null);
            }
            foreach ((array) ($v['promos'] ?? []) as $j => $it) {
                $v['promos'][$j]['img'] = $take($it['img'] ?? null, 1000);
                if (str_starts_with((string) ($it['link'] ?? ''), 'cat:')) {
                    $id = $findCat($it['cat_name'] ?? null);
                    $v['promos'][$j]['link'] = $id ? 'cat:' . $id : 'catalog';
                }
            }
            self::save($v);
            return $count;
        } finally {
            $zip->close();
        }
    }
}
