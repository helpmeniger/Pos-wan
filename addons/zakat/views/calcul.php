<?php use Addons\Zakat\Zakat as Z;
$dt = $k['details'];
$d = fn(?string $ymd) => $ymd ? date('d/m/Y', strtotime($ymd)) : '—';
$print = ($_GET['imprimer'] ?? '') === '1';
$manage = can('zakat.manage') && !$print;
$backUrl = url('/zakat/calculs/' . $k['id']);
$rate = rtrim(rtrim(number_format((float) $k['rate'] * 100, 3, ',', ''), '0'), ',');
$rows = function (string $title, array $list, float $total, string $sign = '') {
    echo '<tr class="zk-h"><th colspan="2">' . e(t($title)) . '</th><th class="num">' . $sign . money($total) . '</th></tr>';
    foreach ($list as [$label, $amount, $origin]) {
        echo '<tr><td style="padding-left:1.2em">' . e($label) . '</td><td class="zk-o">' . e(t($origin)) . '</td><td class="num">' . money($amount) . '</td></tr>';
    }
};
?>
<style>
.zk-doc table { width: 100%; border-collapse: collapse; font-size: 13px; }
.zk-doc td, .zk-doc th { padding: 4px 6px; border-bottom: 1px solid #e5e7eb; text-align: left; vertical-align: top; }
.zk-doc .num { text-align: right; white-space: nowrap; }
.zk-doc .zk-h th { background: #f1f5f9; }
.zk-doc .zk-o { color: #64748b; font-size: 12px; }
.zk-doc .zk-total td { font-weight: 700; background: #ccfbf1; }
.zk-doc .barre { text-decoration: line-through; color: #94a3b8; }
<?php if ($print): ?>.zk-doc { max-width: 190mm; margin: 0 auto; font-family: Arial, sans-serif; } .zk-actions { display: none; }<?php endif; ?>
</style>
<div class="zk-doc">
  <div class="d-flex flex-wrap align-items-center gap-2 mb-2 zk-actions">
    <a class="btn btn-sm btn-outline-secondary" href="<?= e(url('/zakat')) ?>"><i class="bi bi-arrow-left"></i> <?= e(t('Zakat al-Mal')) ?></a>
    <a class="btn btn-sm btn-outline-primary ms-auto" href="<?= e(url('/zakat/calculs/' . $k['id'], ['imprimer' => 1])) ?>"><i class="bi bi-printer"></i> <?= e(t('Imprimer')) ?></a>
  </div>
  <h2 style="font-size:20px;margin:0 0 4px"><?= e(t('Zakat al-Mal du commerce')) ?> — <?= e($k['number']) ?></h2>
  <div style="font-size:13px;margin-bottom:10px"><?= e(setting('company_name', 'POS Marwa')) ?> · <?= e(t('arrêtée le')) ?> <?= $d($k['calc_date']) ?><?= !empty($dt['hijri']) ? ' (' . e($dt['hijri']) . ')' : '' ?> · <?= e(t('par')) ?> <?= e($k['user_name'] ?? '') ?><br>
    <?= e(t('Hawl')) ?> : <?= $d($k['hawl_start']) ?> → <?= $d($k['hawl_end']) ?> (<?= $k['annee'] === 'lunaire' ? e(t('année lunaire')) : e(t('année solaire')) ?>)<?= !empty($dt['hawl_end_hijri']) ? ' · ' . e($dt['hawl_start_hijri'] ?? '') . ' → ' . e($dt['hawl_end_hijri']) : '' ?></div>

  <table>
    <?php $rows('1. Liquidités', $dt['liq'] ?? [], (float) $k['liquidites'] + (float) $k['riba']); ?>
    <?php if ((float) $k['riba'] > 0): ?><tr><td style="padding-left:1.2em"><?= e(t('Intérêts (riba) retirés, à donner en totalité')) ?></td><td></td><td class="num">−<?= money($k['riba']) ?></td></tr><?php endif; ?>
    <?php $rows('2. Marchandises destinées à la vente', $dt['mar'] ?? [], (float) $k['marchandises']); ?>
    <?php $rows('3. Créances à recevoir', $dt['cre'] ?? [], (float) $k['creances']); ?>
    <?php $rows('4. Dettes exigibles (déduites)', $dt['dts'] ?? [], (float) $k['dettes'], '−'); ?>
    <tr class="zk-total"><td colspan="2"><?= e(t('Assiette de la zakat')) ?></td><td class="num"><?= money($k['base']) ?></td></tr>
    <tr><td colspan="2"><?= e(t('Nisab')) ?> : <?= (int) Z::GRAMMES[$k['nisab_base']] ?> g <?= $k['nisab_base'] === 'or' ? e(t('d\'or')) : e(t('d\'argent')) ?> × <?= money($k['gram_price']) ?></td><td class="num"><?= money($k['nisab']) ?></td></tr>
    <tr class="zk-total"><td colspan="2"><?= e(t('Zakat due')) ?> (<?= e(t('assiette')) ?> × <?= $rate ?> %)<?= (float) $k['base'] < (float) $k['nisab'] ? ' — ' . e(t('sous le nisab : rien n\'est dû')) : '' ?></td><td class="num"><?= money($k['zakat_due']) ?></td></tr>
  </table>
  <p style="font-size:12px;color:#64748b;margin:6px 0 12px"><?= e(t('Chiffre d\'affaires de la période (information, la zakat ne porte pas sur lui)')) ?> : <?= money($k['chiffre_affaires']) ?>.<?= !empty($dt['capital']) ? ' ' . e(t('Capital au début')) . ' : ' . money($dt['capital']['amount']) . '.' : '' ?><?= $k['note'] ? ' ' . e(t('Note')) . ' : ' . e($k['note']) : '' ?></p>

  <h3 style="font-size:16px"><?= e(t('Versements')) ?> — <?= e(t('versé')) ?> <?= money($k['paid']) ?>, <?= e(t('reste')) ?> <b><?= money($k['remaining']) ?></b></h3>
  <table>
    <tr><th><?= e(t('Date')) ?></th><th><?= e(t('Bénéficiaires')) ?></th><th><?= e(t('Mode')) ?></th><th class="num"><?= e(t('Montant')) ?></th><?php if ($manage): ?><th></th><?php endif; ?></tr>
    <?php foreach ($k['versements'] as $v): $x = (bool) $v['cancelled_at']; ?>
    <tr class="<?= $x ? 'barre' : '' ?>"><td><?= $d($v['paid_on']) ?></td><td><?= e(t(Z::CATEGORIES[$v['categorie']] ?? $v['categorie'])) ?><?= $v['beneficiaire'] ? ' — ' . e($v['beneficiaire']) : '' ?><?= $v['note'] ? '<div class="zk-o">' . e($v['note']) . '</div>' : '' ?><?= $x ? '<div class="zk-o">' . e(t('ANNULÉ')) . ' : ' . e($v['cancel_reason']) . '</div>' : '' ?></td>
      <td><?= e(t(payment_methods()[$v['method']] ?? $v['method'])) ?><?= $v['expense_id'] ? ' · ' . e(t('dépense')) : '' ?></td><td class="num"><?= money($v['amount']) ?></td>
      <?php if ($manage): ?><td class="num"><?php if (!$x): ?><form method="post" action="<?= e(url('/zakat/versements/' . $v['id'] . '/annuler')) ?>" class="d-inline-flex gap-1" onsubmit="return confirm(<?= e(json_encode(t('Annuler ce versement ?'))) ?>)"><?= csrf_field() ?><input name="reason" class="form-control form-control-sm" style="width:9em" required placeholder="<?= e(t('Motif')) ?>"><button class="btn btn-sm btn-outline-danger"><i class="bi bi-x"></i></button></form><?php endif; ?></td><?php endif; ?></tr>
    <?php endforeach; ?>
    <?php if (!$k['versements']): ?><tr><td colspan="5" style="color:#64748b"><?= e(t('Aucun versement enregistré.')) ?></td></tr><?php endif; ?>
  </table>

  <?php if ($manage && $k['remaining'] > 0): ?>
  <form method="post" action="<?= e(url('/zakat/calculs/' . $k['id'] . '/versements')) ?>" class="card card-body mt-3 row g-2 flex-row"><?= csrf_field() ?>
    <div class="col-12 fw-semibold"><?= e(t('Enregistrer un versement')) ?></div>
    <div class="col-md-3"><label class="form-label small"><?= e(t('Montant')) ?></label><input name="amount" class="form-control form-control-sm text-end" inputmode="decimal" required value="<?= e((string) $k['remaining']) ?>"></div>
    <div class="col-md-3"><label class="form-label small"><?= e(t('Date')) ?></label><input type="date" name="paid_on" class="form-control form-control-sm" max="<?= date('Y-m-d') ?>" value="<?= date('Y-m-d') ?>"></div>
    <div class="col-md-6"><label class="form-label small"><?= e(t('Catégorie de bénéficiaires (Coran 9:60)')) ?></label><select name="categorie" class="form-select form-select-sm" required><?php foreach (Z::CATEGORIES as $kk => $l): ?><option value="<?= e($kk) ?>"><?= e(t($l)) ?></option><?php endforeach; ?></select></div>
    <div class="col-md-6"><label class="form-label small"><?= e(t('Bénéficiaire ou intermédiaire (facultatif)')) ?></label><input name="beneficiaire" class="form-control form-control-sm" maxlength="150" placeholder="<?= e(t('ex. Comité de zakat de la mosquée')) ?>"></div>
    <div class="col-md-3"><label class="form-label small"><?= e(t('Mode')) ?></label><select name="method" class="form-select form-select-sm"><?php foreach (payment_methods() as $m => $l): ?><option value="<?= e($m) ?>"><?= e(t($l)) ?></option><?php endforeach; ?></select></div>
    <div class="col-md-3"><label class="form-label small"><?= e(t('Note')) ?></label><input name="note" class="form-control form-control-sm" maxlength="255"></div>
    <div class="col-md-9 small"><label><input type="checkbox" name="depense" value="1" checked> <?= e(t('Enregistrer aussi en dépense (catégorie « Zakat »)')) ?></label><br>
      <label><input type="checkbox" name="de_la_caisse" value="1"> <?= e(t('Payé en espèces avec l\'argent de la caisse ouverte (sortie de caisse)')) ?></label>
      <div class="text-secondary"><?= e(t('Ne nommez une personne que si nécessaire : discrétion recommandée pour la zakat, et données personnelles protégées (loi n° 2017-28).')) ?></div></div>
    <div class="col-md-3 d-flex align-items-end"><button class="btn btn-success btn-sm w-100"><i class="bi bi-check2"></i> <?= e(t('Enregistrer')) ?></button></div>
  </form>
  <?php endif; ?>
</div>
