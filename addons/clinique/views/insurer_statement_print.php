<?php
/** Relevé A4 des prises en charge d'un organisme (assurance, mutuelle) sur une période. Variables : $insurer, $from, $to, $st */
$ref = 'RPC-' . str_replace('-', '', $from) . '-' . str_replace('-', '', $to);
?>
<style>
  .sheet table.lines.rpc td, .sheet table.lines.rpc th { padding: 4px 5px; font-size: 10.5px; vertical-align: top; }
  .sheet .rpc-acts { color: #333; font-size: 10px; }
  .sheet .rpc-sum { display: flex; gap: 8px; margin-top: 10px; }
  .sheet .rpc-sum .box { flex: 1; text-align: center; }
  .sheet .rpc-sum b { display: block; font-size: 15px; margin-top: 2px; }
  @media print { .sheet table.lines.rpc thead { display: table-header-group; } .sheet table.lines.rpc tr { page-break-inside: avoid; } }
</style>
<div class="sheet">
  <?= App\Core\View::partial('partials/doc_head', ['docTitle' => 'RELEVÉ DE PRISE EN CHARGE', 'docNumber' => $ref, 'docDate' => (string) App\Core\DB::value('SELECT NOW()')]) ?>
  <div style="display:flex;gap:10px;margin-top:12px">
    <div class="box" style="flex:1.3"><b>Organisme payeur</b><br><span style="font-size:15px;font-weight:bold"><?= e($insurer) ?></span></div>
    <div class="box" style="flex:1"><b>Période</b><br><?= e(App\Core\Export::period($from, $to)) ?><br><?= count($st['rows']) ?> facture(s) · <?= (int) $st['patients'] ?> patient(s)</div>
  </div>
  <table class="lines rpc">
    <thead><tr><th>Date</th><th>Facture</th><th>Patient</th><th>Actes / prestations</th><th class="num">Total</th><th class="num">Taux</th><th class="num">Part organisme</th><th class="num">Part patient</th></tr></thead>
    <tbody>
    <?php foreach ($st['rows'] as $r): ?>
      <tr>
        <td><?= e(fdate($r['created_at'], false)) ?></td>
        <td style="white-space:nowrap"><?= e($r['number']) ?></td>
        <td><?= e($r['last_name'] . ' ' . $r['first_name']) ?><br><span class="rpc-acts"><?= e($r['pnum']) ?></span></td>
        <td class="rpc-acts"><?= e((string) $r['acts']) ?></td>
        <td class="num"><?= money($r['subtotal'], false) ?></td>
        <td class="num"><?= e((string) (float) $r['coverage_pct']) ?> %</td>
        <td class="num"><b><?= money($r['coverage_amount'], false) ?></b></td>
        <td class="num"><?= money($r['patient_amount'], false) ?></td>
      </tr>
    <?php endforeach; ?>
    <?php if (!$st['rows']): ?><tr><td colspan="8" style="text-align:center;color:#666">Aucune facture avec prise en charge sur cette période.</td></tr><?php endif; ?>
    </tbody>
  </table>
  <table class="totals" style="width:55%">
    <tr><td>Total des prestations</td><td class="num"><?= money($st['total']) ?></td></tr>
    <tr><td>Parts réglées par les patients</td><td class="num"><?= money($st['patient']) ?></td></tr>
    <tr class="grand"><td>MONTANT DÛ PAR L'ORGANISME</td><td class="num"><?= money($st['coverage']) ?></td></tr>
  </table>
  <p style="margin-top:10px">Arrêté le présent relevé à la somme de <b><?= e(amount_words((float) $st['coverage'])) ?> <?= e(currency()['name']) ?></b> (<?= money($st['coverage']) ?>), au titre des prises en charge accordées aux patients ci-dessus.</p>
  <div class="sign"><div>Pour la clinique<br><br><br>Cachet et signature</div><div style="text-align:right">Pour l'organisme (<?= e($insurer) ?>)<br><br><br>Visa et date de réception</div></div>
  <div class="foot">Document établi par POS Marwa à partir des factures enregistrées (factures annulées exclues). Données de santé : à transmettre au seul organisme concerné (loi n° 2017-28).</div>
</div>
