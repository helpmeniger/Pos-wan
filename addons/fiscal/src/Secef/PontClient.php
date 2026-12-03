<?php
declare(strict_types=1);

namespace Addons\Fiscal\Secef;

/**
 * Client du pont MARWA SECEF (service Node.js + Playwright sur CET ordinateur, 127.0.0.1).
 * Authentification : jeton partagé (en-tête X-Pont-Jeton). Les identifiants e-SECeF ne sont envoyés au pont
 * que dans le corps des requêtes qui en ont besoin ; ils ne sont jamais journalisés (voir redact()).
 */
final class PontClient
{
    public function __construct(private string $base, private string $jeton)
    {
    }

    /** @return array{ok: bool, status: int, data: array, error: ?string} */
    public function call(string $method, string $path, ?array $body = null, int $timeout = 30): array
    {
        $url = rtrim($this->base, '/') . $path;
        $host = parse_url($url, PHP_URL_HOST);
        if (!in_array($host, ['127.0.0.1', 'localhost', '::1'], true)) {
            return ['ok' => false, 'status' => 0, 'data' => [], 'error' => 'Le pont doit être local (127.0.0.1).'];
        }
        $headers = ['Content-Type: application/json', 'Accept: application/json', 'X-Pont-Jeton: ' . $this->jeton];
        $payload = $body === null ? null : (string) json_encode($body, JSON_UNESCAPED_UNICODE);
        if (function_exists('curl_init')) {
            $ch = curl_init($url);
            curl_setopt_array($ch, [CURLOPT_CUSTOMREQUEST => $method, CURLOPT_RETURNTRANSFER => true, CURLOPT_HTTPHEADER => $headers,
                CURLOPT_TIMEOUT => $timeout, CURLOPT_CONNECTTIMEOUT => 3, CURLOPT_PROXY => '', CURLOPT_NOPROXY => '*']);
            if ($payload !== null) {
                curl_setopt($ch, CURLOPT_POSTFIELDS, $payload);
            }
            $raw = curl_exec($ch);
            $status = (int) curl_getinfo($ch, CURLINFO_RESPONSE_CODE);
            $err = $raw === false ? curl_error($ch) : null;
            curl_close($ch);
        } else {
            $ctx = stream_context_create(['http' => ['method' => $method, 'header' => implode("\r\n", $headers), 'content' => $payload ?? '', 'timeout' => $timeout, 'ignore_errors' => true]]);
            $raw = @file_get_contents($url, false, $ctx);
            $status = 0;
            foreach ($http_response_header ?? [] as $h) {
                if (preg_match('#^HTTP/\S+\s+(\d{3})#', $h, $m)) {
                    $status = (int) $m[1];
                }
            }
            $err = $raw === false ? 'pont injoignable' : null;
        }
        if ($raw === false || $raw === null) {
            $timeoutHit = $err !== null && stripos($err, 'timed out') !== false;
            return ['ok' => false, 'status' => 0, 'data' => [], 'error' => $timeoutHit ? 'timeout' : 'Pont MARWA SECEF injoignable (' . $err . '). Démarrez-le sur cet ordinateur.'];
        }
        $data = json_decode((string) $raw, true);
        if (!is_array($data)) {
            return ['ok' => false, 'status' => $status, 'data' => [], 'error' => 'Réponse illisible du pont (HTTP ' . $status . ').'];
        }
        $ok = $status >= 200 && $status < 300 && !empty($data['ok']);
        $error = $data['erreur'] ?? $data['message'] ?? null;
        if (!$ok && ($error === null || trim((string) $error) === '')) {
            $error = self::explain($status, (string) $raw);
        }
        return ['ok' => $ok, 'status' => $status, 'data' => $data, 'error' => $error];
    }

    /** Réponse d'échec sans explication : dit ce qui se passe et quoi faire (jamais « erreur du pont » seul). */
    public static function explain(int $status, string $raw): string
    {
        // Réponse de POS Marwa lui-même (format d'erreur de l'application) : l'adresse n'est pas celle du pont
        if (str_contains($raw, '"debug"') || stripos($raw, '<html') !== false) {
            return 'Pont MARWA SECEF (HTTP ' . $status . ') : c\'est POS Marwa (ou un site web) qui répond à l\'adresse du pont, pas le pont. '
                . 'L\'adresse du pont doit être http://127.0.0.1:8760 (Réglages avancés) ; si elle l\'est déjà, un autre programme occupe le port 8760 : fermez-le puis redémarrez POS Marwa.';
        }
        $extrait = mb_substr(trim(preg_replace('/\s+/', ' ', strip_tags($raw)) ?? ''), 0, 160);
        $hint = match (true) {
            $status === 401 => 'le pont refuse le jeton : cliquez « Nouveau jeton » dans MARWA SECEF CONNECT (le pont redémarre avec).',
            $status === 403 => 'le pont refuse l\'appel (adresse ou origine) : l\'adresse du pont doit être http://127.0.0.1:8760.',
            $status === 404 => 'le programme qui répond sur cette adresse n\'est pas le pont MARWA SECEF, ou sa version est trop ancienne : mettez à jour le module (le pont est livré avec) et redémarrez POS Marwa.',
            $status >= 500 => 'le pont a rencontré une erreur sans détail : consultez son journal (édition Bureau : donnees\\journaux\\pont-secef.log ; sinon pont-secef\\donnees\\pont.log).',
            default => 'réponse inattendue du programme qui écoute sur l\'adresse du pont.',
        };
        return 'Pont MARWA SECEF (HTTP ' . $status . ') : ' . $hint . ($extrait !== '' && $extrait !== '{}' && $extrait !== '[]' ? ' Réponse reçue : « ' . $extrait . ' ».' : '');
    }

    /** Copie d'une requête sans aucun identifiant (journaux). */
    public static function redact(array $body): array
    {
        unset($body['acces']);
        return $body;
    }
}
