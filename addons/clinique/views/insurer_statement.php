<?php /** Relevés des prises en charge par organisme. Variables : $insurer, $insurers, $from, $to, $st */
$q = ['insurer' => $insurer, 'from' => $from, 'to' => $to]; ?>
<div class="card mb-3"><div class="card-body">
  <form method="get" class="row g-2 align-items-end">
    <div class="col-auto"><label class="form-label small mb-0">Organisme (assurance, mutuelle)</label>
      <select name="insurer" class="form-select form-select-sm" style="min-width:220px" <?= $insurers ? '' : 'disabled' ?>>
        <?php foreach ($insurers as $i): ?><option value="<?= e($i) ?>" <?= $i === $insurer ? 'selected' : '' ?>><?= e($i) ?></option><?php endforeach; ?>
        <?php if (!$insurers): ?><option>Aucun organisme facturé</option><?php endif; ?>
      </select></div>
    <?= App\Core\View::partial('partials/period', ['from' => $from, 'to' => $to]) ?>
    <div class="col-auto"><button class="btn btn-sm btn-primary"><i class="bi bi-funnel"></i> Afficher</button></div>
  </form>
</div></div>

<?php if ($insurer === ''): ?>
  <div class="alert alert-info">Aucune facture avec prise en charge pour l'instant. Le taux et l'organisme se saisissent dans le dossier du patient ; chaque facture du patient en tient compte.</div>
<?php else: ?>
<div class="row g-2 mb-3">
  <div class="col-6 col-lg-3"><div class="card"><div class="card-body py-2"><div class="small text-secondary">Factures</div><div class="fs-4 fw-bold"><?= count($st['rows']) ?></div><div class="small text-secondary"><?= (int) $st['patients'] ?> patient(s)</div></div></div></div>
  <div class="col-6 col-lg-3"><div class="card"><div class="card-body py-2"><div class="small text-secondary">Total des prestations</div><div class="fs-4 fw-bold"><?= money($st['total']) ?></div></div></div></div>
  <div class="col-6 col-lg-3"><div class="card"><div class="card-body py-2"><div class="small text-secondary">Parts des patients</div><div class="fs-4 fw-bold"><?= money($st['patient']) ?></div></div></div></div>
  <div class="col-6 col-lg-3"><div class="card border-success"><div class="card-body py-2"><div class="small text-success">Dû par <?= e($insurer) ?></div><div class="fs-4 fw-bold text-success"><?= money($st['coverage']) ?></div></div></div></div>
</div>
<div class="card"><div class="card-header d-flex flex-wrap gap-2 align-items-center">
  <span class="fw-semibold"><i class="bi bi-shield-check"></i> <?= e($insurer) ?> · <?= e(App\Core\Export::period($from, $to)) ?></span>
  <span class="ms-auto d-flex gap-1">
    <a class="btn btn-sm btn-primary" href="<?= e(url('/clinique/assureurs/imprimer', $q)) ?>" data-no-progress><i class="bi bi-printer"></i> Relevé A4</a>
    <?php if (can('reports.export')): ?>
      <a class="btn btn-sm btn-outline-danger" href="<?= e(url('/clinique/assureurs', $q + ['export' => 'pdf'])) ?>" data-no-progress><i class="bi bi-filetype-pdf"></i> PDF</a>
      <a class="btn btn-sm btn-outline-success" href="<?= e(url('/clinique/assureurs', $q + ['export' => 'csv'])) ?>" data-no-progress><i class="bi bi-filetype-csv"></i> Excel (CSV)</a>
    <?php endif; ?>
  </span>
</div>
<div class="table-responsive"><table class="table table-hover align-middle mb-0">
  <thead><tr><th>Date</th><th>Facture</th><th>Patient</th><th>Actes</th><th class="num">Total</th><th class="num">Taux</th><th class="num">Part organisme</th><th class="num">Part patient</th></tr></thead>
  <tbody>
  <?php foreach ($st['rows'] as $r): ?>
    <tr>
      <td class="small"><?= e(fdate($r['created_at'])) ?></td>
      <td><a href="<?= e(url('/clinique/factures/' . $r['id'])) ?>"><?= e($r['number']) ?></a></td>
      <td><?= e($r['last_name'] . ' ' . $r['first_name']) ?><br><small class="text-secondary"><?= e($r['pnum']) ?></small></td>
      <td class="small"><?= e((string) $r['acts']) ?></td>
      <td class="num"><?= money($r['subtotal']) ?></td>
      <td class="num"><?= e((string) (float) $r['coverage_pct']) ?> %</td>
      <td class="num fw-semibold text-success"><?= money($r['coverage_amount']) ?></td>
      <td class="num"><?= money($r['patient_amount']) ?></td>
    </tr>
  <?php endforeach; ?>
  <?php if (!$st['rows']): ?><tr><td colspan="8" class="text-secondary text-center py-4">Aucune facture pour cet organisme sur cette période.</td></tr><?php endif; ?>
  </tbody>
</table></div></div>
<?php endif; ?>
