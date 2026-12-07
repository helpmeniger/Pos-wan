<?php
/** Routes du module Marwa Zakat al-Mal (chargées seulement si le module est actif). @var App\Core\Router $router */
use Addons\Zakat\ZakatController as Z;

$router->get('/zakat', [Z::class, 'index'], 'zakat.view');
$router->post('/zakat/reglages', [Z::class, 'settings'], 'zakat.manage');
$router->post('/zakat/elements', [Z::class, 'lineStore'], 'zakat.manage');
$router->post('/zakat/elements/{id}', [Z::class, 'lineUpdate'], 'zakat.manage');
$router->post('/zakat/arreter', [Z::class, 'close'], 'zakat.manage');
$router->get('/zakat/calculs/{id}', [Z::class, 'show'], 'zakat.view');
$router->post('/zakat/calculs/{id}/versements', [Z::class, 'pay'], 'zakat.manage');
$router->post('/zakat/versements/{id}/annuler', [Z::class, 'cancelPayment'], 'zakat.manage');
$router->post('/zakat/constat', [Z::class, 'constat'], 'zakat.manage');
