# MARWA SERVER MANAGER

Logiciel Windows qui transforme un ordinateur Windows 10/11 64 bits ou Windows Server 2016 à 2025 en serveur accessible depuis Internet. Il diagnostique toute la chaîne (application → base de données → reverse proxy → pare-feu → routeur → NAT/CGNAT → opérateur → DNS → HTTPS), corrige ce qui peut l'être après autorisation, publie les applications locales (par exemple POS MARWA) en HTTPS sur des sous-domaines indépendants, puis vérifie le résultat **depuis Internet**.

- Un seul exécutable `marwa-server-manager.exe`, sans dépendance externe.
- Un moteur hébergé par un **service Windows** (démarrage automatique, redémarrage en cas d'échec).
- Une console d'administration locale protégée, sur `http://127.0.0.1:8787`.
- Une base **SQLite** dans `database/server_manager.db`, à côté de l'exécutable.

## Démarrage rapide

1. Installez l'application avec `MARWA-Server-Manager-x.y.z-setup.exe`, ou décompressez la version portable puis lancez `Installer le service.cmd`.
2. Ouvrez la console : raccourci « MARWA Server Manager » ou `marwa-server-manager.exe`. Créez le compte administrateur.
3. Dans **Applications hébergées**, cliquez sur « Détecter automatiquement » ou « Ajouter POS MARWA ». Indiquez l'adresse publique (`pos.mondomaine.com`), puis cliquez sur **Publier**.
4. Dans le **Tableau de bord**, cliquez sur **ANALYSER ET CONFIGURER MON SERVEUR**. Autorisez les corrections proposées : pare-feu, routeur, certificat, etc.
5. Cliquez sur **TESTER L'ACCÈS DEPUIS INTERNET**. Le serveur n'est déclaré accessible que si un point de contrôle extérieur le confirme.

## Ligne de commande

```
marwa-server-manager.exe [gui]                     console (par défaut)
marwa-server-manager.exe install | uninstall | start | stop | status
marwa-server-manager.exe run [--no-browser]        moteur au premier plan
marwa-server-manager.exe diagnose [--external] [--json]
marwa-server-manager.exe probe-server --listen :8099 --token JETON [--cert c.pem --key k.pem]
marwa-server-manager.exe reset-password --user admin --password NouveauMotDePasse1
```

## Développement

Il faut Go 1.24.

```
go test ./...                    # tests unitaires et d'intégration (sans Windows)
scripts/build.sh 1.0.0           # exécutable Windows + version portable (Linux/macOS)
scripts/build.ps1 -Version 1.0.0 # idem sous Windows + installateur Inno Setup
scripts/integration-test.ps1     # test réel du service sous Windows (administrateur)
```

La CI (`.github/workflows/ci.yml`) teste sous Linux avec le détecteur de concurrence. Sous Windows, elle construit l'installateur et exécute le test d'intégration avec un vrai service Windows.

Documentation détaillée : [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) (architecture, sécurité, limites) et [docs/LISEZMOI.txt](docs/LISEZMOI.txt) (guide utilisateur).
