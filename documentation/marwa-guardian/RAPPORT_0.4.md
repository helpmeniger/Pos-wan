# MARWA GUARDIAN 0.4.0 — température et protection de POS Marwa

01/12/2026. Installateur : `Installer-MARWA-GUARDIAN.exe` (construit par `guardian/construire.sh`).

## Ce qui est ajouté

| Fonction | État |
|---|---|
| **Température** : capteurs de Windows (compteurs « zones thermiques », puis ACPI), toutes les 2 minutes ; alerte « Ordinateur chaud » (80 °C), « Surchauffe » critique (90 °C), « Ordinateur trop froid » (sous 5 °C) ; seuils réglables (Configuration). Aucun capteur lisible (fréquent sur les PC de bureau) : « non mesurable », aucune valeur inventée | Testé sous Linux (capteurs simulés, conversions kelvin) ; lecture Windows **non exécutée** |
| **Désinstallation de POS Marwa verrouillée** : le désinstallateur n'est accessible qu'au compte SYSTEM ; « Autoriser la désinstallation (15 min) » avec le mot de passe du gardien, puis nouveau verrou | Testé sous Linux (droits du fichier) ; droits Windows (`icacls`) **non exécutés** |
| **Fichiers du logiciel surveillés** (programme, PHP, MariaDB, Node.js ; données exclues) par empreintes SHA-256 : modification, ajout, suppression → alerte ; mise à jour de POS Marwa (nouvelle version) reconnue ; « Accepter l'état actuel » avec le mot de passe | Testé |
| **Copie du logiciel sur clé USB / disque externe** → alerte critique (les sauvegardes de Guardian n'en déclenchent pas) | Testé (support simulé) |
| **Guardian protégé** : service non arrêtable ni supprimable depuis « Services » ; mise à jour et désinstallation exigent le mot de passe du gardien (installateur) ; POS Marwa redevient désinstallable quand Guardian est désinstallé | Écrit ; **non exécuté sous Windows** |

## Limites (aussi affichées dans la console)

Aucune protection n'est inviolable : un administrateur de Windows peut toujours reprendre la main (droits des fichiers,
du service). Le compte qui fait tourner POS Marwa doit lire ses fichiers : une copie ne peut pas être empêchée,
seulement détectée ; elle ne fonctionne pas sur un autre PC sans licence. Protection forte : compte administrateur de
Windows réservé au propriétaire, compte Windows standard pour les caissiers.

## Tests réellement lancés

`go test ./...` (dont température, protection, API protégées par mot de passe, avec `-race`) ; essai de bout en bout
sous Linux (agent, faux POS Marwa Bureau, capteurs et clé USB simulés, console dans Chromium). Windows : à faire sur le
PC de test (installer, vérifier `services.msc`, essayer d'arrêter le service, désinstaller POS Marwa sans puis avec
autorisation).
