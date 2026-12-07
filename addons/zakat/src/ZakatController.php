<?php
declare(strict_types=1);

namespace Addons\Zakat;

use App\Controllers\Controller;
use App\Core\Request;

final class ZakatController extends Controller
{
    public function index(): void
    {
        view('zakat::index', ['title' => 'Zakat al-Mal', 'c' => Zakat::compute(), 'lines' => can('zakat.manage') ? Zakat::lines(false) : Zakat::lines(),
            'calculs' => Zakat::calculs(), 'edit' => (int) Request::query('edit', '0')]);
    }

    public function settings(): void
    {
        $this->attempt(fn() => Zakat::saveSettings($_POST), '/zakat#reglages');
        flash('success', t('Réglages de la zakat enregistrés.'));
        redirect('/zakat');
    }

    public function lineStore(): void
    {
        $this->attempt(fn() => Zakat::saveLine($_POST), '/zakat#elements');
        flash('success', t('Élément ajouté au calcul.'));
        redirect('/zakat#elements');
    }

    public function lineUpdate(int $id): void
    {
        $this->attempt(fn() => Zakat::saveLine($_POST, $id), '/zakat?edit=' . $id . '#elements');
        flash('success', t('Élément modifié.'));
        redirect('/zakat#elements');
    }

    public function constat(): void
    {
        $this->attempt(fn() => Zakat::saveConstat($_POST), '/zakat#tresorerie');
        flash('success', !empty($_POST['effacer']) ? t('Constat retiré : les espèces hors caisse sont de nouveau calculées depuis le début.') : t('Constat des espèces enregistré.'));
        redirect('/zakat#tresorerie');
    }

    public function close(): void
    {
        $id = $this->attempt(fn() => Zakat::close(Request::str('note')), '/zakat');
        flash('success', t('Zakat de l\'année arrêtée.'));
        redirect('/zakat/calculs/' . $id);
    }

    public function show(int $id): void
    {
        $c = $this->attempt(fn() => Zakat::calcul($id), '/zakat');
        view('zakat::calcul', ['title' => 'Zakat ' . $c['number'], 'k' => $c, 'backUrl' => url('/zakat/calculs/' . $id)], Request::query('imprimer') === '1' ? 'layouts/print' : 'layouts/admin');
    }

    public function pay(int $id): void
    {
        $this->attempt(fn() => Zakat::pay($id, $_POST), '/zakat/calculs/' . $id);
        flash('success', t('Versement de zakat enregistré.'));
        redirect('/zakat/calculs/' . $id);
    }

    public function cancelPayment(int $id): void
    {
        $calc = (int) \App\Core\DB::value('SELECT calcul_id FROM zakat_versements WHERE id = ?', [$id]);
        $this->attempt(fn() => Zakat::cancelPayment($id, Request::str('reason')), '/zakat/calculs/' . $calc);
        flash('success', t('Versement annulé.'));
        redirect('/zakat/calculs/' . $calc);
    }
}
