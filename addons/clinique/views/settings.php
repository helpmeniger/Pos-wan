<ul class="nav nav-tabs mb-3" role="tablist">
  <li class="nav-item"><button class="nav-link active" data-bs-toggle="tab" data-bs-target="#tRep" type="button">Rapport d'activité</button></li>
  <li class="nav-item"><button class="nav-link" data-bs-toggle="tab" data-bs-target="#tActs" type="button">Actes et tarifs</button></li>
  <li class="nav-item"><button class="nav-link" data-bs-toggle="tab" data-bs-target="#tCov" type="button">Prises en charge et gratuités</button></li>
  <li class="nav-item"><button class="nav-link" data-bs-toggle="tab" data-bs-target="#tBeds" type="button">Chambres et lits</button></li>
  <li class="nav-item"><button class="nav-link" data-bs-toggle="tab" data-bs-target="#tAlert" type="button">Seuils d'alerte</button></li>
</ul>
<div class="tab-content">
<div class="tab-pane fade show active" id="tRep">
  <div class="card mb-3"><div class="card-body py-2"><form class="row g-2 align-items-end" method="get">
    <?= App\Core\View::partial('partials/period', ['from' => $from, 'to' => $to]) ?>
    <div class="col-auto"><button class="btn btn-sm btn-primary">Afficher</button></div>
    <?php if (can('reports.export')): ?><div class="col-auto ms-auto"><a class="btn btn-sm btn-outline-success" href="<?= e(query_with(['export' => 'csv'])) ?>"><i class="bi bi-filetype-csv"></i> CSV</a> <a class="btn btn-sm btn-outline-danger" href="<?= e(query_with(['export' => 'pdf'])) ?>"><i class="bi bi-filetype-pdf"></i> PDF</a></div><?php endif; ?>
  </form></div></div>
  <div class="row g-2 mb-3">
    <?php foreach ([['Consultations', $stats['visits']], ['Nouveaux patients', $stats['patients']], ['Hospitalisations / observations', $stats['stays']], ['Facturé', money($stats['billed'])], ['Pris en charge (tiers payant)', money($stats['coverage'])], ['Encaissé', money($stats['cash'])]] as [$l, $n]): ?>
    <div class="col-6 col-md-4 col-xl-2"><div class="card h-100"><div class="card-body py-2"><div class="small text-secondary"><?= e($l) ?></div><div class="fs-5 fw-bold"><?= e((string) $n) ?></div></div></div></div>
    <?php endforeach; ?>
  </div>
  <div class="row g-3">
    <div class="col-lg-6"><div class="card"><div class="card-header">Actes facturés</div><div class="table-responsive"><table class="table table-sm mb-0"><thead><tr><th>Acte</th><th class="num">Qté</th><th class="num">Montant</th></tr></thead><tbody>
      <?php foreach ($byAct as $r): ?><tr><td><?= e($r['label']) ?></td><td class="num"><?= e(qty($r['qty'])) ?></td><td class="num"><?= money($r['total']) ?></td></tr><?php endforeach; ?>
      <?php if (!$byAct): ?><tr><td colspan="3" class="text-secondary text-center">Aucun.</td></tr><?php endif; ?>
    </tbody></table></div></div></div>
    <div class="col-lg-6">
      <div class="card mb-3"><div class="card-header">Consultations terminées par médecin</div><ul class="list-group list-group-flush small"><?php foreach ($byDoctor as $r): ?><li class="list-group-item d-flex"><?= e($r['name']) ?><b class="ms-auto"><?= (int) $r['n'] ?></b></li><?php endforeach; ?><?php if (!$byDoctor): ?><li class="list-group-item text-secondary">Aucune.</li><?php endif; ?></ul></div>
      <div class="card mb-3"><div class="card-header">Diagnostics les plus fréquents</div><ul class="list-group list-group-flush small"><?php foreach ($diag as $r): ?><li class="list-group-item d-flex"><?= e($r['diagnosis']) ?><b class="ms-auto"><?= (int) $r['n'] ?></b></li><?php endforeach; ?><?php if (!$diag): ?><li class="list-group-item text-secondary">Aucun.</li><?php endif; ?></ul></div>
      <div class="card"><div class="card-header">Tiers payants (à réclamer aux organismes)</div><ul class="list-group list-group-flush small"><?php foreach ($byInsurer as $r): ?><li class="list-group-item d-flex"><?= e($r['insurer'] ?? '—') ?><?= !empty($r['coverage_kind']) && $r['coverage_kind'] !== 'assurance' ? ' <span class="badge bg-light text-dark border">' . e(Addons\Clinique\Coverage::KINDS[$r['coverage_kind']] ?? $r['coverage_kind']) . '</span>' : '' ?> (<?= (int) $r['n'] ?> facture(s))<b class="ms-auto"><?= money($r['total']) ?></b></li><?php endforeach; ?><?php if (!$byInsurer): ?><li class="list-group-item text-secondary">Aucun.</li><?php endif; ?></ul></div>
    </div>
  </div>
</div>
<div class="tab-pane fade" id="tActs">
  <form method="post" action="<?= e(url('/clinique/parametres/actes')) ?>"><?= csrf_field() ?>
  <div class="card mb-3"><div class="table-responsive"><table class="table table-sm align-middle mb-0"><thead><tr><th>Catégorie</th><th>Acte</th><th style="width:160px">Prix (<?= e(currency()['symbol']) ?>)</th><th>Actif</th></tr></thead><tbody>
    <?php foreach ($acts as $a): ?><tr><td class="small text-secondary"><?= e($a['category']) ?></td><td><input name="acts[<?= (int) $a['id'] ?>][name]" value="<?= e($a['name']) ?>" class="form-control form-control-sm" maxlength="120" required></td><td><input name="acts[<?= (int) $a['id'] ?>][price]" value="<?= e((string) (float) $a['price']) ?>" class="form-control form-control-sm text-end" inputmode="numeric"></td><td><input type="checkbox" class="form-check-input" name="acts[<?= (int) $a['id'] ?>][active]" value="1"<?= (int) $a['active'] ? ' checked' : '' ?>></td></tr><?php endforeach; ?>
    <tr class="table-light"><td><input name="new_category" class="form-control form-control-sm" placeholder="Catégorie" list="actCats" maxlength="60"><datalist id="actCats"><?php foreach (array_unique(array_column($acts, 'category')) as $c): ?><option value="<?= e($c) ?>"><?php endforeach; ?></datalist></td><td><input name="new_name" class="form-control form-control-sm" placeholder="Nouvel acte" maxlength="120"></td><td><input name="new_price" class="form-control form-control-sm text-end" placeholder="0" inputmode="numeric"></td><td></td></tr>
  </tbody></table></div></div>
  <button class="btn btn-primary"><i class="bi bi-check2"></i> Enregistrer les actes</button>
  </form>
</div>
<div class="tab-pane fade" id="tCov">
  <?php $K = Addons\Clinique\Coverage::KINDS; $actsActive = array_values(array_filter($acts, fn($a) => (int) $a['active'])); $sym = currency()['symbol'];
  $covRow = function (string $n, array $c) use ($K, $actsActive, $sym): string {
      ob_start(); $isNew = !isset($c['id']); $age = isset($c['age_max_months']) && $c['age_max_months'] !== null ? (string) intdiv((int) $c['age_max_months'] + 1, 12) : ''; ?>
    <div class="card mb-2<?= !$isNew && !(int) $c['active'] ? ' opacity-75' : '' ?>"><div class="card-body row g-2">
      <div class="col-md-4"><label class="form-label small mb-0">Nom<?= $isNew ? ' de la nouvelle prise en charge' : '' ?></label><input name="<?= $n ?>[name]" value="<?= e($c['name'] ?? '') ?>" class="form-control form-control-sm" maxlength="100"<?= $isNew ? ' placeholder="ex. CNSS, Mutuelle X, Gratuité…"' : ' required' ?>></div>
      <div class="col-md-3"><label class="form-label small mb-0">Type</label><select name="<?= $n ?>[kind]" class="form-select form-select-sm"><?php foreach ($K as $k => $l): ?><option value="<?= e($k) ?>"<?= ($c['kind'] ?? 'assurance') === $k ? ' selected' : '' ?>><?= e($l) ?></option><?php endforeach; ?></select></div>
      <div class="col-4 col-md-1"><label class="form-label small mb-0">Taux %</label><input name="<?= $n ?>[rate]" value="<?= e(isset($c['rate']) ? (string) (float) $c['rate'] : '100') ?>" class="form-control form-control-sm text-end" inputmode="decimal"></div>
      <div class="col-8 col-md-2"><label class="form-label small mb-0">Plafond / facture (<?= e($sym) ?>)</label><input name="<?= $n ?>[ceiling]" value="<?= e(isset($c['ceiling']) && $c['ceiling'] !== null ? (string) (float) $c['ceiling'] : '') ?>" class="form-control form-control-sm text-end" inputmode="numeric" placeholder="aucun"></div>
      <div class="col-md-2 d-flex align-items-end"><?php if (!$isNew): ?><div class="form-check"><input class="form-check-input" type="checkbox" name="<?= $n ?>[active]" value="1" id="ca-<?= $n ?>"<?= (int) $c['active'] ? ' checked' : '' ?>><label class="form-check-label small" for="ca-<?= $n ?>">Active</label></div><?php endif; ?></div>
      <div class="col-6 col-md-2"><label class="form-label small mb-0">Âge : moins de (ans)</label><input name="<?= $n ?>[age_max_years]" value="<?= e($age) ?>" class="form-control form-control-sm" inputmode="numeric" placeholder="tout âge"></div>
      <div class="col-6 col-md-2"><label class="form-label small mb-0">Réservée aux</label><select name="<?= $n ?>[sex]" class="form-select form-select-sm"><option value="">Tous</option><option value="F"<?= ($c['sex'] ?? '') === 'F' ? ' selected' : '' ?>>Femmes</option><option value="M"<?= ($c['sex'] ?? '') === 'M' ? ' selected' : '' ?>>Hommes</option></select></div>
      <div class="col-md-4"><label class="form-label small mb-0">Justificatif demandé</label><input name="<?= $n ?>[proof]" value="<?= e($c['proof'] ?? '') ?>" class="form-control form-control-sm" maxlength="150" placeholder="ex. carte d'assuré, carnet de santé"></div>
      <div class="col-md-4"><label class="form-label small mb-0">Note</label><input name="<?= $n ?>[note]" value="<?= e($c['note'] ?? '') ?>" class="form-control form-control-sm" maxlength="255"></div>
      <div class="col-12"><div class="small">Actes couverts :
        <div class="form-check form-check-inline ms-2"><input class="form-check-input" type="radio" name="<?= $n ?>[acts_scope]" value="all" id="cs1-<?= $n ?>"<?= ($c['acts_scope'] ?? 'all') !== 'list' ? ' checked' : '' ?>><label class="form-check-label" for="cs1-<?= $n ?>">tous les actes</label></div>
        <div class="form-check form-check-inline"><input class="form-check-input" type="radio" name="<?= $n ?>[acts_scope]" value="list" id="cs2-<?= $n ?>"<?= ($c['acts_scope'] ?? '') === 'list' ? ' checked' : '' ?>><label class="form-check-label" for="cs2-<?= $n ?>">seulement les actes cochés</label></div></div>
        <details class="small"<?= ($c['acts_scope'] ?? '') === 'list' ? ' open' : '' ?>><summary>Choisir les actes (<?= count($c['acts'] ?? []) ?> coché(s))</summary><div class="row g-0 mt-1"><?php foreach ($actsActive as $a): ?>
          <div class="col-md-4"><div class="form-check"><input class="form-check-input" type="checkbox" name="<?= $n ?>[acts][]" value="<?= (int) $a['id'] ?>" id="cx-<?= $n ?>-<?= (int) $a['id'] ?>"<?= in_array((int) $a['id'], $c['acts'] ?? [], true) ? ' checked' : '' ?>><label class="form-check-label" for="cx-<?= $n ?>-<?= (int) $a['id'] ?>"><?= e($a['name']) ?> <span class="text-secondary">(<?= e($a['category']) ?>)</span></label></div></div>
        <?php endforeach; ?></div></details></div>
      <?php if (!$isNew): ?><div class="col-12 small text-secondary"><?= e(Addons\Clinique\Coverage::summary($c)) ?></div><?php endif; ?>
    </div></div>
  <?php return (string) ob_get_clean(); }; ?>
  <form method="post" action="<?= e(url('/clinique/parametres/prises-en-charge')) ?>"><?= csrf_field() ?>
  <div class="alert alert-info small py-2">Les prises en charge proposées à la facturation : assurances, mutuelles, conventions d'employeur, <b>gratuités</b> (ex. enfants de moins de 5 ans, femmes enceintes) et soins offerts aux indigents.
    La part couverte est déduite de la facture, le patient paie le reste ; elle figure dans les <a href="<?= e(url('/clinique/assureurs')) ?>">relevés à réclamer</a> (un relevé par prise en charge). Les conditions (âge, sexe, date de fin des droits du dossier) sont vérifiées à chaque facture.</div>
  <?php foreach ($coverages as $c): ?><?= $covRow('cov[' . (int) $c['id'] . ']', $c) ?><?php endforeach; ?>
  <?php if (!$coverages): ?><div class="text-secondary small mb-2">Aucune prise en charge configurée.</div><?php endif; ?>
  <div class="fw-semibold small mt-3 mb-1">Ajouter une prise en charge</div>
  <?= $covRow('newcov', []) ?>
  <button class="btn btn-primary"><i class="bi bi-check2"></i> Enregistrer les prises en charge</button>
  <div class="small text-secondary mt-2">Une prise en charge désactivée n'est plus proposée ; les factures déjà faites ne changent pas. Les modèles de gratuité fournis sont désactivés : vérifiez taux, actes et conditions selon votre convention avant de les activer.</div>
  </form>
</div>
<div class="tab-pane fade" id="tBeds">
  <form method="post" action="<?= e(url('/clinique/parametres/lits')) ?>"><?= csrf_field() ?>
  <div class="card mb-3"><div class="table-responsive"><table class="table table-sm align-middle mb-0"><thead><tr><th>Salle / chambre</th><th>Lit</th><th style="width:170px">Prix / jour (<?= e(currency()['symbol']) ?>)</th><th>Actif</th></tr></thead><tbody>
    <?php foreach ($beds as $b): ?><tr><td><?= e($b['room']) ?></td><td><?= e($b['name']) ?></td><td><input name="beds[<?= (int) $b['id'] ?>][daily_price]" value="<?= e((string) (float) $b['daily_price']) ?>" class="form-control form-control-sm text-end" inputmode="numeric"></td><td><input type="checkbox" class="form-check-input" name="beds[<?= (int) $b['id'] ?>][active]" value="1"<?= (int) $b['active'] ? ' checked' : '' ?>></td></tr><?php endforeach; ?>
  </tbody></table></div></div>
  <div class="row g-3 mb-3">
    <div class="col-md-5"><div class="card h-100"><div class="card-header">Nouvelle salle / chambre</div><div class="card-body row g-2">
      <div class="col-7"><input name="room_name" class="form-control form-control-sm" placeholder="ex. Chambre 3" maxlength="80"></div>
      <div class="col-5"><input name="ward" class="form-control form-control-sm" placeholder="Service" maxlength="80" list="wards"><datalist id="wards"><?php foreach (array_unique(array_column($rooms, 'ward')) as $w): ?><option value="<?= e($w) ?>"><?php endforeach; ?><option value="Maternité"><option value="Pédiatrie"></datalist></div>
    </div></div></div>
    <div class="col-md-7"><div class="card h-100"><div class="card-header">Nouveau lit</div><div class="card-body row g-2">
      <div class="col-5"><select name="room_id" class="form-select form-select-sm"><option value="">Salle…</option><?php foreach ($rooms as $r): ?><option value="<?= (int) $r['id'] ?>"><?= e($r['name']) ?> (<?= e($r['ward']) ?>)</option><?php endforeach; ?></select></div>
      <div class="col-4"><input name="bed_name" class="form-control form-control-sm" placeholder="ex. Lit 3" maxlength="40"></div>
      <div class="col-3"><input name="daily_price" class="form-control form-control-sm text-end" placeholder="Prix/jour" inputmode="numeric"></div>
    </div></div></div>
  </div>
  <button class="btn btn-primary"><i class="bi bi-check2"></i> Enregistrer chambres et lits</button>
  <div class="small text-secondary mt-2">Un lit désactivé n'est plus proposé à l'admission (l'historique est conservé).</div>
  </form>
</div>
<div class="tab-pane fade" id="tAlert">
  <form method="post" action="<?= e(url('/clinique/parametres/seuils')) ?>" class="card" style="max-width:720px"><?= csrf_field() ?>
  <div class="card-body row g-2">
    <div class="col-12 small text-secondary">Une constante hors de ces limites met le lit en alerte (rouge) sur l'écran de supervision. Valeurs à valider par le médecin responsable.</div>
    <?php foreach (Addons\Clinique\ClinicController::THRESHOLDS as $k => [$label, $def]): ?>
    <div class="col-6 col-md-4"><label class="form-label small mb-0"><?= e($label) ?></label><input name="th[<?= e($k) ?>]" value="<?= e((string) setting('clinique_' . $k, $def)) ?>" class="form-control form-control-sm" inputmode="decimal" required></div>
    <?php endforeach; ?>
  </div>
  <div class="card-footer"><button class="btn btn-primary"><i class="bi bi-check2"></i> Enregistrer les seuils</button></div>
  </form>
</div>
</div>
