<?php use Addons\Zakat\Zakat as Z;
$s = $c['settings'];
$manage = can('zakat.manage');
$d = fn(?string $ymd) => $ymd ? date('d/m/Y', strtotime($ymd)) : '—';
$etats = [
    'reglages' => ['secondary', 'bi-gear', 'Réglages à compléter', 'Indiquez le début de votre année de zakat (hawl) et le prix du gramme d\'or ou d\'argent du jour : sans eux, le nisab ne peut pas être vérifié.'],
    'sous_nisab' => ['info', 'bi-info-circle', 'Sous le nisab', 'L\'assiette est inférieure au nisab : aucune zakat n\'est due sur ces biens pour l\'instant.'],
    'en_cours' => ['primary', 'bi-hourglass-split', 'Hawl en cours', 'Le nisab est atteint. La zakat sera due à la fin du hawl : le montant ci-dessous est une estimation au jour d\'aujourd\'hui, recalculée à chaque ouverture de cette page. Il est permis de l\'avancer.'],
    'due' => ['success', 'bi-check-circle', 'Zakat due', 'Le hawl est achevé et le nisab est atteint : la zakat est due. Arrêtez le calcul pour garder la trace et enregistrer les versements.'],
];
[$col, $ic, $lib, $expl] = $etats[$c['etat']];
$section = function (string $title, string $icon, array $rows, float $total, string $sign = '') {
    echo '<tr class="table-light"><th colspan="2"><i class="bi ' . e($icon) . '"></i> ' . e(t($title)) . '</th><th class="text-end text-nowrap">' . $sign . money($total) . '</th></tr>';
    foreach ($rows as [$label, $amount, $origin]) {
        echo '<tr><td class="ps-4">' . e($label) . '</td><td class="small text-secondary">' . e(t($origin)) . '</td><td class="text-end text-nowrap' . ($amount < 0 ? ' text-danger' : '') . '">' . money($amount) . '</td></tr>';
    }
};
$editLine = $edit ? (array_values(array_filter($lines, fn($l) => (int) $l['id'] === $edit))[0] ?? null) : null;
?>
<div class="row g-3 mb-3">
  <div class="col-lg-5"><div class="card h-100 border-<?= $col ?>" style="border-width:2px"><div class="card-body">
    <div class="d-flex align-items-center gap-2 mb-1"><span class="badge text-bg-<?= $col ?>"><i class="bi <?= $ic ?>"></i> <?= e(t($lib)) ?></span><span class="small text-secondary ms-auto"><?= $d($c['date']) ?><?= $c['hijri'] ? ' · ' . e($c['hijri']) : '' ?></span></div>
    <div class="small text-secondary"><?= e(t('Zakat al-Mal du commerce')) ?></div>
    <div class="display-6 fw-bold" style="color:#0f766e"><?= money($c['zakat']) ?></div>
    <div class="small"><?= e(t('Assiette')) ?> <b><?= money($c['base']) ?></b> × <?= rtrim(rtrim(number_format($c['rate'] * 100, 3, ',', ''), '0'), ',') ?> %<?php if ($c['nisab'] !== null): ?> · <?= e(t('nisab')) ?> <b><?= money($c['nisab']) ?></b> (<?= (int) Z::GRAMMES[$s['nisab_base']] ?> g <?= $s['nisab_base'] === 'or' ? e(t('d\'or')) : e(t('d\'argent')) ?>)<?php endif; ?></div>
    <p class="small mb-0 mt-2"><?= e(t($expl)) ?></p>
  </div></div></div>
  <div class="col-lg-4"><div class="card h-100"><div class="card-body">
    <div class="fw-semibold mb-1"><i class="bi bi-moon-stars"></i> <?= e(t('Année de zakat (hawl)')) ?> — <?= $s['annee'] === 'lunaire' ? e(t('lunaire')) : e(t('solaire')) ?></div>
    <?php if ($c['hawl_start']): ?>
    <div class="small"><?= e(t('Début')) ?> : <b><?= $d($c['hawl_start']) ?></b> <span class="text-secondary"><?= e($c['hawl_start_hijri']) ?></span></div>
    <div class="small"><?= e(t('Fin')) ?> : <b><?= $d($c['hawl_end']) ?></b> <span class="text-secondary"><?= e($c['hawl_end_hijri']) ?></span></div>
    <?php if ($c['days_left'] !== null): $elapsed = max(0, min(100, 100 - $c['days_left'] / max(1, (strtotime($c['hawl_end']) - strtotime($c['hawl_start'])) / 86400) * 100)); ?>
    <div class="progress my-2" style="height:8px"><div class="progress-bar" style="width:<?= round($elapsed) ?>%;background:#0f766e"></div></div>
    <div class="small"><?= $c['days_left'] > 0 ? e(t('Encore')) . ' <b>' . (int) $c['days_left'] . '</b> ' . e(t('jour(s)')) : '<b class="text-success">' . e(t('Hawl achevé')) . '</b>' ?></div>
    <?php endif; else: ?>
    <div class="small text-secondary"><?= e(t('Date de début non indiquée.')) ?></div>
    <?php endif; ?>
  </div></div></div>
  <div class="col-lg-3 d-flex flex-column gap-2 justify-content-center">
    <?php if ($manage): ?>
    <form method="post" action="<?= e(url('/zakat/arreter')) ?>" onsubmit="return confirm(<?= e(json_encode(t('Arrêter la zakat de cette année avec les montants affichés ? Le calcul est conservé tel quel et le hawl suivant commence à la fin de celui-ci.'))) ?>)"><?= csrf_field() ?>
      <input name="note" class="form-control form-control-sm mb-1" maxlength="255" placeholder="<?= e(t('Note (facultative)')) ?>">
      <button class="btn btn-success w-100" <?= $c['etat'] === 'reglages' ? 'disabled' : '' ?>><i class="bi bi-lock"></i> <?= e(t('Arrêter la zakat de l\'année')) ?></button>
    </form>
    <a class="btn btn-outline-secondary" href="#reglages"><i class="bi bi-sliders"></i> <?= e(t('Réglages')) ?></a>
    <?php endif; ?>
    <a class="btn btn-outline-secondary" href="#historique"><i class="bi bi-clock-history"></i> <?= e(t('Années précédentes')) ?></a>
  </div>
</div>

<?php if ($c['price_old']): ?><div class="alert alert-warning py-2"><i class="bi bi-exclamation-triangle"></i> <?= e(t('Le prix du gramme date du')) ?> <?= $d($s['prix_date']) ?> : <?= e(t('mettez-le à jour (bijoutier, banque) : le nisab en dépend.')) ?></div><?php endif; ?>
<?php if ($c['riba'] > 0): ?><div class="alert alert-danger py-2"><i class="bi bi-slash-circle"></i> <?= e(t('Intérêts bancaires (riba) reçus depuis le début du hawl')) ?> : <b><?= money($c['riba']) ?></b>. <?= e(t('Ils ne sont pas une richesse licite : ils sont retirés de l\'assiette et doivent être donnés en totalité (œuvres d\'utilité publique), sans compter cela comme zakat ni comme aumône.')) ?></div><?php endif; ?>


<div class="row g-3">
  <div class="col-xl-8">
    <div class="card mb-3"><div class="card-header fw-semibold"><i class="bi bi-calculator"></i> <?= e(t('Calcul de l\'assiette (au jour d\'aujourd\'hui)')) ?></div>
    <div class="table-responsive"><table class="table table-sm align-middle mb-0">
      <?php $section('1. Liquidités', 'bi-cash-coin', $c['liq'], $c['liquidites'] + $c['riba']); ?>
      <?php if ($c['riba'] > 0): ?><tr><td class="ps-4"><?= e(t('Intérêts (riba) retirés')) ?></td><td class="small text-secondary"><?= e(t('À donner en totalité')) ?></td><td class="text-end text-danger">−<?= money($c['riba']) ?></td></tr><?php endif; ?>
      <?php $section('2. Marchandises destinées à la vente', 'bi-box-seam', $c['mar'], $c['marchandises']); ?>
      <?php $section('3. Créances à recevoir', 'bi-person-lines-fill', $c['cre'], $c['creances']); ?>
      <tr class="fw-semibold"><td colspan="2"><?= e(t('Total des biens soumis (1 + 2 + 3)')) ?></td><td class="text-end"><?= money($c['actifs']) ?></td></tr>
      <?php $section('4. Dettes exigibles (déduites)', 'bi-dash-circle', $c['dts'], $c['dettes'], '−'); ?>
      <tr class="fw-bold" style="background:#ccfbf1"><td colspan="2"><?= e(t('Assiette de la zakat')) ?></td><td class="text-end"><?= money($c['base']) ?></td></tr>
      <tr><td colspan="2"><?= e(t('Nisab')) ?> <?= $c['nisab'] !== null ? '(' . (int) Z::GRAMMES[$s['nisab_base']] . ' g × ' . money($c['gram']) . ')' : '' ?></td><td class="text-end"><?= $c['nisab'] !== null ? money($c['nisab']) : '<span class="text-secondary">' . e(t('prix à indiquer')) . '</span>' ?></td></tr>
      <tr class="fw-bold"><td colspan="2"><?= e(t('Zakat')) ?> = <?= e(t('assiette')) ?> × <?= rtrim(rtrim(number_format($c['rate'] * 100, 3, ',', ''), '0'), ',') ?> % <?= $c['reached'] === false ? '(' . e(t('sous le nisab : rien n\'est dû')) . ')' : '' ?></td><td class="text-end fs-5" style="color:#0f766e"><?= money($c['zakat']) ?></td></tr>
    </table></div>
    <?php if ($c['immobilisations']): ?><div class="card-footer small text-secondary"><i class="bi bi-building"></i> <?= e(t('Biens d\'exploitation, non soumis à la zakat')) ?> : <?= implode(', ', array_map(fn($l) => e($l['label']) . ' (' . money($l['amount']) . ')', $c['immobilisations'])) ?></div><?php endif; ?>
    </div>

    <?php if ($c['doubtful']): ?>
    <details class="card mb-3"><summary class="card-header"><?= e(t('Créances douteuses')) ?> (<?= count($c['doubtful']) ?>) — <?= $s['inclure_douteuses'] ? e(t('comptées')) : e(t('non comptées')) ?></summary>
      <div class="table-responsive"><table class="table table-sm mb-0 small"><thead><tr><th><?= e(t('Client')) ?></th><th><?= e(t('Dernier mouvement')) ?></th><th class="text-end"><?= e(t('Doit')) ?></th></tr></thead><tbody>
      <?php foreach ($c['doubtful'] as $x): ?><tr><td><?= e($x['name']) ?></td><td><?= $d($x['last']) ?></td><td class="text-end"><?= money($x['balance']) ?></td></tr><?php endforeach; ?>
      </tbody></table></div>
      <div class="card-body small text-secondary py-2"><?= e(t('Selon l\'école malikite, une créance dont le recouvrement est incertain ne paie la zakat qu\'une fois encaissée (pour une seule année).')) ?></div>
    </details>
    <?php endif; ?>

    <?php $tr = $c['tresorerie']; ?>
    <div class="card mb-3" id="tresorerie"><div class="card-header fw-semibold d-flex flex-wrap gap-2 align-items-center"><span><i class="bi bi-safe2"></i> <?= e(t('Trésorerie lue dans POS Marwa')) ?></span>
      <span class="badge text-bg-light border ms-auto"><?= $tr['mode'] === 'sessions' ? e(t('Caisses avec ouverture et clôture')) : e(t('Ventes sans ouverture de caisse')) ?><?= $tr['mixed'] ? ' + ' . e(t('anciennes opérations de l\'autre mode')) : '' ?></span></div>
      <div class="card-body small">
        <p class="mb-2 text-secondary"><?= e(t('Lecture seule : le module ne crée, n\'ouvre ni ne clôture aucune caisse. Il additionne ce que POS Marwa a enregistré')) ?> — <?= (int) $tr['open'] ?> <?= e(t('caisse(s) ouverte(s)')) ?>, <?= (int) $tr['closed'] ?> <?= e(t('clôture(s)')) ?>, <?= (int) $tr['no_session'] ?> <?= e(t('opération(s) en espèces sans session')) ?>. <?= e(t('Un virement entre vos comptes, un versement ou une sortie de caisse déplace l\'argent sans le compter deux fois.')) ?></p>
        <table class="table table-sm mb-2"><thead><tr><th colspan="2"><?= e(t('Espèces gardées hors des caisses, pas encore déposées')) ?></th></tr></thead><tbody>
          <?php foreach ($tr['detail'] as [$l, $v]): ?><tr><td><?= e(t($l)) ?></td><td class="text-end text-nowrap <?= $v < 0 ? 'text-danger' : '' ?>"><?= ($v > 0 ? '+' : '') . money($v) ?></td></tr><?php endforeach; ?>
          <tr class="fw-semibold"><td><?= e(t('Total compté')) ?></td><td class="text-end text-nowrap"><?= money($tr['hors']) ?></td></tr>
        </tbody></table>
        <?php foreach ($tr['warnings'] as $w): ?><div class="alert alert-warning py-1 px-2 mb-1"><i class="bi bi-exclamation-triangle"></i> <?= e(t($w)) ?></div><?php endforeach; ?>
        <?php if ($tr['missing']): ?>
        <div class="fw-semibold mt-2"><i class="bi bi-question-circle text-danger"></i> <?= e(t('Données que POS Marwa ne peut pas fournir')) ?></div>
        <ul class="mb-1"><?php foreach ($tr['missing'] as [$what, $why]): ?><li><b><?= e(t($what)) ?></b> : <?= e(t($why)) ?></li><?php endforeach; ?></ul>
        <div class="text-secondary"><?= e(t('Elles ne sont pas comptées. Déclarez seulement les soldes réels absents de POS Marwa dans « Ce que POS Marwa ne connaît pas ».')) ?></div>
        <?php endif; ?>
        <?php if ($manage): ?>
        <form method="post" action="<?= e(url('/zakat/constat')) ?>" class="row g-2 align-items-end mt-2 border-top pt-2"><?= csrf_field() ?>
          <div class="col-12 text-secondary"><?= e(t('Facultatif — si de l\'argent est sorti du commerce sans être enregistré : comptez les espèces réellement détenues hors des caisses (coffre de la boutique, argent gardé par le propriétaire non suivi dans Banques et coffres). Le calcul repartira de ce montant ; les caisses ne sont pas touchées.')) ?></div>
          <?php if ($tr['constat']): ?><div class="col-12"><?= e(t('Constat actuel')) ?> : <b><?= money($tr['constat']['amount']) ?></b> <?= e(t('le')) ?> <?= date('d/m/Y H:i', strtotime($tr['constat']['at'])) ?></div><?php endif; ?>
          <div class="col-sm-6"><input name="amount" class="form-control form-control-sm text-end" inputmode="decimal" placeholder="<?= e(t('Espèces comptées hors caisse')) ?>"></div>
          <div class="col-sm-3"><button class="btn btn-sm btn-outline-primary w-100"><i class="bi bi-check2"></i> <?= e(t('Enregistrer le constat')) ?></button></div>
          <?php if ($tr['constat']): ?><div class="col-sm-3"><button name="effacer" value="1" class="btn btn-sm btn-outline-secondary w-100" formnovalidate><?= e(t('Retirer le constat')) ?></button></div><?php endif; ?>
        </form>
        <?php endif; ?>
      </div></div>

    <div class="card mb-3" id="elements"><div class="card-header fw-semibold"><i class="bi bi-pencil-square"></i> <?= e(t('Ce que POS Marwa ne connaît pas')) ?></div>
      <div class="card-body small text-secondary pb-0"><?= e(t('Ajoutez ici seulement les biens et dettes du commerce absents de POS Marwa (jamais une caisse ni un compte déjà suivi : il serait compté deux fois). Ils sont repris dans chaque calcul tant qu\'ils sont actifs : mettez leur montant à jour avant d\'arrêter la zakat.')) ?></div>
      <div class="table-responsive"><table class="table table-sm align-middle mb-0 small"><thead><tr><th><?= e(t('Genre')) ?></th><th><?= e(t('Libellé')) ?></th><th class="text-end"><?= e(t('Montant')) ?></th><th></th></tr></thead><tbody>
      <?php foreach ($lines as $l): ?><tr class="<?= (int) $l['active'] ? '' : 'opacity-50' ?>"><td><?= e(t(explode(' (', Z::GENRES[$l['kind']])[0])) ?></td><td><?= e($l['label']) ?><?= $l['note'] ? '<div class="text-secondary">' . e($l['note']) . '</div>' : '' ?><?= (int) $l['active'] ? '' : ' · ' . e(t('inactif')) ?></td><td class="text-end"><?= money($l['amount']) ?></td>
        <td class="text-end"><?php if ($manage): ?><a class="btn btn-sm btn-outline-secondary" href="<?= e(url('/zakat', ['edit' => $l['id']])) ?>#elements"><i class="bi bi-pencil"></i></a><?php endif; ?></td></tr><?php endforeach; ?>
      <?php if (!$lines): ?><tr><td colspan="4" class="text-center text-secondary py-2"><?= e(t('Aucun élément saisi.')) ?></td></tr><?php endif; ?>
      </tbody></table></div>
      <?php if ($manage): ?>
      <form method="post" action="<?= e(url($editLine ? '/zakat/elements/' . $editLine['id'] : '/zakat/elements')) ?>" class="card-body row g-2"><?= csrf_field() ?>
        <div class="col-12 fw-semibold small"><?= e($editLine ? t('Modifier l\'élément') : t('Ajouter un élément')) ?></div>
        <div class="col-md-4"><select name="kind" class="form-select form-select-sm" required><?php foreach (Z::GENRES as $k => $g): ?><option value="<?= e($k) ?>" <?= ($editLine['kind'] ?? '') === $k ? 'selected' : '' ?>><?= e(t($g)) ?></option><?php endforeach; ?></select></div>
        <div class="col-md-4"><input name="label" class="form-control form-control-sm" maxlength="150" required placeholder="<?= e(t('Libellé, ex. Épargne du commerce à la BIA')) ?>" value="<?= e($editLine['label'] ?? '') ?>"></div>
        <div class="col-md-2"><input name="amount" class="form-control form-control-sm text-end" inputmode="decimal" required placeholder="<?= e(t('Montant')) ?>" value="<?= e(isset($editLine['amount']) ? (string) (float) $editLine['amount'] : '') ?>"></div>
        <div class="col-md-2"><button class="btn btn-sm btn-primary w-100"><i class="bi bi-check2"></i> <?= e(t('Enregistrer')) ?></button></div>
        <div class="col-md-8"><input name="note" class="form-control form-control-sm" maxlength="255" placeholder="<?= e(t('Note (facultative)')) ?>" value="<?= e($editLine['note'] ?? '') ?>"></div>
        <?php if ($editLine): ?><div class="col-md-4 small"><label><input type="checkbox" name="active" value="1" <?= (int) $editLine['active'] ? 'checked' : '' ?>> <?= e(t('Compté dans le calcul')) ?></label> · <a href="<?= e(url('/zakat')) ?>#elements"><?= e(t('Annuler')) ?></a></div><?php endif; ?>
      </form>
      <?php endif; ?>
    </div>
  </div>

  <div class="col-xl-4">
    <div class="card mb-3"><div class="card-header fw-semibold"><i class="bi bi-arrow-left-right"></i> <?= e(t('Entrées et sorties depuis le début du hawl')) ?></div>
      <div class="card-body small">
        <div class="text-secondary mb-2"><?= $d($c['flux']['from']) ?> → <?= $d($c['flux']['to']) ?></div>
        <table class="table table-sm mb-2">
          <tr><td><?= e(t('Capital au début')) ?></td><td class="text-end fw-semibold"><?= $c['capital'] ? money($c['capital']['amount']) : '—' ?></td></tr>
          <tr><td class="text-success"><?= e(t('Entrées')) ?> : <?= e(t('ventes')) ?> (<?= (int) $c['flux']['ventes_n'] ?>) <?= e(t('moins retours')) ?></td><td class="text-end text-success">+<?= money($c['flux']['ca']) ?></td></tr>
          <tr><td class="text-success"><?= e(t('Entrées')) ?> : <?= e(t('autres recettes')) ?></td><td class="text-end text-success">+<?= money($c['flux']['recettes']) ?></td></tr>
          <tr><td class="text-danger"><?= e(t('Sorties')) ?> : <?= e(t('achats reçus')) ?></td><td class="text-end text-danger">−<?= money($c['flux']['achats']) ?></td></tr>
          <tr><td class="text-danger"><?= e(t('Sorties')) ?> : <?= e(t('dépenses')) ?></td><td class="text-end text-danger">−<?= money($c['flux']['depenses']) ?></td></tr>
          <tr class="fw-semibold"><td><?= e(t('Ce qui reste (assiette aujourd\'hui)')) ?></td><td class="text-end"><?= money($c['base']) ?></td></tr>
          <?php if ($c['capital']): $var = $c['base'] - $c['capital']['amount']; ?><tr><td><?= e(t('Variation du capital')) ?></td><td class="text-end text-nowrap <?= $var < 0 ? 'text-danger' : 'text-success' ?>"><?= ($var >= 0 ? '+' : '') . money($var) ?></td></tr><?php endif; ?>
        </table>
        <div class="text-secondary"><?= $c['capital'] ? e(t($c['capital']['source'])) . '. ' : e(t('Capital du début : indiquez-le dans les réglages pour la première année.')) . ' ' ?><?= e(t('Marge brute sur les ventes')) ?> : <?= money($c['flux']['marge']) ?>. <?= e(t('Zakat déjà versée sur la période')) ?> : <?= money($c['flux']['zakat_versee']) ?>.</div>
        <div class="alert alert-light border small mt-2 mb-0 py-2"><i class="bi bi-info-circle"></i> <?= e(t('La zakat ne se calcule pas sur le chiffre d\'affaires ni sur les entrées : elle porte sur ce que vous possédez au terme de l\'année (argent, marchandises, créances) après déduction de ce que vous devez. Ces chiffres expliquent comment votre capital a évolué.')) ?></div>
      </div></div>

    <?php if ($manage): ?>
    <div class="card mb-3" id="reglages"><div class="card-header fw-semibold"><i class="bi bi-sliders"></i> <?= e(t('Réglages')) ?></div>
      <form method="post" action="<?= e(url('/zakat/reglages')) ?>" class="card-body row g-2 small"><?= csrf_field() ?>
        <div class="col-12"><label class="form-label required"><?= e(t('Début de l\'année de zakat (hawl)')) ?></label><input type="date" name="debut_hawl" class="form-control form-control-sm" required max="<?= date('Y-m-d') ?>" value="<?= e($s['debut_hawl']) ?>">
          <div class="form-text"><?= e(t('Le jour où les biens du commerce ont atteint le nisab, ou la date habituelle de votre zakat (ex. 1er ramadan). Elle s\'avance ensuite d\'une année à chaque calcul arrêté.')) ?></div></div>
        <div class="col-6"><label class="form-label"><?= e(t('Année comptée')) ?></label><select name="annee" class="form-select form-select-sm"><option value="lunaire" <?= $s['annee'] === 'lunaire' ? 'selected' : '' ?>><?= e(t('Lunaire (hégire) — 2,5 %')) ?></option><option value="solaire" <?= $s['annee'] === 'solaire' ? 'selected' : '' ?>><?= e(t('Solaire — 2,577 %')) ?></option></select></div>
        <div class="col-6"><label class="form-label"><?= e(t('Nisab')) ?></label><select name="nisab_base" class="form-select form-select-sm"><option value="or" <?= $s['nisab_base'] === 'or' ? 'selected' : '' ?>><?= e(t('Or : 85 g')) ?></option><option value="argent" <?= $s['nisab_base'] === 'argent' ? 'selected' : '' ?>><?= e(t('Argent : 595 g')) ?></option></select></div>
        <div class="col-6"><label class="form-label"><?= e(t('Prix d\'1 g d\'or (24 carats)')) ?></label><input name="prix_or_g" class="form-control form-control-sm text-end" inputmode="decimal" value="<?= $s['prix_or_g'] ? e((string) $s['prix_or_g']) : '' ?>"></div>
        <div class="col-6"><label class="form-label"><?= e(t('Prix d\'1 g d\'argent')) ?></label><input name="prix_argent_g" class="form-control form-control-sm text-end" inputmode="decimal" value="<?= $s['prix_argent_g'] ? e((string) $s['prix_argent_g']) : '' ?>"></div>
        <div class="col-12 form-text mt-0"><?= e(t('Prix du jour chez un bijoutier ou à la banque')) ?><?= $s['prix_date'] ? ' — ' . e(t('relevé le')) . ' ' . $d($s['prix_date']) : '' ?>. <?= e(t('Le nisab de l\'argent, plus bas, fait payer la zakat à davantage de commerces : il est préféré par de nombreux savants pour le bien des pauvres.')) ?></div>
        <div class="col-12"><label class="form-label"><?= e(t('Valeur des marchandises')) ?></label><select name="valeur_stock" class="form-select form-select-sm"><?php foreach (Z::VALEURS_STOCK as $k => $l): ?><option value="<?= e($k) ?>" <?= $s['valeur_stock'] === $k ? 'selected' : '' ?>><?= e(t($l)) ?></option><?php endforeach; ?></select>
          <div class="form-text"><?= e(t('Les marchandises sont estimées au prix auquel elles se vendraient le jour du calcul (avis des écoles, dont l\'école malikite pour le commerçant qui vend en continu).')) ?></div></div>
        <div class="col-6"><label class="form-label"><?= e(t('Créance douteuse après (jours)')) ?></label><input type="number" name="douteuses_jours" min="30" max="3650" class="form-control form-control-sm" value="<?= (int) $s['douteuses_jours'] ?>"></div>
        <div class="col-6 d-flex align-items-end"><label><input type="checkbox" name="inclure_douteuses" value="1" <?= $s['inclure_douteuses'] ? 'checked' : '' ?>> <?= e(t('Compter aussi les créances douteuses')) ?></label></div>
        <div class="col-12"><label class="form-label"><?= e(t('Capital au début (première année seulement)')) ?></label><input name="capital_initial" class="form-control form-control-sm text-end" inputmode="decimal" value="<?= $s['capital_initial'] !== null ? e((string) $s['capital_initial']) : '' ?>"></div>
        <div class="col-12"><button class="btn btn-primary btn-sm w-100"><i class="bi bi-check2"></i> <?= e(t('Enregistrer les réglages')) ?></button></div>
      </form></div>
    <?php endif; ?>
  </div>
</div>

<div class="card mt-3" id="historique"><div class="card-header fw-semibold"><i class="bi bi-clock-history"></i> <?= e(t('Zakat arrêtées')) ?></div>
  <div class="table-responsive"><table class="table table-sm align-middle mb-0 small"><thead><tr><th>N°</th><th><?= e(t('Date')) ?></th><th><?= e(t('Hawl')) ?></th><th class="text-end"><?= e(t('Assiette')) ?></th><th class="text-end"><?= e(t('Zakat due')) ?></th><th class="text-end"><?= e(t('Versé')) ?></th><th class="text-end"><?= e(t('Reste')) ?></th></tr></thead><tbody>
  <?php foreach ($calculs as $k): $rest = max(0, (float) $k['zakat_due'] - (float) $k['paid']); ?>
    <tr><td><a href="<?= e(url('/zakat/calculs/' . $k['id'])) ?>"><?= e($k['number']) ?></a></td><td><?= $d($k['calc_date']) ?></td><td><?= $d($k['hawl_start']) ?> → <?= $d($k['hawl_end']) ?></td>
      <td class="text-end"><?= money($k['base']) ?></td><td class="text-end fw-semibold"><?= money($k['zakat_due']) ?></td><td class="text-end"><?= money($k['paid']) ?></td><td class="text-end <?= $rest > 0 ? 'text-danger fw-semibold' : 'text-success' ?>"><?= money($rest) ?></td></tr>
  <?php endforeach; ?>
  <?php if (!$calculs): ?><tr><td colspan="7" class="text-center text-secondary py-3"><?= e(t('Aucune zakat arrêtée pour l\'instant.')) ?></td></tr><?php endif; ?>
  </tbody></table></div></div>

<p class="small text-secondary mt-3 mb-0"><i class="bi bi-book"></i> <?= e(t('Calcul selon l\'avis majoritaire des écoles juridiques (dont l\'école malikite) pour la zakat des marchandises. Il dépend des données saisies dans POS Marwa et dans cette page : vérifiez-les. En cas de situation particulière (associés, dettes à long terme, biens personnels, bétail, récoltes), demandez l\'avis d\'un savant ou d\'un imam de confiance.')) ?></p>
