# MARWA SERVER MANAGER — architecture technique

## 1. Choix techniques

| Besoin | Choix | Raison |
|---|---|---|
| Langage | Go 1.24, compilé en un seul `.exe` windows/amd64 sans CGO | Déploiement simple (portable ou installé), pas de runtime à installer, service Windows natif, concurrence pour les tests réseau. |
| Interface | Console web locale embarquée (HTML/CSS/JS sans dépendance), servie sur `127.0.0.1:8787` et ouverte dans le navigateur par défaut | Fonctionne aussi sur Windows Server Core et à distance via le bureau à distance. Le moteur (service SYSTEM) est séparé de l'interface (utilisateur). Pas de framework graphique natif à maintenir. |
| Moteur | Service Windows `MarwaServerManager` (LocalSystem, démarrage automatique différé, redémarrage en cas d'échec) | La surveillance, le DNS dynamique, les certificats et le reverse proxy continuent de fonctionner sans session ouverte. |
| Publication | Reverse proxy HTTPS intégré (`net/http/httputil`) avec Let's Encrypt (`x/crypto/acme/autocert`, défis HTTP-01 et TLS-ALPN-01) | Les configurations Apache/WAMP/XAMPP/IIS ne sont jamais modifiées. Un sous-domaine correspond à une application, chacune indépendante. Le renouvellement est automatique, 30 jours avant l'échéance. |
| Base | SQLite pur Go (`modernc.org/sqlite`), WAL, migrations versionnées, transactions | Portable, sans serveur, sauvegarde atomique par `VACUUM INTO`. |
| Commandes Windows | PowerShell (cmdlets CIM, NetTCPIP, NetSecurity) et `netsh`, via un exécuteur unique (`internal/sysexec`) | Toutes les commandes sont journalisées. Les arguments sont échappés par `Quote`/`SafeName`, jamais concaténés librement. Un exécuteur simulé sert aux tests. |
| Secrets | DPAPI « machine » (`CryptProtectData`, `CRYPTPROTECT_LOCAL_MACHINE`) | Les jetons DNS dynamiques et le jeton de la sonde ne sont jamais stockés en clair. |

## 2. Organisation

```
marwa-server-manager.exe
database/server_manager.db    base interne (ACL : Administrateurs + SYSTEM)
config/                       clé de chiffrement de repli, paramètres exportés
logs/                         marwa-AAAA-MM-JJ.log (JSON), access-AAAA-MM-JJ.log (proxy)
backups/                      sauvegardes horodatées (base, pare-feu .wfw, réseau, manifest)
certificates/acme|custom      certificats et clés privées (ACL restreinte, jamais publiés)
reports/                      rapports PDF
projects/ modules/ services/ resources/
```

Paquets Go (`internal/`) :

- `engine` : moteur central. Il relie les modules et porte les opérations de haut niveau, avec sauvegarde, audit et retour arrière.
- `diag` : moteur de diagnostic pur, testable sans réseau. Il produit les constats et l'arbre de diagnostic.
- `sysinfo`, `netinfo`, `publicip`, `nat` (UPnP, NAT-PMP, PCP, CGNAT, double NAT), `ports`, `firewall`, `dbcheck`, `apps`, `dnsmgr` (DNS et DNS dynamique), `certs`, `external` (check-host.net et sonde MARWA), `proxy`, `backup`, `report` (PDF), `notify`, `monitor`, `api`, `ui`, `service`, `store`, `secrets`, `logx`, `paths`.

## 3. Diagnostic intelligent

Chaque analyse collecte un instantané (`diag.Snapshot`). Celui-ci est enregistré en JSON avec ses constats. Chaque constat indique :

- le problème, sa gravité (`info`, `warning`, `error`, `critical`) et le composant concerné ;
- la cause probable et le résultat mesuré ;
- la solution, la réparation automatique éventuelle (`fix_id`) et le résultat après réparation.

L'arbre de diagnostic suit l'ordre de la chaîne d'accès. Le premier nœud en échec est le point de blocage exact :

```
Application → Base de données → Reverse proxy → Pare-feu → Routeur → NAT/CGNAT → Opérateur → DNS → HTTPS → Accès Internet
```

Les réparations proposées sont les suivantes :

- `firewall.allow_proxy` : règle entrante limitée à l'exécutable MARWA ;
- `firewall.enable` : réactivation du pare-feu (jamais de désactivation) ;
- `firewall.block_db:<port>` : blocage des adresses publiques, le réseau local restant autorisé ;
- `router.map` : redirection de port par UPnP, NAT-PMP ou PCP ;
- `service.start:<nom>` ;
- `network.static_ip` : avec retour automatique en DHCP si la connexion est perdue ;
- `network.dns`, `proxy.start`, `ddns.update:<id>`, `cert.obtain:<hôte>`.

Le déroulement d'une réparation est toujours le même :

1. Autorisation explicite de l'administrateur (`?confirm=yes`).
2. Sauvegarde préalable : base, export du pare-feu, configuration réseau, et point de restauration Windows avant une modification réseau.
3. Exécution, journalisée dans `operations` avec les données de retour arrière.
4. Nouvelle collecte et nouvelle analyse. Le résultat n'est annoncé « corrigé » que si le problème n'est plus détecté. Sinon il est annoncé « toujours présent » ou « échec ».

## 4. Vérification depuis Internet

Un test lancé depuis le réseau local ne prouve rien : le NAT en boucle de la box peut faire croire à tort que le serveur est accessible. MARWA interroge donc des points de contrôle **extérieurs** :

- **check-host.net** : une API publique, plusieurs nœuds dans le monde, en TCP et en HTTP.
- **Sonde MARWA** (`probe-server`) : à installer sur un VPS. Elle est authentifiée par jeton et limitée en débit. Elle vérifie que la réponse contient le jeton de sonde secret servi sur `/.well-known/marwa-probe/<jeton>`. Cela permet de détecter qu'un **autre équipement** répond, par exemple l'interface d'administration du routeur.

`external.Combine` renvoie `reachable` seulement si au moins un point extérieur le confirme. Sans point disponible, le résultat est `unverified`, jamais « accessible ».

Le test optionnel de filtrage par l'opérateur crée, après confirmation, une redirection temporaire (10 minutes) sur un port élevé aléatoire. Si ce port est joignable alors que 80 et 443 ne le sont pas, l'opérateur filtre les ports standard.

## 5. Sécurité

- Le pare-feu et Defender ne sont **jamais** désactivés. Les règles créées sont regroupées (« MARWA Server Manager ») et seules celles-ci peuvent être supprimées.
- Les bases de données (3306, 1433, 5432, 27017, 6379, 33060) ne sont jamais publiées. Les redirections et ouvertures de pare-feu vers ces ports sont refusées.
- HTTPS est obligatoire pour toute publication. HTTP renvoie une redirection 301/308 vers HTTPS. Le proxy applique HSTS et exige TLS 1.2 au minimum. Une requête sans SNI (accès par adresse IP) est refusée.
- Le reverse proxy applique :
  - une limite de débit par adresse et le bannissement temporaire en cas de force brute (pages de connexion) ou de recherche de fichiers sensibles (`.env`, `.git`, `vendor/`, `*.sql`, phpMyAdmin…) ;
  - un journal des accès ;
  - un arrêt d'urgence de toutes les publications.
- La console écoute uniquement sur 127.0.0.1. Elle exige :
  - un en-tête Host local (protection contre le DNS rebinding), un jeton CSRF et un cookie HttpOnly SameSite=Strict ;
  - un mot de passe bcrypt d'au moins 10 caractères, avec majuscule, minuscule et chiffre ;
  - le verrouillage après 5 échecs en 15 minutes.
  - Sa CSP interdit tout script en ligne.
- Les dossiers `database`, `config`, `certificates` et `backups` sont réservés aux Administrateurs et à SYSTEM (icacls). Les secrets sont chiffrés par DPAPI.
- Les fichiers et bases de données des applications hébergées ne sont jamais déplacés ni modifiés. Le fichier `.env` est lu pour détecter la base, sans jamais lire le mot de passe.

## 6. Limites techniques identifiées et solutions

| Limite | Conséquence | Solution proposée |
|---|---|---|
| **CGNAT** de l'opérateur | Aucune redirection de port n'est possible depuis la box. | Demander une IPv4 publique à l'opérateur (souvent gratuit). Sinon, utiliser un VPS relais (WireGuard + proxy) ou un tunnel inverse (voir « Routeur et ports → Solutions alternatives »). |
| UPnP, NAT-PMP et PCP désactivés ou absents | Configuration automatique du routeur impossible. | Le logiciel génère des instructions manuelles précises (ports, adresse interne). Il vérifie ensuite la redirection depuis Internet. |
| Double NAT | Il faut une redirection sur chaque équipement. | Mode bridge ou DMZ de la box. Détection par adresse WAN et traceroute. |
| Ports 80/443 bloqués par l'opérateur | HTTP-01 impossible, et pas d'accès standard. | Détection par le test de port temporaire. TLS-ALPN-01 fonctionne si le port 443 seul est ouvert. Sinon, VPS relais. |
| Ports 80/443 locaux occupés (WAMP, IIS) | Le proxy ne peut pas écouter sur 80/443. | Le proxy écoute sur 8880/8443 et le routeur traduit 80→8880 et 443→8443. Apache n'est pas modifié. |
| Let's Encrypt | Il faut un nom de domaine qui pointe vers le serveur, et une limite de 5 certificats en double par semaine s'applique. | Vérification préalable du DNS et de l'accès extérieur. Mode « staging » pour les essais. Pas de nouvelle demande lors d'une simple vérification. |
| Vérification extérieure | Elle dépend de check-host.net (service tiers) ou d'une sonde sur VPS. | Avec les deux désactivés, le résultat reste « non vérifié ». Le logiciel n'affirme jamais l'accessibilité. |
| Interface web plutôt que fenêtre native | L'interface s'ouvre dans le navigateur. | C'est voulu : un seul exécutable, compatible Server Core, et séparation des privilèges entre le service SYSTEM et l'interface. |
| Exécutable non signé | Avertissement SmartScreen au premier lancement. | Signer l'exécutable et l'installateur avec un certificat de signature de code (`signtool`) avant diffusion. |
| Notifications | Les messages de bureau passent par `msg.exe` (alertes critiques). | L'historique complet est dans la console (cloche) et les journaux. |
| Applications Laravel derrière un proxy | Liens en `http://` ou URL d'origine. | Le proxy réécrit `Location` et les liens `http://127.0.0.1/…`, et ajoute `upgrade-insecure-requests`. Recommandation affichée : `APP_URL=https://…` et TrustProxies pour 127.0.0.1. |

## 7. Tests

`go test ./...` couvre les éléments suivants :

- **Diagnostic :**
  - les scénarios du cahier des charges : CGNAT, double NAT, UPnP absent, ports bloqués par l'opérateur, DNS incorrect ou absent, certificat expiré, auto-signé ou au mauvais nom, serveur web arrêté, MySQL arrêté, Internet coupé, IP instable, base exposée, proxy arrêté, autre équipement répondant ;
  - la règle qui interdit d'affirmer l'accessibilité sans confirmation extérieure.
- **Proxy :**
  - le routage et le chemin de base, la réécriture de Location, des liens et des cookies ;
  - les chemins bloqués, l'arrêt d'urgence, la réponse 502, les bannissements, la limite de débit, la sonde et la redirection HTTPS.
- **Réseau et services extérieurs :**
  - la classification NAT et l'encodage PCP ;
  - la détection MySQL et MariaDB (en marche, refus d'hôte, arrêté, autre protocole) ;
  - le DNS (ok, partiel, mauvaise IP, inexistant), DuckDNS, Cloudflare et DynDNS2 ;
  - check-host.net et la sonde MARWA.
- **Applications :** la détection de WAMP, XAMPP, Laravel, POS MARWA et Node.js, et la validation des applications.
- **Données :** les migrations, la sauvegarde et la restauration SQLite.
- **Moteur :**
  - la publication de deux sous-domaines indépendants et le chiffrement des secrets ;
  - le refus d'une réparation non exécutable, qui n'est jamais annoncée réussie ;
  - le retour arrière limité aux règles MARWA, le rapport PDF et la validation des paramètres.
- **Console (API) :** l'authentification, le verrouillage, le CSRF, l'hôte étranger refusé et les confirmations obligatoires.
- **Surveillance :** les transitions et les notifications.

`scripts/integration-test.ps1` (exécuté par la CI sur `windows-latest`) installe le vrai service et vérifie les points suivants :

- le démarrage automatique et la console protégée ;
- le diagnostic réel et la reconnaissance de la version Windows ;
- l'absence de modification du pare-feu sans autorisation ;
- la désinstallation avec conservation des données.
