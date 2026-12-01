<?php
declare(strict_types=1);

namespace Addons\Fiscal\Secef;

use Addons\Fiscal\Secrets;

/**
 * Tout ce qu'il faut pour que le pont MARWA SECEF tourne, sans manipulation : jeton créé et remis au pont,
 * pont démarré s'il ne répond pas.
 *  - Édition Bureau : POS Marwa.exe démarre et surveille le pont (Node.js livré) dès que jeton.txt existe ;
 *    ici on s'assure seulement que jeton.txt existe et correspond au jeton enregistré.
 *  - Autres installations (WampServer…) : le pont est lancé en arrière-plan avec le Node.js de l'ordinateur.
 * Les identifiants e-SECeF ne sont jamais écrits sur disque : POS Marwa les transmet au pont requête par requête.
 */
final class PontLauncher
{
    public static function dir(): string
    {
        return BASE_PATH . '/addons/fiscal/pont-secef';
    }

    private static function bureau(): bool
    {
        return \App\Core\Env::get('POS_EDITION', '') === 'bureau';
    }

    /**
     * Jeton du pont : créé s'il n'existe pas, et réécrit dans jeton.txt s'il y manque ou diffère (module réinstallé,
     * fichier effacé). @return array{0:string,1:bool} jeton, écrit dans le dossier du pont ?
     */
    public static function ensureToken(int $connectorId, ?int $userId = null): array
    {
        $tok = (string) (Secrets::get($connectorId, 'jeton_pont') ?? '');
        if (strlen($tok) < 32) {
            $tok = bin2hex(random_bytes(24));
            Secrets::put($connectorId, 'jeton_pont', $tok, $userId);
        }
        $file = self::dir() . '/jeton.txt';
        if (is_file($file) && trim((string) @file_get_contents($file)) === $tok) {
            return [$tok, true];
        }
        $written = is_dir(self::dir()) && @file_put_contents($file, $tok, LOCK_EX) !== false;
        if ($written) {
            @chmod($file, 0600);
        }
        return [$tok, $written];
    }

    /** Programme Node.js utilisable, ou null. */
    public static function node(): ?string
    {
        $cands = [];
        if (self::bureau()) {
            $cands[] = dirname(BASE_PATH) . '/node/node.exe';
        }
        $win = DIRECTORY_SEPARATOR === '\\';
        foreach (explode(PATH_SEPARATOR, (string) getenv('PATH')) as $d) {
            if ($d !== '') {
                $cands[] = rtrim($d, '\\/') . ($win ? '\\node.exe' : '/node');
            }
        }
        if ($win) {
            foreach (['ProgramFiles', 'ProgramFiles(x86)'] as $v) {
                if ($b = getenv($v)) {
                    $cands[] = $b . '\\nodejs\\node.exe';
                }
            }
        } else {
            array_push($cands, '/usr/local/bin/node', '/usr/bin/node');
        }
        foreach ($cands as $c) {
            if (@is_file($c)) {
                return $c;
            }
        }
        return null;
    }

    /** Ce qui empêche le pont de démarrer sur cet ordinateur (null : rien). */
    public static function blocker(): ?string
    {
        if (!is_file(self::dir() . '/serveur.js')) {
            return 'Le pont MARWA SECEF est absent du module (pont-secef\\serveur.js) : réinstallez le module Fiscal Connect.';
        }
        if (!self::node()) {
            return 'Node.js est introuvable sur cet ordinateur : installez Node.js 18 ou plus (nodejs.org), ou utilisez POS Marwa Bureau qui l\'inclut.';
        }
        if (!is_dir(self::dir() . '/node_modules/playwright-core')) {
            return 'La bibliothèque Playwright du pont est absente (pont-secef\\node_modules) : réinstallez le module Fiscal Connect 1.3 ou plus (elle y est incluse).';
        }
        return null;
    }

    /**
     * Démarre le pont s'il ne répond pas (au plus une tentative par minute), puis attend qu'il réponde.
     * @return ?string null si le pont répond, sinon la raison
     */
    public static function ensureRunning(PontClient $client, int $waitS = 15): ?string
    {
        if ($client->call('GET', '/etat', null, 3)['status'] !== 0) {
            return null; // il répond (même un refus de jeton : ce n'est plus un problème de démarrage)
        }
        if (!self::bureau()) {
            if ($why = self::blocker()) {
                return $why;
            }
            $stamp = self::dir() . '/donnees/.demarrage';
            @mkdir(dirname($stamp), 0700, true);
            if (!is_file($stamp) || time() - (int) @filemtime($stamp) > 60) {
                @touch($stamp);
                self::spawn((string) self::node());
            }
        }
        for ($i = 0; $i < $waitS; $i++) {
            sleep(1);
            if ($client->call('GET', '/etat', null, 2)['status'] !== 0) {
                return null;
            }
        }
        return self::bureau()
            ? 'Le pont MARWA SECEF ne répond pas : POS Marwa le démarre automatiquement ; si cela dure, fermez puis rouvrez POS Marwa (journal : donnees\\journaux\\pont-secef.log).'
            : 'Le pont MARWA SECEF a été lancé mais ne répond pas : consultez pont-secef\\donnees\\pont.log.';
    }

    /** Lancement en arrière-plan, détaché de PHP (la page n'attend pas le pont). */
    private static function spawn(string $node): void
    {
        $dir = self::dir();
        if (DIRECTORY_SEPARATOR === '\\') {
            pclose(popen('start "" /B /D "' . $dir . '" "' . $node . '" serveur.js', 'r'));
        } else {
            exec('cd ' . escapeshellarg($dir) . ' && nohup ' . escapeshellarg($node) . ' serveur.js > /dev/null 2>&1 &');
        }
    }
}
