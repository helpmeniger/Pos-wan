<?php
declare(strict_types=1);

namespace App\Services;

use App\Core\Lang;
use App\Core\View;

/**
 * Langues des documents imprimés (tickets, factures, devis, bons, reçus, y compris ceux des modules).
 *
 * Paramètres :
 *  - doc_lang_main   : langue principale des documents ('' = langue de l'utilisateur connecté, comportement d'origine) ;
 *  - doc_lang_second : seconde langue affichée à côté de chaque libellé ('' = aucune) ;
 *  - doc_lang_scope  : all (tous les documents), tickets (tickets de caisse) ou a4 (factures, devis, bons… en A4).
 *
 * Le document est construit en français (langue source), puis chaque libellé fixe est traduit :
 * « FACTURE » devient « FACTURE / TAKARDAR KUƊI ». Les données saisies (articles, clients, montants en
 * lettres) ne sont pas traduites ; un libellé absent du lexique reste dans la langue principale seule.
 */
final class DocLang
{
    public const SCOPES = ['all' => 'Tous les documents imprimés', 'tickets' => 'Tickets de caisse seulement', 'a4' => 'Documents A4 seulement (factures, devis, bons, reçus)'];

    /** @return array{0:string,1:string}|null [principale, seconde] si un réglage s'applique à ce document */
    public static function forDocument(string $bodyClass): ?array
    {
        $main = (string) setting('doc_lang_main', '');
        $second = (string) setting('doc_lang_second', '');
        $langs = Lang::DOC_LANGUAGES;
        $main = isset($langs[$main]) ? $main : '';
        $second = isset($langs[$second]) && $second !== $main ? $second : '';
        if ($main === '' && $second === '') {
            return null;
        }
        $isTicket = (bool) preg_match('/\bt(58|80)\b/', $bodyClass);
        $isA4 = (bool) preg_match('/\ba4\b/', $bodyClass);
        $scope = (string) setting('doc_lang_scope', 'all');
        if (!($isTicket && $scope !== 'a4') && !($isA4 && $scope !== 'tickets')) {
            return null;
        }
        // Sans langue principale choisie : celle de l'utilisateur (ou le zarma ne peut pas l'être)
        return [$main !== '' ? $main : Lang::locale(), $second];
    }

    /** Rendu d'un document imprimé dans la ou les langues choisies. */
    public static function render(string $template, array $data, string $layout, array $langs): string
    {
        [$main, $second] = $langs;
        Lang::set('fr'); // le document est d'abord construit dans la langue source
        try {
            $html = View::render($template, $data, $layout);
        } finally {
            Lang::reset();
        }
        // La barre d'outils (Imprimer, Retour) reste dans la langue de l'utilisateur
        $toolbar = '';
        if (preg_match('#<div class="print-toolbar no-print">.*?</div>\s*#s', $html, $m, PREG_OFFSET_CAPTURE)) {
            $toolbar = Lang::html($m[0][0]);
            $before = substr($html, 0, $m[0][1]);
            $after = substr($html, $m[0][1] + strlen($m[0][0]));
            return self::translate($before, $main, $second, true) . $toolbar . self::translate($after, $main, $second, false);
        }
        return self::translate($html, $main, $second, true);
    }

    /** Traduit les libellés fixes d'un fragment HTML (nœuds texte, et attributs title/alt dans la langue principale). */
    public static function translate(string $html, string $main, string $second, bool $head = false): string
    {
        $parts = preg_split('#(<(script|style|textarea|title)\b.*?</\2>)#si', $html, -1, PREG_SPLIT_DELIM_CAPTURE) ?: [$html];
        $out = '';
        for ($i = 0; $i < count($parts); $i++) {
            $p = $parts[$i];
            if (preg_match('#^<(script|style|textarea|title)\b#i', $p)) {
                if (stripos($p, '<title') === 0) {
                    $p = preg_replace_callback('#>([^<]+)<#u', fn($m) => '>' . self::node($m[1], $main, '') . '<', $p);
                }
                $out .= $p;
                $i++;
                continue;
            }
            $p = preg_replace_callback('/>([^<>]+)</u', fn($m) => '>' . self::node($m[1], $main, $second) . '<', $p);
            $p = preg_replace_callback('/\b(title|alt|aria-label)="([^"]*)"/u', static function ($m) use ($main) {
                $raw = trim(html_entity_decode($m[2], ENT_QUOTES | ENT_HTML5, 'UTF-8'));
                $tr = $raw === '' ? null : Lang::lookupIn($raw, $main);
                return $tr === null ? $m[0] : $m[1] . '="' . htmlspecialchars($tr, ENT_QUOTES, 'UTF-8') . '"';
            }, $p);
            $out .= $p;
        }
        if ($head) {
            $dir = Lang::DOC_LANGUAGES[$main][1] ?? 'ltr';
            $out = preg_replace('/<html lang="[^"]*" dir="[^"]*">/', '<html lang="' . $main . '" dir="' . $dir . '">', $out, 1) ?? $out;
            $css = '.dl2{font-weight:normal;font-style:italic;opacity:.85}';
            if ($dir === 'rtl') {
                $css .= 'body{direction:rtl}.ticket .num,.sheet .num{text-align:left}.sheet .totals{margin-left:0;margin-right:auto}';
            }
            $out = preg_replace('#</head>#', '<style id="doc-langs">' . $css . '</style></head>', $out, 1) ?? $out;
        }
        return $out;
    }

    /** Un nœud texte : « Libellé » → « Libellé principal / seconde langue ». */
    private static function node(string $node, string $main, string $second): string
    {
        $raw = html_entity_decode($node, ENT_QUOTES | ENT_HTML5, 'UTF-8');
        $trim = trim($raw);
        if ($trim === '' || !preg_match('/\p{L}/u', $trim)) {
            return $node;
        }
        $lead = substr($raw, 0, strlen($raw) - strlen(ltrim($raw)));
        $tail = substr($raw, strlen(rtrim($raw)));
        // « Libellé : » ou « Libellé : valeur » : seul le libellé est traduit, la ponctuation et la valeur restent
        $label = $trim;
        $rest = '';
        if (preg_match('/^(.*?\p{L}.*?)(\s*[:：]|\s*…|\s*\*)$/u', $trim, $m)) {
            [$label, $rest] = [$m[1], $m[2]];
        } elseif (Lang::lookupIn($trim, $main) === null && Lang::lookupIn($trim, $second ?: 'fr') === null && preg_match('/^(.+?)(\s*:\s+.+)$/u', $trim, $m)) {
            [$label, $rest] = [$m[1], $m[2]];
        }
        $t1 = $main === 'fr' ? null : Lang::lookupIn($label, $main);
        $t2 = $second === '' ? null : ($second === 'fr' ? $label : Lang::lookupIn($label, $second));
        $first = $t1 ?? $label;
        $same = $t2 === null || mb_strtolower($t2) === mb_strtolower($first);
        if ($t1 === null && $same) {
            return $node; // rien de connu dans le lexique : texte inchangé
        }
        $esc = fn(string $s) => htmlspecialchars($s, ENT_NOQUOTES, 'UTF-8');
        $html = $esc($lead . $first);
        if (!$same) {
            $html .= '<span class="dl2"> / ' . $esc($t2) . '</span>';
        }
        return $html . $esc($rest . $tail);
    }
}
