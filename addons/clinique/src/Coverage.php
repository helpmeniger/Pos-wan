<?php
declare(strict_types=1);

namespace Addons\Clinique;

use App\Core\Audit;
use App\Core\BusinessException;
use App\Core\DB;

/**
 * Prises en charge configurables : assurances, mutuelles, conventions d'employeur, gratuités, indigents.
 * Chaque prise en charge a un taux, un plafond par facture, des conditions (âge maximal, sexe) et
 * s'applique à tous les actes ou à une liste d'actes. La part couverte est calculée ligne par ligne.
 */
final class Coverage
{
    public const KINDS = [
        'assurance' => 'Assurance',
        'mutuelle' => 'Mutuelle',
        'employeur' => 'Employeur / convention',
        'gratuite' => 'Gratuité',
        'indigent' => 'Indigent (soins offerts par la clinique)',
        'autre' => 'Autre organisme',
    ];

    /** @return array<int, array> prises en charge (avec 'acts' : identifiants des actes couverts si la portée est une liste) */
    public static function all(bool $activeOnly = false): array
    {
        $rows = DB::all('SELECT * FROM clinic_coverages' . ($activeOnly ? ' WHERE active = 1' : '') . ' ORDER BY active DESC, kind, name');
        $links = [];
        foreach (DB::all('SELECT coverage_id, act_id FROM clinic_coverage_acts') as $l) {
            $links[(int) $l['coverage_id']][] = (int) $l['act_id'];
        }
        foreach ($rows as &$r) {
            $r['acts'] = $links[(int) $r['id']] ?? [];
        }
        return $rows;
    }

    public static function find(int $id): ?array
    {
        $r = DB::one('SELECT * FROM clinic_coverages WHERE id = ?', [$id]);
        if ($r) {
            $r['acts'] = array_map('intval', array_column(DB::all('SELECT act_id FROM clinic_coverage_acts WHERE coverage_id = ?', [$id]), 'act_id'));
        }
        return $r ?: null;
    }

    /** Libellé de la prise en charge d'une facture : « Gratuité enfants de 0 à 5 ans (100 %) · n° 1234 ». */
    public static function billLabel(array $b): string
    {
        $word = match ($b['coverage_kind'] ?? null) { 'gratuite' => 'Gratuité', 'indigent' => 'Soins offerts', default => 'Prise en charge' };
        $name = (string) ($b['insurer'] ?? '');
        if ($name !== '' && mb_stripos($name, $word) === 0) {
            $word = '';
        }
        return trim($word . ' ' . $name) . ' (' . rtrim(rtrim(number_format((float) $b['coverage_pct'], 2, ',', ''), '0'), ',') . ' %)'
            . (!empty($b['coverage_ref']) ? ' · n° ' . $b['coverage_ref'] : '');
    }

    /** Résumé lisible des conditions : « 100 % · enfants de moins de 60 mois · 3 acte(s) · plafond 50 000 F ». */
    public static function summary(array $c): string
    {
        $s = [rtrim(rtrim(number_format((float) $c['rate'], 2, ',', ''), '0'), ',') . ' %'];
        if ($c['age_max_months'] !== null && $c['age_max_months'] !== '') {
            $m = (int) $c['age_max_months'];
            $s[] = 'moins de ' . ($m % 12 === 11 ? (($m + 1) / 12) . ' ans' : ($m + 1) . ' mois');
        }
        if (!empty($c['sex'])) {
            $s[] = $c['sex'] === 'F' ? 'femmes' : 'hommes';
        }
        $s[] = $c['acts_scope'] === 'list' ? count($c['acts'] ?? []) . ' acte(s) couvert(s)' : 'tous les actes';
        if ($c['ceiling'] !== null && $c['ceiling'] !== '') {
            $s[] = 'plafond ' . money($c['ceiling']) . ' par facture';
        }
        return implode(' · ', $s);
    }

    /** Raison pour laquelle le patient n'a pas droit à cette prise en charge, ou null s'il y a droit. */
    public static function check(array $c, array $p): ?string
    {
        if (!(int) $c['active']) {
            return 'La prise en charge « ' . $c['name'] . ' » est désactivée.';
        }
        if (!empty($c['sex']) && ($p['sex'] ?? '') !== $c['sex']) {
            return '« ' . $c['name'] . ' » est réservée aux ' . ($c['sex'] === 'F' ? 'femmes' : 'hommes') . '.';
        }
        if ($c['age_max_months'] !== null && $c['age_max_months'] !== '') {
            if (empty($p['birth_date'])) {
                return '« ' . $c['name'] . ' » dépend de l\'âge : renseignez la date de naissance du patient.';
            }
            $d = (new \DateTime($p['birth_date']))->diff(new \DateTime('today'));
            if ($d->y * 12 + $d->m > (int) $c['age_max_months']) {
                return 'Le patient a dépassé l\'âge de « ' . $c['name'] . ' ».';
            }
        }
        if ((int) ($p['coverage_id'] ?? 0) === (int) $c['id'] && !empty($p['coverage_until']) && $p['coverage_until'] < date('Y-m-d')) {
            return 'Les droits du patient à « ' . $c['name'] . ' » ont expiré le ' . fdate($p['coverage_until'], false) . '.';
        }
        return null;
    }

    /**
     * Part couverte de chaque ligne (clé 'covered') selon la portée, le taux et le plafond.
     * @return array{0: array, 1: float} [lignes, total couvert]
     */
    public static function apply(array $c, array $items): array
    {
        $rate = (float) $c['rate'] / 100;
        $acts = array_flip($c['acts'] ?? []);
        $total = 0.0;
        foreach ($items as &$it) {
            $in = $c['acts_scope'] !== 'list' || (!empty($it['act_id']) && isset($acts[(int) $it['act_id']]));
            $it['covered'] = $in ? round((float) $it['total'] * $rate, 2) : 0.0;
            $total += $it['covered'];
        }
        unset($it);
        $total = round($total, 2);
        $ceil = $c['ceiling'] !== null && $c['ceiling'] !== '' ? (float) $c['ceiling'] : null;
        if ($ceil !== null && $total > $ceil) {
            // Plafond atteint : chaque ligne couverte est réduite dans la même proportion
            $k = $total > 0 ? $ceil / $total : 0;
            $sum = 0.0;
            $last = null;
            foreach ($items as $i => &$it) {
                $it['covered'] = round($it['covered'] * $k, 2);
                $sum += $it['covered'];
                if ($it['covered'] > 0) {
                    $last = $i;
                }
            }
            unset($it);
            if ($last !== null) {
                $items[$last]['covered'] = round($items[$last]['covered'] + $ceil - $sum, 2);
            }
            $total = $ceil;
        }
        return [$items, round($total, 2)];
    }

    /** Enregistrement depuis les paramètres : lignes existantes + une nouvelle. */
    public static function saveAll(array $rows, array $new): void
    {
        $validActs = array_flip(array_map('intval', array_column(DB::all('SELECT id FROM clinic_acts'), 'id')));
        $norm = static function (array $r) use ($validActs): array {
            $name = mb_substr(trim((string) ($r['name'] ?? '')), 0, 100);
            if ($name === '') {
                throw new BusinessException('Chaque prise en charge doit avoir un nom.');
            }
            $num = fn($v) => trim((string) $v) === '' ? null : (float) str_replace([' ', "\u{202F}", "\u{00A0}", ','], ['', '', '', '.'], (string) $v);
            $rate = $num($r['rate'] ?? '100') ?? 100.0;
            if ($rate < 0 || $rate > 100) {
                throw new BusinessException('« ' . $name . ' » : le taux doit être entre 0 et 100 %.');
            }
            $ceil = $num($r['ceiling'] ?? '');
            if ($ceil !== null && $ceil < 0) {
                throw new BusinessException('« ' . $name . ' » : plafond invalide.');
            }
            $age = trim((string) ($r['age_max_years'] ?? ''));
            if ($age !== '' && (!ctype_digit($age) || (int) $age < 1 || (int) $age > 120)) {
                throw new BusinessException('« ' . $name . ' » : âge maximal invalide (nombre d\'années, ex. 5).');
            }
            $acts = array_values(array_filter(array_map('intval', (array) ($r['acts'] ?? [])), fn($a) => isset($validActs[$a])));
            $scope = ($r['acts_scope'] ?? 'all') === 'list' ? 'list' : 'all';
            if ($scope === 'list' && !$acts) {
                throw new BusinessException('« ' . $name . ' » : cochez au moins un acte couvert, ou choisissez « tous les actes ».');
            }
            return [[
                'name' => $name, 'kind' => isset(self::KINDS[$r['kind'] ?? '']) ? $r['kind'] : 'assurance', 'rate' => round($rate, 2),
                'ceiling' => $ceil === null ? null : round($ceil, 2), 'age_max_months' => $age === '' ? null : (int) $age * 12 - 1,
                'sex' => in_array($r['sex'] ?? '', ['F', 'M'], true) ? $r['sex'] : null, 'acts_scope' => $scope,
                'proof' => mb_substr(trim((string) ($r['proof'] ?? '')), 0, 150) ?: null, 'note' => mb_substr(trim((string) ($r['note'] ?? '')), 0, 255) ?: null,
                'active' => !empty($r['active']) ? 1 : 0,
            ], $scope === 'list' ? $acts : []];
        };
        DB::transaction(function () use ($rows, $new, $norm) {
            $names = [];
            $save = function (?int $id, array $r) use ($norm, &$names) {
                [$row, $acts] = $norm($r);
                $k = mb_strtolower($row['name']);
                if (isset($names[$k])) {
                    throw new BusinessException('Deux prises en charge portent le nom « ' . $row['name'] . ' ».');
                }
                $names[$k] = true;
                if ($id) {
                    DB::update('clinic_coverages', $row, 'id = ?', [$id]);
                } else {
                    $id = DB::insert('clinic_coverages', $row);
                }
                DB::run('DELETE FROM clinic_coverage_acts WHERE coverage_id = ?', [$id]);
                foreach ($acts as $a) {
                    DB::run('INSERT INTO clinic_coverage_acts (coverage_id, act_id) VALUES (?, ?)', [$id, $a]);
                }
            };
            foreach ($rows as $id => $r) {
                if (DB::value('SELECT id FROM clinic_coverages WHERE id = ?', [(int) $id])) {
                    $save((int) $id, (array) $r);
                }
            }
            if (trim((string) ($new['name'] ?? '')) !== '') {
                $save(null, $new + ['active' => 1]);
            }
        });
        Audit::log('clinique.coverages', null, null, ['count' => count($rows) + (trim((string) ($new['name'] ?? '')) !== '' ? 1 : 0)]);
    }
}
