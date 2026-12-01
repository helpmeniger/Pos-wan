# MARWA GUARDIAN

Agent de surveillance et de protection des données pour POS Marwa — « Votre caisse protégée, vos données en sécurité. »

- Architecture et décisions : `documentation/marwa-guardian/ARCHITECTURE.md`
- Avancement : `documentation/marwa-guardian/RAPPORT_PHASE2.md`, `RAPPORT_PHASE3.md` (sauvegardes), `RAPPORT_0.4.md` (température, protection)

## Construire
    guardian/construire.sh <dossier de sortie> <version>     # tests, puis MarwaGuardian.exe et MarwaGuardian-Notificateur.exe

## Essayer (Linux, sans Windows)
    GUARDIAN_DATA=/tmp/g GUARDIAN_FIXTURES=guardian/internal/core/testdata go run ./guardian run
    # console : http://127.0.0.1:8750/

## Windows
    Installer-MARWA-GUARDIAN.exe     # le seul fichier à lancer : assistant, mot de passe, service permanent, raccourcis
Le service « MARWA GUARDIAN » démarre avec Windows (même sans session ouverte) et Windows le relance s'il s'arrête.
Raccourci « MARWA GUARDIAN » : ouvre la console (ou propose de redémarrer la surveillance si elle est arrêtée).
Désinstallation : Paramètres → Applications ; l'historique reste dans %ProgramData%\MarwaGuardian.

Commandes (dépannage, administrateur) :
    MarwaGuardian.exe install | uninstall | run | verifier | version
