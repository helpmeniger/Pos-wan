# Journal des modifications

Format : [Keep a Changelog](https://keepachangelog.com/fr/1.1.0/) — versions [SemVer](https://semver.org/lang/fr/).

## [Module Clinique 1.4.0 · POS Marwa 3.17.13] — 2026-12-30

- Clinique → Actes, lits, rapport → **Prises en charge et gratuités** : assurances, mutuelles, conventions
  d'employeur, gratuités et soins offerts aux indigents, configurés par la clinique (taux, plafond par facture,
  âge maximal, sexe, tous les actes ou une liste d'actes, justificatif demandé, activation).
- Dossier patient : prise en charge choisie dans la liste, n° d'assuré / de justificatif, date de fin des droits.
- Facturation (consultation et caisse clinique) : prise en charge du dossier par défaut, « aucune », ou une autre
  à laquelle le patient a droit ; conditions vérifiées à chaque facture ; part couverte calculée ligne par ligne.
- Factures, reçus et relevés : « Gratuité … (100 %) · n° … » ; une facture entièrement gratuite est soldée.
- Trois modèles fournis désactivés (enfants de moins de 5 ans, femmes enceintes, indigents), à adapter avant usage.
- L'ancienne saisie libre (organisme + taux) reste possible pour les dossiers existants.
- Édition Bureau : paquet préparé pour un client (`PRECONFIG=… bureau/construire.sh`) — installation automatique au
  premier démarrage (compte administrateur, mot de passe à changer à la première connexion, modules, mode, licence).

## [POS Marwa 3.17.12] — 2026-12-28

- Paramètres → **Langues des documents** : langue principale et seconde langue des documents imprimés
  (français, anglais, haoussa, zarma, arabe, espagnol, portugais, turc). Avec deux langues, chaque libellé
  s'imprime dans les deux (« FACTURE / TAKARDAR KUƊI », « Total / Jimilla »).
- Portée au choix : tous les documents, tickets de caisse seulement, ou documents A4 seulement (factures, devis,
  bons, reçus, y compris ceux des modules).
- Lexique modifiable par langue (« Texte français = traduction ») pour compléter ou corriger les traductions.
  Zarma : lexique de départ réduit, à faire relire ; un libellé absent s'imprime dans la langue principale seule.
- Sans réglage, les documents restent imprimés dans la langue de l'utilisateur, comme avant.

## [Module Boutique en ligne 1.5.0 · POS Marwa 3.17.11] — 2026-12-26

- Vitrine : **slogan** de la marque en bandeau sous la photo (chaque phrase apparaît l'une après l'autre).
- Vitrine : section **« Nos marques »** — jusqu'à 40 marques regroupées par univers (onglets, numéros), photo
  des produits ou initiale si aucune photo, description courte, présentation « En savoir plus » ; un clic cherche
  la marque dans les articles, ouvre WhatsApp avec un message prêt, ou ouvre une catégorie.
- Vitrine : section **« À propos »** sur la page d'accueil (titre, texte en paragraphes, phrases courtes en
  intertitres, citation en écriture dorée, photo en arche), lien « À propos » dans l'en-tête.
- Modèle de vitrine (.zip) : marques et photo « À propos » exportées et importées.

## [POS Marwa 3.17.10] — 2026-12-24

- Licences : nouvelle clé publique de l'auteur acceptée en plus de l'ancienne (rotation de clé) ;
  les licences déjà délivrées restent valables. `bin/licence.php generer` reconnaît les deux clés.

## [Module Clinique 1.3.0 · POS Marwa 3.17.9] — 2026-12-24

- **Relevés des prises en charge** (Clinique → « Relevés assurances », aussi depuis « Factures clinique ») : pour un
  organisme (assurance, mutuelle) et une période, liste des factures avec date, numéro, patient, actes, total, taux
  du patient, part de l'organisme et part du patient ; résumé (factures, patients, total, parts des patients,
  montant dû par l'organisme). Les taux différents d'un patient à l'autre sont respectés facture par facture ;
  les factures annulées sont exclues.
- **Relevé A4 à imprimer** (ou à enregistrer en PDF depuis la fenêtre d'impression) : en-tête de la clinique,
  numéro de relevé, organisme, période, tableau, totaux, montant dû écrit en toutes lettres, zones « cachet et
  signature » de la clinique et « visa » de l'organisme. Impression tracée dans le journal d'audit.
- Exports **PDF** (tableau) et **Excel (CSV)** du relevé (droit « exporter les rapports »).

## [Module Boutique en ligne 1.4.0 · POS Marwa 3.17.8] — 2026-12-23

- **Vitrine** (Boutique en ligne → « Vitrine (page d'accueil) ») : le gérant compose la page d'accueil de sa boutique
  aux couleurs de l'entreprise, sans écrire de code :
  - bandeau principal avec grande photo, titre, mot en écriture manuscrite dorée, phrase d'accroche, boutons
    « Découvrir » et WhatsApp ;
  - jusqu'à 4 engagements (livraison, paiement sécurisé, communauté, service client…) avec icône ;
  - jusqu'à 8 collections en cercles dorés : un clic affiche la catégorie reliée et descend jusqu'aux articles ;
  - jusqu'à 4 blocs promotionnels (photo, titre, texte, bouton vers une catégorie, tout le catalogue ou WhatsApp) ;
  - bandeau de pied de page (phrase dorée, information de livraison ou de point relais, signature) ;
  - couleur d'accent (dorures) et fond clair réglables, en plus de la couleur principale ; style « Élégant »
    (Playfair Display et Great Vibes, polices libres OFL intégrées au module) ou « Moderne ».
- **Animations douces** : apparition des sections au défilement, zoom lent de la photo du bandeau, reflet doré,
  survol des cercles et des blocs. Elles sont coupées quand le visiteur a demandé moins d'animations
  (réglage d'accessibilité du téléphone ou de l'ordinateur) ; sans JavaScript, tout reste visible.
- **Images** : envoi depuis l'ordinateur ou le téléphone, ou **adresse web d'une image** trouvée en ligne. Le serveur
  la télécharge puis la garde dans la boutique (les pages n'affichent que des images servies par POS Marwa).
  Protections : http(s) uniquement, adresses du réseau local refusées (y compris après redirection), 8 Mo et
  15 secondes au plus, contenu vérifié et ré-encodé. Images inutilisées supprimées.
- **Modèle de vitrine (.zip)** : export (textes et images) et import sur une autre installation ; les collections
  sont reliées aux catégories par leur nom.
- Vitrine désactivée : la boutique garde son bandeau simple. Catalogue, panier, commande, référencement et recherche
  par photo ne changent pas.

## [Module Boutique en ligne 1.3.0 · POS Marwa 3.17.7] — 2026-12-15

- **Couleur de la boutique** : la couleur choisie dans les Réglages s'applique enfin (la feuille de style imposait le
  bleu par défaut sur la page). Elle colore aussi les liens, cases cochées et champs actifs.
- **Trouvable sur Google** : chaque article a sa page (`/boutique/article/N`) avec titre, photo, prix, disponibilité
  et données structurées « Produit » ; page d'accueil décrite comme « Magasin » (nom, adresse, téléphone, logo) ;
  plan du site `/boutique/sitemap.xml` ; `robots.txt` qui n'ouvre que la boutique (jamais la caisse, la gestion,
  les paniers, comptes ou reçus des clients) ; code de vérification Google Search Console ; réglage pour couper
  le référencement.
- **Recherche par photo** : le client photographie un article (ou choisit une photo) et voit les articles qui lui
  ressemblent le plus. POS Marwa apprend à partir des photos des fiches articles (3 vues par photo) dans le
  navigateur du gérant (Réglages de la boutique, apprentissage automatique des photos nouvelles ou changées), et
  utilise aussi les photos apprises à la caisse par le module Reconnaissance. Même moteur (MobileNet v2) ; la photo
  du client est analysée sur son appareil et n'est jamais envoyée.
- **Historique du client** : les commandes passées sur un appareil sans être connecté sont ajoutées à l'historique
  quand le client se connecte ou crée son compte avec le même numéro (preuve : le lien secret de la commande, gardé
  par le navigateur). Liste des commandes de l'appareil pour un visiteur sans compte.
- **Description de l'article** dans les Réglages : vrai champ (3 lignes, 2 000 caractères), enregistré sans recharger
  la page ; affichée sur la fiche, sur la page de l'article et dans Google. Lien « Voir en ligne ».

## [Module Boutique en ligne 1.2.0 · POS Marwa 3.17.6] — 2026-12-12

- **Commandes en ligne en temps réel**, y compris sur hébergement mutualisé (o2switch) : la page « Commandes en ligne »
  se met à jour seule (tuiles, compteurs du jour, liste) dès qu'un client passe commande ou qu'un collègue valide,
  encaisse, livre ou annule ; la nouvelle commande est surlignée. Ailleurs dans l'application : bulle, son et nombre
  de commandes dans le titre de l'onglet.
- Vérification toutes les 5 s sur la page des commandes, 15 s ailleurs, 60 s onglet caché, immédiate au retour sur
  l'onglet ; essais espacés en cas de coupure réseau, état affiché (« À jour à … » / « Connexion perdue »).
  Petites requêtes ordinaires, sans connexion maintenue ouverte ni service à lancer : rien à configurer chez l'hébergeur.
- Les vérifications automatiques ne prolongent plus la session : une page laissée ouverte se déconnecte toujours
  après le délai d'inactivité (auparavant, l'alerte toutes les 45 s gardait la session ouverte indéfiniment).
- Réponses jamais mises en cache ; le verrou de session est libéré aussitôt (les autres pages ne sont pas ralenties).

## [Module Marwa Zakat al-Mal 1.1.0] — 2026-12-07

- Trésorerie lue automatiquement dans POS Marwa, **en lecture seule**, dans les deux modes de caisse : avec ouverture /
  clôture, et ventes sans ouverture de caisse (opérations sans session, qui n'étaient pas comptées en 1.0.0).
- Aucun double compte : fond de caisse, sorties et apports de caisse, versements de clôture, dépôts et retraits en
  espèces, virements entre comptes sont traités comme des transferts internes. Le fond de caisse n'est plus compté
  à chaque clôture (défaut de la 1.0.0).
- Encaissements carte / virement / chèque / mobile money : utilisés via le solde du compte correspondant s'il existe,
  sinon affichés comme donnée non récupérée. Mode de caisse et données manquantes affichés clairement.
- Constat facultatif des espèces réellement détenues hors des caisses, quand de l'argent est sorti sans être enregistré.

## [Module Marwa Zakat al-Mal 1.0.0 · POS Marwa 3.17.5] — 2026-12-06

- Nouveau module **Marwa Zakat al-Mal** (Trésorerie & banques → Zakat al-Mal, propriétaire) : zakat du commerce
  calculée automatiquement avec les données de POS Marwa, selon l'avis majoritaire des écoles (dont l'école malikite)
  et la norme AAOIFI n° 35 :
  - assiette = liquidités (caisses ouvertes, clôtures non versées, banques, coffres, mobile money)
    + marchandises à leur valeur marchande (prix de gros, de vente ou de revient au choix ; lots périmés retirés)
    + créances recouvrables (créances douteuses à part) − dettes exigibles ;
  - nisab 85 g d'or ou 595 g d'argent au prix du jour saisi ; année lunaire (hawl) avec dates de l'hégire
    (calendrier Umm al-Qura) ; 2,5 % (2,577 % en année solaire) ;
  - intérêts bancaires (riba) retirés de l'assiette et signalés comme à donner en totalité ;
  - biens et dettes hors POS saisis à la main ; biens d'exploitation notés, non soumis ;
  - entrées et sorties de l'année, capital du début et ce qui reste (le chiffre d'affaires est affiché pour
    information : la zakat ne porte pas sur lui) ;
  - zakat de l'année arrêtée et imprimable, versements par catégorie de bénéficiaires (Coran 9:60), en dépense
    « Zakat » si souhaité, annulation tracée ; alerte 15 jours avant la fin du hawl.

## [Module Fiscal Connect 1.4.2 · pont MARWA SECEF 1.2.1] — 2026-12-04

- Navigateur de certification corrigé après des **essais sur le vrai portail e-SFE** (autorisés par le contribuable,
  mode essai : facture préparée puis ANNULER, rien de certifié) :
  - fenêtre « Continuer à modifier la facture ? » au démarrage : réponse NON ;
  - programmation d'un article : bouton MODE TTC / MODE HT cliqué avant le prix (le champ prix restait bloqué) ;
  - quantité du panier : le champ de réduction n'est plus pris pour le prix ;
  - recherche d'article : attente jusqu'à 25 s sur une connexion lente (un article existant était reprogrammé, refusé) ;
  - **client** : le type (personne morale / physique) n'était pas coché, la facture partait sans client sans que rien
    ne le signale. Le bouton radio est maintenant coché et vérifié, et la fiche client de la facture est contrôlée ;
    en cas d'écart, la vente n'est pas certifiée et un message clair est donné.
- Encore à vérifier sur le vrai portail : l'écran qui suit CERTIFIER (références de la facture). Tant qu'il n'est pas
  relevé, une facture dont les références ne sont pas lues reste « incertaine », jamais affichée comme certifiée.

## [Module Modèles de documents 1.0.1] — 2026-12-04

- Tickets : prix unitaire et total ne se collent plus quand la désignation est longue (ex. « 16016 000 » au lieu de
  « 160 » et « 16 000 »). Trouvé par l'essai complet de certification (100 cartes de visite, client SMCC).

## [Module Fiscal Connect 1.4.1 · POS Marwa 3.17.4] — 2026-12-04

- Navigateur de certification aligné sur le parcours réel du portail (vidéo du contribuable) : formulaire ouvert par
  « EMETTRE UNE FACTURE » (sinon menu supérieur ou menu ☰), libellés comparés sans accents, **RÉINITIALISER avant
  chaque recherche d'article** (le 2ᵉ article d'une facture n'était pas trouvé), « Mémoriser mes informations » jamais
  cochée. Essai complet (essai, certification de 3 articles avec quantités, article absent) sur un faux portail local
  reproduisant les écrans de la vidéo.

## [Module Fiscal Connect 1.4.0 · POS Marwa 3.17.3] — 2026-12-04

- MARWA SECEF CONNECT : **navigateur de certification**. Après la configuration (identifiants saisis une seule fois),
  un navigateur s'ouvre sur le site de la DGI, se connecte seul et reste prêt ; on le voit travailler (fenêtre
  visible par défaut, saisie à vitesse humaine, bandeau indiquant l'étape en cours). Ouvert dès l'ouverture de la
  caisse, session maintenue toutes les 8 minutes, relancé s'il est fermé.
- À chaque vente à certifier, il saisit la facture, certifie et relève les références officielles (Code SECeF/DGI,
  NIM, compteurs, heure, ISF, **n° de facture e-SFE**) imprimées sur le ticket et la facture A4.
- Le navigateur n'enregistre jamais le mot de passe (gestionnaire de mots de passe désactivé dans son profil).

## [Module Fiscal Connect 1.3.1] — 2026-12-03

- MARWA SECEF CONNECT : l'adresse du pont ne peut plus être celle de POS Marwa (ex. « http://localhost/pos » sous
  WampServer, ou le port de POS Marwa Bureau) : elle est corrigée automatiquement en http://127.0.0.1:8760. Cause de
  l'erreur « HTTP 404 … Page introuvable » (c'était POS Marwa qui répondait à la place du pont) ; message explicite si
  cela se reproduit.

## [Module Fiscal Connect 1.3.0] — 2026-12-01

- MARWA SECEF CONNECT entièrement automatique à partir des identifiants : jeton du pont créé et remis au pont sans
  bouton (et réécrit si jeton.txt a disparu, ex. module réinstallé), pont démarré automatiquement s'il ne répond pas
  (édition Bureau : par POS Marwa.exe ; WampServer : en arrière-plan avec le Node.js de l'ordinateur), cause claire
  sinon (Node.js absent, bibliothèque absente).
- Playwright (playwright-core) **livré avec le module** : plus de « npm install » ; navigateur : Microsoft Edge de Windows.

## [POS Marwa 3.17.2] — 2026-12-01

- Restaurant : envoi des commandes en cuisine **au choix** (Paramètres ; activé par défaut). Désactivé : aucun bon,
  écran cuisine masqué, bouton « Valider les articles ».
- Historique des ventes : regroupement par vendeur, serveur, client, mode de paiement, article, catégorie, jour,
  semaine, mois, heure, boutique, caisse, service, table ; un clic sur un groupe (ex. « Nita ») liste ses ventes.
- Installateur Bureau : compatible avec le verrou de désinstallation de MARWA GUARDIAN.

## [Module Fiscal Connect 1.2.1] — 2026-11-28

- MARWA SECEF CONNECT : plus jamais « Erreur du pont (tester) » sans explication. Le test vérifie d'abord que c'est
  bien le pont MARWA SECEF qui répond (version), puis affiche la cause et quoi faire : jeton refusé, autre programme sur
  le port du pont, portail trop lent (5 min), erreur interne (chemin du journal du pont), avec la réponse reçue.

## [Module Fiscal Connect 1.2.0] — 2026-11-28

- MARWA SECEF CONNECT : **configuration rapide** (identifiant, mot de passe, régime, ventes, mode essai/réel →
  « Enregistrer et se connecter ») ; module activé, jeton remis au pont, articles programmés automatiquement,
  connexion testée aussitôt. Réglages détaillés regroupés dans « Réglages avancés ».

## [3.17.1] — 2026-11-24

### Restaurant : vente directe
- À la validation, la caisse demande **Sur place** (table et couverts, ou comptoir), **À emporter** ou **Livraison**, avec nom (ou n° d'appel), téléphone et adresse facultatifs. Fermer la fenêtre n'enregistre rien.
- La vente devient une commande restaurant **déjà payée** : les **plats à préparer partent aussitôt en cuisine** (bon par poste sur l'écran cuisine, et sur l'imprimante de cuisine si elle est déclarée) ; les articles d'une catégorie « aucun poste » (boissons servies directement) n'y vont pas.
- Ticket, historique (filtres et regroupements) et écran cuisine affichent le service, la table, le nom saisi.
- Restaurant seul : la question est posée à chaque vente ; boutique + restaurant : seulement si le panier contient un article de restaurant (vendu au restaurant ou rangé dans une catégorie à poste de préparation).
- Validation rejouée après une coupure : ni doublon de vente ni second bon ; service inconnu : refusé avant toute vente ; échec de l'envoi en cuisine : vente conservée et caissier prévenu.

## [3.17.0] — 2026-11-24

### Modes de fonctionnement combinés
- **Plusieurs activités cochées en même temps** (ex. Commerce général + Restaurant) : menus et caisses des activités cochées actifs ensemble (un menu n'est masqué que si aucune activité ne l'utilise).
- **Restaurant seul** : « Ouvrir la caisse » mène au plan de salle (tables, À emporter, Livraison, Écran cuisine, **Vente directe**) ; tous les articles se vendent partout, le choix « Vendu sur : boutique / restaurant » n'est plus proposé.
- **Boutique + restaurant** : la caisse boutique affiche les raccourcis Tables, À emporter, Livraison, Cuisine ; le plan de salle un bouton « Caisse boutique » ; « Vendu sur » reste proposé.

### Restaurant : reçus et commandes
- Ticket (navigateur et imprimante de caisse) et facture : table et couverts, ou « À emporter » / « Livraison », n° de commande, serveur, nom, téléphone et adresse **seulement s'ils ont été saisis** ; addition idem.
- Nom, téléphone et adresse **facultatifs** pour les commandes à emporter et les livraisons.

### Historique des ventes
- Filtres : serveur, service (vente directe, sur place, à emporter, livraison), table, mode de paiement ; recherche par n° de commande et nom saisi au restaurant.
- Tri (récentes, anciennes, montant, caissier, serveur, client) et **totaux regroupés** par caissier, serveur, service, table, client, jour ou mode de paiement (ventes, total, panier moyen, crédit, part) ; export enrichi (serveur, service, table).

### Écran client
- Saisie d'un menu ou d'une promotion : **les articles déjà créés sont proposés pendant la frappe** ; un clic (ou Entrée) écrit le nom et le prix de vente sur la ligne.
- **Texte centré** (accueil, annonce, horaires) ajouté directement à la liste des images et vidéos diffusées ; nouvelle disposition « Texte centré » pour les publications.

### Sauvegardes
- **Sauvegarde automatique** (toutes les 1 à 48 h) et **copie automatique sur le support choisi** dès qu'il est branché (reconnu par son nom de volume, même si la lettre change), avec contrôle de chaque copie. Édition Bureau : vérification toutes les 15 minutes par POS Marwa.exe, même fenêtre fermée ; dernière vérification affichée.

## [3.16.2] — 2026-11-23

### Édition Bureau : serveur permanent
- **Le serveur et la base restent en marche** quand la fenêtre est fermée, réduite ou mise en veille par le navigateur : plus aucune coupure pour les caisses et les autres postes ; l'icône rouvre la fenêtre aussitôt. Arrêt : menu Démarrer → « Arrêter POS Marwa », ou arrêt du PC. L'ancien comportement reste possible (`ARRET_AUTO=<minutes>` dans pos-marwa.ini).
- **Mise en veille automatique du PC empêchée** tant que POS Marwa tourne (l'écran peut s'éteindre) ; `EMPECHER_VEILLE=0` pour la permettre. Une mise en veille demandée (capot fermé) reste possible.
- Démarrage à l'ouverture de Windows (option de l'installateur, cochée par défaut) : serveur et base prêts dès la session ouverte.

## [3.16.1] — 2026-11-23

### Corrigé — base de données locale pendant les ventes
- **Ventes simultanées** : une vente bloquée par une autre (verrou du stock) échoue en 6 s au plus au lieu de 50, puis est **rejouée automatiquement** (3 essais, interblocage compris) ; la caisse n'abandonne plus avant le serveur (attente portée à 45 s, aucun doublon possible).
- **Connexion à la base** : nouveaux essais pendant une douzaine de secondes quand la base redémarre ou est saturée ; connexion coupée par le serveur → reconnexion avant la transaction (l'avertissement PHP « server has gone away » empêchait auparavant toute reprise).
- **Édition Bureau** : MariaDB **relancée automatiquement** si elle s'arrête (manque de mémoire, antivirus, plantage), avec délais croissants ; redémarrages comptés dans le rapport de diagnostic. Réglages : 200 connexions, attente de verrou 10 s, écriture sûre à chaque validation.
- **Édition Bureau** : POS Marwa ne s'arrête plus en pleine journée quand la fenêtre ne donne plus signe de vie (page mise en veille par Edge, boîte d'impression ouverte, PC sorti de veille) : jamais tant que la fenêtre existe ou qu'une requête est en cours.
- Certification e-SECeF (jusqu'à 3 min) : la session n'est plus verrouillée pendant l'attente ; la caisse reste utilisable.

### Corrigé — impression automatique
- **Édition Bureau** : le réglage « Impression automatique du ticket après vente » imprime désormais **sans boîte de dialogue**, sur l'imprimante par défaut de Windows. Auparavant, cela dépendait d'un réglage caché de pos-marwa.ini, désactivé par défaut. Après un changement du réglage, POS Marwa indique s'il faut rouvrir la fenêtre.

## [3.16.0] — 2026-11-21

### Ajouté — module « Modèles de documents » (tickets, factures, devis, bons de livraison)
- **Mises en page** de tickets : encadré à colonnes (Qté / Produit / PU / Total, « NET À PAYER », vente à crédit, solde de créance du client, signature), tableau à colonnes, économique, grands caractères ; A4 : facture encadrée, bandeau latéral, demi-page A5 ; plus les modèles d'origine.
- **Modèles nommés et personnalisables** avec aperçu immédiat : titre, slogan, logo, coordonnées, police, taille, couleur, séparateurs, informations affichées, libellé du total, montant en lettres, solde client, signature, QR, conditions de vente, pied, ligne de contact, filigrane. Duplication, export et import en fichier.
- **Choix du modèle pour chaque document** : ticket de caisse, ticket de vente à crédit, facture, devis, bon de livraison ; présentation des reçus des autres pages et modules (règlements, retours, restaurant, pressing, clinique, école, hôtel).
- Huit modèles prêts à l'emploi ; aucun appliqué sans votre choix. Les montants ne sont jamais modifiés.

### Cœur
- Points d'accroche `document.template` et `document.css` ; le ticket reçoit aussi la référence et l'unité des articles, le reste à crédit et le solde du client (sans effet sur les modèles 1 à 3).

## [3.15.1] — 2026-11-20

### Édition Bureau : Node.js inclus, pont MARWA SECEF automatique
- **Node.js 24 LTS livré** dans l'installateur (`node\node.exe` seul, empreinte SHA-256 vérifiée à la construction), avec les dépendances du pont (Playwright) : rien à installer.
- **Pont démarré, surveillé et arrêté par `POS Marwa.exe`** dès que le jeton existe ; redémarrage espacé en cas d'arrêt ; nouveau jeton → redémarrage ; arrêt avec POS Marwa. Données du pont dans `donnees\pont-secef\`, journal `donnees\journaux\pont-secef.log`, état dans le rapport de diagnostic.
- La création du jeton (Certification fiscale → MARWA SECEF CONNECT) l'écrit directement dans le dossier du pont : plus de copier-coller ni de fenêtre à laisser ouverte.
- Navigateur du pont : Edge, repli automatique sur Chrome.
- Licences tierces : Node.js (MIT), Playwright (Apache 2.0).

## [3.15.0] — 2026-11-20

### Ajouté — MARWA SECEF CONNECT (Niger, e-SECeF de la DGI)
- **Caisse** : case « Facture certifiée DGI » (mode « au choix du caissier », ou toutes les ventes) ; la vente est enregistrée tout de suite, une fenêtre suit la certification ; le ticket est imprimé après le résultat (« Réessayer », « Reçu NON CERTIFIÉ »).
- **Paramètres → Certification fiscale (MARWA SECEF CONNECT)** : activation, adresses du portail et du pont, compte e-SECeF (chiffré, jamais réaffiché), jeton du pont, test de connexion (première authentification), déconnexion, régime (IS, TVA, manuel) et règles de taxation, correspondance des modes de paiement, type et mode de prix, type de client, autorisation de la certification réelle (mot de passe + « CERTIFIER »), désactivée par défaut.
- **Articles et taxes** : les 11 groupes de taxation de l'e-SFE (A–L), groupe par article ou par catégorie, relevé des articles programmés sur l'e-SFE et rapprochement par désignation, programmation sur l'e-SFE d'un article vendu en caisse qui n'y existe pas (à la demande, ou automatique en option). Stock toujours géré par POS Marwa.
- **Pont local** `addons/fiscal/pont-secef` (Node.js + Playwright, Edge sous Windows) : 127.0.0.1 et jeton, une opération à la fois, registre anti-doublon (une facture dont CERTIFIER a pu partir n'est jamais renvoyée), écritures vers le portail bloquées sauf « programmer un article » et « CERTIFIER ».
- **Reçu e-SECeF** (ticket 80 mm et A4) : Code SECeF/DGI, SECeF NIM, compteurs, heure, ISF, mention de vérification ; QR code seulement s'il vient du portail. Aucune référence inventée.
- Documentation `documentation/marwa-secef/` (10 documents) ; module « fiscal » 1.1.0 (migration 0002, sans modification des tables existantes).

### Non encore vérifié sur le portail
- Certification réelle, PDF et QR officiels, modification de quantité dans le panier (voir `documentation/marwa-secef/RAPPORT_TESTS.md`).

## [3.14.0] — 2026-11-20

### Sécurité et licence
- **Licence liée à l'ordinateur** : la clé porte le code de l'ordinateur (« PW-… / PC-… » à communiquer à l'auteur). Auparavant, le dossier et sa base copiés sur un autre ordinateur gardaient une licence valable ; désormais la clé y est refusée (lecture seule). Les clés déjà délivrées restent valables et sont liées au premier ordinateur qui les vérifie.
- **Licence multiposte** : chaque autre ordinateur du réseau occupe une place de la licence (nombre d'ordinateurs dans la clé, 1 par défaut) ; sans place libre, page « licence multiposte requise ». Téléphones, tablettes et téléviseurs : libres. L'administrateur peut libérer la place d'un ordinateur (Licence et activation → Ordinateurs du réseau). Essai : un autre ordinateur. Outils de l'auteur (`bin/licence.php`, générateur) : code de l'ordinateur et nombre d'ordinateurs.
- **Essai ramené à 15 jours.** Édition Bureau : date du premier démarrage gardée hors du dossier (registre de Windows et fichier système caché), signée : réinstaller ne relance pas l'essai.
- **Édition Bureau : plus aucun secret dans `app\.env`.** `APP_KEY` et les accès à la base sont chiffrés avec la protection de Windows liée à l'ordinateur (`donnees\secret\bd.dat`) et transmis aux serveurs PHP par leur environnement. Le dossier copié sur un autre ordinateur ne démarre pas (message clair, rien n'est effacé). Une installation 3.13 est convertie au premier démarrage (même `APP_KEY`, `bd.ini` en clair retiré après vérification).

### Ajouté
- **Sauvegarde sur support externe** (clé USB, carte mémoire, disque externe, lecteur réseau) : copie de la dernière sauvegarde ou de toutes, contrôlée par empreinte SHA-256, dans « POS Marwa - Sauvegardes » ; reprise d'une sauvegarde depuis le support (changement d'ordinateur, réinstallation), la restauration restant confirmée par le mot de passe administrateur.

### Modifié
- Administrateur : le **tableau de bord** s'affiche en premier (au lieu du Menu de gestion) ; les autres utilisateurs gardent le menu en tuiles.
- Droits d'auteur : « © 2019–année en cours » (pages, contrat, programme et installateur Windows). Contrat de licence 1.1 (ordinateur, multiposte, essai de 15 jours).

### Essais
- `tests/run.php` : 197 tests (liaison à l'ordinateur, copie refusée, essai gardé hors du dossier, multiposte, support externe, pages).
- `bureau/essai-linux.sh` : 29 vérifications (secrets chiffrés et absents de `.env`, dossier copié refusé sans rien effacer, date d'essai falsifiée, conversion d'une installation 3.13.5).

## [3.13.5] — 2026-11-20

### Corrigé (POS Marwa Bureau, cause trouvée par le rapport de diagnostic du PC Windows)
- « Adresse IP introuvable » après l'écran de démarrage : sous Windows, `dirname("/index.php")` vaut `\`, et toutes les adresses de l'application devenaient `\/install`, que le navigateur lit `//install` (un site nommé « install »). Le séparateur est désormais normalisé (`base_path_prefix()`). Concernait aussi la version web installée à la racine d'un serveur Windows.

## [3.13.4] — 2026-11-20

### Corrigé (POS Marwa Bureau, signalé au quatrième essai sous Windows)
- Une base recréée après un premier démarrage interrompu recevait un nouveau mot de passe, mais `app\.env` gardait l'ancien : l'application ne pouvait plus se connecter à sa base. À chaque démarrage, les réglages de la base d'`app\.env` sont réalignés sur `donnees\secret\bd.ini` (corrigé dans le journal).
- OPcache sous Windows : repli sur un cache disque (`donnees\cache\opcache`) quand un serveur PHP ne peut pas partager la mémoire des autres.

### Ajouté (dépannage)
- Contrôle de démarrage : POS Marwa vérifie lui-même la base (avec le compte de l'application), les serveurs PHP, l'application par le chemin de la fenêtre (redirections comprises, toute redirection hors de 127.0.0.1 signalée) et les fichiers des pages. En cas de problème, un message dit exactement lequel.
- Rapport `donnees\journaux\diagnostic.txt` à chaque démarrage, et page `http://127.0.0.1:8740/__bureau/diagnostic` (ce PC seulement, aucun mot de passe).
- Journal : version réelle du programme, navigateur utilisé, 40 premières requêtes de chaque démarrage et toute erreur serveur ; plantage éventuel du lanceur inscrit dans `plantage.log` (auparavant perdu, faute de console).
- Essai automatique : 18 vérifications (contrôle de démarrage, diagnostic sans mot de passe, `.env` réaligné).

## [3.13.3] — 2026-11-19

### Corrigé (POS Marwa Bureau, signalé au troisième essai sous Windows)
- Après l'écran « Démarrage… », la fenêtre affichait une erreur de connexion : POS Marwa arrêtait encore ses serveurs en croyant la fenêtre fermée, Edge ne gardant pas la fenêtre dans le processus lancé par POS Marwa. La fermeture n'est plus déduite du navigateur : chaque page envoie un signe de vie toutes les 15 s, et POS Marwa ne s'arrête que si plus aucune fenêtre (de ce PC ou d'un autre poste) n'en a envoyé depuis 3 minutes. La mise en veille du PC n'est pas comptée.
- Point de contrôle `/__bureau/sante` : temps écoulé depuis le dernier signe de vie (dépannage).
- Essai automatique : fenêtre Chromium confiée à un autre processus (comme Edge) restée en marche, puis arrêt après fermeture (15 vérifications).

## [3.13.2] — 2026-11-19

### Corrigé (POS Marwa Bureau, signalé au deuxième essai sous Windows)
- POS Marwa s'arrêtait seul 15 à 30 secondes après son ouverture (« Arrêt (fenêtre fermée) » dans le journal), ce qui bloquait l'assistant d'installation : la fermeture de la fenêtre était déduite d'un fichier de verrou d'Edge, que Windows laisse supprimer même fenêtre ouverte. Le lanceur suit désormais le processus du navigateur qu'il a ouvert (son propre profil) : arrêt seulement quand la fenêtre est réellement fermée. Si la fenêtre est confiée à un navigateur déjà ouvert, POS Marwa reste en marche jusqu'à « Arrêter POS Marwa ».
- Essai avec un vrai navigateur Chromium (même moteur qu'Edge) : fenêtre ouverte 75 s sans arrêt, puis arrêt propre à sa fermeture.

## [3.13.1] — 2026-11-19

### Corrigé (POS Marwa Bureau, signalé au premier essai sous Windows)
- « POS Marwa ne peut pas démarrer sa base de données… mysqld.exe n'est pas reconnu » : `mysqld.exe`, que l'outil de création de la base de MariaDB appelle sous ce nom, n'était pas livré. Il l'est.
- Les serveurs PHP cherchaient leurs extensions dans le mauvais dossier (`extension_dir` relatif au dossier courant) : l'application n'aurait pas pu se connecter à sa base. Le chemin complet est désormais transmis par le lanceur.
- Construction : arrêt si un fichier indispensable manque au paquet ; l'essai automatique utilise le `php.ini` livré (13 vérifications).
- Une installation déjà essayée garde sa base inachevée de côté (`donnees\mysql-inacheve-…`) et la recrée automatiquement : rien à supprimer à la main.

## [3.13.0] — 2026-11-19

### Ajouté
- **POS Marwa Bureau** (`bureau/`) : installateur Windows `POS-Marwa-Bureau-<version>-Setup.exe` (Windows 10 / 11, 64 bits). Aucun WampServer ni serveur à installer : PHP 8.3 et MariaDB 10.11 portables sont livrés et démarrés sans fenêtre par `POS Marwa.exe`, qui ouvre POS Marwa dans sa propre fenêtre (Edge ou Chrome en mode application) et arrête tout à sa fermeture. Programme, base de données, sauvegardes et journaux restent dans le dossier du logiciel (C:\POS Marwa par défaut).
- Premier démarrage automatique : base créée, mots de passe tirés au hasard, `.env` écrit ; l'assistant d'installation ne demande plus la base de données dans cette édition.
- Édition gestion commerciale : logiciel complet et modules banques, comptabilité, doublons, Fiscal Connect, livraisons, MARWA AI, Marwa Pay ; les autres modules ne sont pas livrés.
- Sécurité : base et serveurs n'écoutant que sur le PC (réseau local seulement sur option, avec règle de pare-feu limitée), routeur qui n'exécute que l'application, adresse du poste protégée par jeton, serveurs arrêtés si le lanceur est fermé de force, données conservées à la désinstallation (suppression seulement après deux confirmations).
- **Menu de gestion en tuiles** : réglage « Présentation du menu de gestion » (liste latérale ou tuiles) ; en tuiles, l'accueil de la gestion est l'écran « Menu de gestion » et le menu latéral disparaît. Par défaut en tuiles dans l'édition Bureau, inchangé (liste) dans la version web.

### Corrigé
- Contrôle de saisie de l'identifiant (installation, utilisateurs, inscription SaaS) refusé par les navigateurs récents : la vérification dans le navigateur ne se faisait pas.

### Essais et limites
- Lanceur essayé sous Linux avec le PHP et le MariaDB du système (`bureau/essai-linux.sh`, 12 vérifications), installation complète dans Chromium à travers le lanceur ; suite complète 195 / 195.
- **Non exécuté sous Windows** : l'installateur, `POS Marwa.exe`, PHP et MariaDB pour Windows n'ont pas pu être lancés dans l'environnement de construction (pas de PC Windows, Wine inutilisable). Vérifié sans exécution : bibliothèques toutes présentes, programme sans console, contenu de l'installateur. Installateur non signé (avertissement SmartScreen).

## [3.12.0] — 2026-11-16

### Ajouté
- **Reconnaissance 1.4 — comptage des articles et comportement sur le rayon** (`addons/vision`) : chaque emplacement d'étagère peut être découpé en **places** (nombre d'articles vus de face quand il est plein). L'écran compte les articles présents (« Cola 4/6 », une case verte ou rouge par article) et distingue, à chaque geste, un article **touché** (rien), **pris × N** (un suivi jusqu'à la caisse par article), **remis × N**, **déplacé** sur le rayon (aucun suivi) ou **posé hors de sa place**.
- **Rayons à réassortir** : seuil « alerte si ≤ » par emplacement, cloche et tableau « État des rayons » sur la page Contrôle.
- Une prise n'est confirmée qu'après environ 5 s de calme : un bras resté immobile en travers d'un autre rayon, ou une main posée longtemps, ne produit plus de fausse prise. Un jugement fait pendant qu'un obstacle immobile cachait le rayon est annulé quand la scène redevient comme avant.

### Modifié
- Migration `0005_comptage_rayon` (colonnes ajoutées aux emplacements et aux événements ; retour arrière : `addons/vision/sql/down_0005.sql`). Un emplacement existant compte une place : fonctionnement 1.3 inchangé.

### Essais et limites
- 31 vérifications du moteur d'étagère ; 300 essais aléatoires de comptage : 225 / 225 prises comptées justes, 75 / 75 « touché » sans faux événement ; essai Chromium avec vidéo simulée (deux bouteilles prises d'un geste : « pris × 2 », 1/3, à réassortir).
- Seuls les articles visibles de face sont comptés (pas la profondeur du rayon). Ce n'est pas un détecteur d'articles entraîné : le nombre de places de chaque emplacement est indiqué une fois. Non mesuré avec une vraie caméra en boutique.

## [3.11.0] — 2026-11-16

### Ajouté
- **Reconnaissance 1.3 — contrôle rayon → caisse** (`addons/vision`) : chaque caméra reçoit un **rôle** (étagère, caisse, sortie, ou passage comme avant), une boutique, un lieu et, pour la caisse, le poste filmé.
- **Caméras d'étagère** : emplacements tracés sur l'image (avec l'article attendu, facultatif). Un nouveau moteur (`vision-shelf.js`, calcul sur le poste) détecte qu'un article est **pris** ou **remis** : il attend que la main, le bras ou la personne devant le rayon soit partie, compare en couleur, compense la lumière et réapprend le rayon si la caméra est déplacée.
- **Suivi de chaque article pris** jusqu'à son encaissement (même article, même boutique, une vente pour une seule prise), sa remise en rayon, son passage au comptoir (caméra de caisse) ou à la porte (caméra de sortie). Sans vente ni remise dans le délai (15 min par défaut), ou vu à la sortie sans encaissement : **vérification demandée**.
- **Alertes** : panneau en direct avec signal sonore sur l'écran de surveillance, cloche de la barre supérieure, page « Contrôle rayon → caisse » (vignettes, parcours observé, vente liée), vérification enregistrée (encaissé, remis, fausse alerte, perte confirmée) et **fiabilité par caméra** (part des fausses alertes, délai moyen jusqu'à la vente).
- **Rappel discret au caissier** (désactivé par défaut) : article vu sur le comptoir de sa caisse, pas encore encaissé.

### Modifié
- Le rapport « Passages vus / ventes » ne compte pas les prises et remises en rayon (ce ne sont pas des passages).
- Migration `0004_parcours_rayon_caisse` (2 tables ajoutées, colonnes ajoutées aux caméras et aux passages ; retour arrière : `addons/vision/sql/down_0004.sql`). La mise à jour d'un module sauvegarde la base avant de migrer.

### Essais et limites
- Moteur d'étagère : 20 vérifications et 600 essais aléatoires sur images de synthèse, sans erreur. Suivi rayon → caisse testé avec de vraies ventes. Essai de bout en bout dans Chromium avec une vidéo de rayon simulée donnée comme webcam.
- Le premier essai de bout en bout a révélé deux défauts corrigés avant livraison : une main de même luminosité que l'article passait inaperçue (comparaison désormais en couleur), et une main immobile sur l'article pouvait être jugée trop tôt (attente tant qu'un bras déborde de l'emplacement).
- **Non mesuré avec une vraie caméra en boutique.** Une alerte demande une vérification ; ce n'est pas une preuve de vol.

## [3.10.0] — 2026-11-15

### Ajouté
- **MARWA AI 3.0** (mise à niveau de l'assistant existant, `addons/marwa_ia`) : récupération des fautes (lettres inversées ou manquantes, mots collés, écriture phonétique, abréviations), tournures familières, plusieurs demandes dans une question, demande de précision au lieu de deviner (article ambigu, quantité sans nature d'opération).
- Conversation générale (salutations, plaisanteries, une trentaine de notions de gestion expliquées), conseils **calculés sur les chiffres de l'entreprise** et distingués des conseils généraux, 15 nouveaux types d'informations (dernière entrée de stock, mouvements, fiches article / client / fournisseur, taux de marge, diagnostic de caisse…).
- Ajout rapide de stock préparé par l'assistant (droit `stock.adjust`), exécuté par la fonction du logiciel après confirmation.
- Garde-fou contre les tentatives de manipulation (règles à ignorer, mots de passe, SQL, opération cachée, effacement de dette, élévation de droits) : refus expliqué. Il complète les contrôles de droits, qui restent faits côté serveur.
- **Bibliothèque de 1 262 scénarios** (3 664 formulations) rejouable, avec mesure séparée des formulations jamais vues par le classifieur, et commande `php addons/marwa_ia/bin/ai-eval.php`.
- **MARWA AI Training Center** (droit `ia.manage`) : tableau de bord, base de connaissances, scénarios, intentions, synonymes, questions incomprises, corrections des utilisateurs, tests automatiques, performance, modèles, historique des améliorations.

### Modifié
- Les demandes de rapport, de formation, de marketing et de contrôle de configuration portent désormais leur propre intention (`report`, `training`, `marketing`, `checkup`) au lieu de `legacy` ; les fonctions elles-mêmes sont inchangées.
- Migration `0004_marwa_ai_training` (4 tables ajoutées, aucune table existante modifiée). Sauvegardez la base avant la mise à jour.

### Limites connues
- Compréhension par similarité de mots : pas de modèle neuronal intégré. Sur un jeu de 100 formulations écrites après la mise au point et jamais montrées au moteur, 71 ont été correctement traitées (voir `docs/ia/06_RAPPORT_DE_PERFORMANCE.md`).
- Les scénarios chiffrés sont écrits pour le jeu de démonstration.

## [3.9.0] — 2026-11-12

### Ajouté
- **MARWA AI 2.0** (évolution de l'assistant MARWA IA, `addons/marwa_ia`) : réponses affichées **en continu** (Server-Sent Events), **conversations** conservées par utilisateur (liste, renommer, supprimer, durée de conservation réglable), compréhension des fautes de frappe, des synonymes, des questions de suite et de plusieurs demandes dans une même question.
- 56 types d'informations lus en direct, **en lecture seule** (transaction READ ONLY, délai limité) et **selon les droits** de l'utilisateur (ventes personnelles sans `sales.view_all`, boutique de rattachement) ; tableaux, indicateurs, graphiques, sources et liens dans les réponses ; détection d'anomalies présentées comme points à vérifier, jamais comme preuves.
- Opérations préparées par l'assistant (ouverture d'inventaire, brouillon de commande fournisseur, sortie de caisse, annulation de vente) : exécutées par les fonctions existantes du logiciel **uniquement après confirmation**, mot de passe exigé pour les opérations financières, journal et audit.
- Connaissance automatique de l'application (modules, menus, routes, droits, tables, documentation), reconstruite quand le logiciel change ; dictionnaire de données.
- Écrans de pilotage (droit `ia.manage`) : questions à enseigner, avis, banc de tests, fiches de connaissance, exemples d'intentions, modèles de langage.
- Modèles de langage facultatifs : Ollama (réseau local), OpenAI, Anthropic Claude, Google Gemini, API compatible OpenAI ; clé chiffrée, modèle par défaut et de secours, limites par jour, coûts estimés. Un fournisseur externe reste inactif sans l'accord explicite de l'administrateur ; la base de données n'est jamais envoyée ; une reformulation qui modifie un chiffre est rejetée.
- Cœur : `Router::routes()` (liste des routes, pour l'inventaire automatique).

### Modifié
- La page `/ia` devient la page de conversation de MARWA AI ; la bulle d'assistance utilise le même moteur. Les rapports PDF / Excel, la formation, le marketing, les conseils et le contrôle de configuration 1.x sont conservés.
- Les réglages Ollama 1.x sont repris automatiquement comme modèle local dans les nouveaux réglages.

## [3.8.0] — 2026-11-12

### Ajouté
- **Marwa Pay Connect** (`addons/pay`, menu « MARWA PAY ») : bouton **PAIEMENT ÉLECTRONIQUE** dans la fenêtre d'encaissement ; connexions aux API des prestataires (REST/JSON, SOAP/XML, page de paiement + notification signée ; API Key, Bearer, Basic, OAuth 2.0, SSL, mTLS, OpenAPI) ; terminaux de paiement (simulé, autonome, réseau TCP, USB/COM/Bluetooth via le pont local Windows « Marwa Pay Bridge », Android) ; historique des paiements, remboursements totaux ou partiels transmis au prestataire, rapprochement par relevé CSV, rapports (journaliers, mensuels, par fournisseur, caisse, établissement, frais, échecs, remboursements) en Excel (CSV) et PDF, multidevise avec taux sourcés.
- Un paiement électronique n'est accepté que sur confirmation authentifiée du prestataire ou du terminal ; il ne règle qu'une seule vente ; les transactions TEST ne sont jamais comptées comme encaissements. Aucun numéro de carte, CVV ni code PIN n'est saisi ni conservé.
- Squelettes (non compatibles en l'état) pour Visa, Mastercard, cartes EMV, PayPal, Mobile Money, My NiTA, AMANA et API bancaires : documentation officielle et contrat marchand requis.

### Modifié
- Écran de caisse : un paiement électronique déjà encaissé reste attaché au panier (même après rechargement) ; la mise en attente d'un tel panier est refusée.

## [3.7.0] — 2026-11-12

### Ajouté
- **Marwa Fiscal Connect** (`addons/fiscal`, menu « FISCAL CONNECT », 11 écrans) : transmission des factures et avoirs à un dispositif fiscal (MCF) ou à une plateforme de facturation normalisée, file d'attente en cas de panne, idempotence (jamais deux certifications pour une facture), preuves conservées, journaux techniques et d'audit, profils par pays et par boutique, séparation TEST / PRODUCTION.
- Pilotes : simulation (documents « NON CERTIFIÉ – TEST »), REST/JSON (clé d'API, Bearer, Basic, OAuth2, SSL, mTLS), SOAP/XML, TCP, série ; squelettes Niger, Bénin, Togo **non compatibles** en l'état. Aucun pilote n'est déclaré vérifié sur un dispositif officiel ; aucune règle fiscale n'est préremplie.
- Tickets, factures A4 et tickets ESC/POS : bloc fiscal (NIF, numéro de certification, dispositif, signature, compteurs, QR officiel) imprimé seulement après une réponse valide ; sinon mention « FACTURE NON CERTIFIÉE ».
- Cœur : système d'événements pour les modules (`App\Core\Events`, fichier `boot.php` des modules) et route de webhook signée.

### Modifié
- Une facture certifiée ne peut plus être annulée localement quand le module est actif : un retour (avoir certifié) est demandé.

## [3.6.0] — 2026-11-11

### Ajouté
- **Mode « Organisation »** (Paramètres → Mode de fonctionnement) pour une ONG, une association ou une administration : aucune caisse, aucun menu de ventes, d'articles ou de stock ; le bouton « Ouvrir la caisse » disparaît ; l'accueil est le tableau de bord de l'ONG ou des RH.
- **Modules ONG et Ressources humaines** (`addons/ong`, `addons/grh`) et **module Archives** (`addons/archives`) : dépôt de documents (PDF, images, bureautique) dans des dossiers, versions, empreinte d'intégrité, confidentiel, échéances, corbeille.
- **Modules reliés** : avec les RH actives, le personnel de l'ONG se reprend des employés RH (une seule fiche à tenir) ; en mode Organisation avec l'ONG, la trésorerie et les dépenses sont celles de l'ONG (Banques et Dépenses de la caisse masquées).
- **Boutique en ligne 1.1** : compte client (inscription, connexion par numéro de téléphone), coordonnées enregistrées, historique des commandes et reçus, suppression du compte par le client ; liste des clients côté gestion.
- **Hébergement et synchronisation** (Configuration) : bouton « en local / en ligne » ; base MySQL en ligne (o2switch…) et synchronisation des données locales vers elle, manuelle, automatique ou planifiée (`php bin/sync.php`).

### Modifié
- En hébergement « en ligne », les écrans propres au réseau de la boutique (imprimantes réseau, accès mobile Wi-Fi, caméras IP, assistance) ne sont plus proposés.

## [3.5.2] — 2026-11-09

### Corrigé
- **Caisse installée sur le PC (WampServer, `localhost`) sans Wi-Fi ni câble réseau** : la caisse affichait « Hors connexion », gardait les ventes sur l'appareil et ne les envoyait jamais (la synchronisation attendait le réseau de Windows). Quand le serveur est sur le même PC (`localhost`, `127.0.0.1`), l'état du réseau de Windows est désormais ignoré : seules les réponses du serveur comptent. Une vraie panne du serveur local reste détectée ; le mode hors connexion d'un serveur distant (hébergeur, réseau local) ne change pas.

## [3.5.1] — 2026-11-09

### Corrigé
- **Interface en anglais** : environ 90 textes restaient en français (inventaire, stock rapide, étiquettes, réception de commande, rapports, clôture de caisse, confirmations). Ils sont maintenant traduits.
- Traduction des textes composés côté serveur qui contiennent un nombre, un numéro de document, une date, un montant ou un nom (ex. « 16 vente(s) », « Vente V2026-000151 »). Les données saisies par l'utilisateur ne sont jamais traduites.
- Fenêtre de paiement de la caisse : les modes de paiement (« Espèces »…) s'affichent dans la langue choisie.
- Dépenses : le libellé « (dépense) / (recette) » des catégories est traduit.
- Relecture complète des écrans filmés : environ 50 textes supplémentaires traduits (étiquettes, inventaire, stock rapide, rapports, caisse, « À propos »). Les phrases « créé le … par … », « ouverte le … par … » sont désormais composées par `t()` avec paramètres.
- Historique des prix d'un article : l'origine s'affiche en clair (« Modification manuelle », « Coût moyen pondéré · Réception »…) au lieu des codes internes `manual`, `cmp:initial`.
- Ajout de stock rapide : message de confirmation et messages d'erreur traduits.

## [3.5.0] — 2026-11-08

### Ajouté
- **Module Boutique en ligne** (`addons/boutique`) : page publique moderne pour vos clients
  (catégories, recherche, tri, fiche article, panier, « À la une », promotions, disponibilité),
  commande en une page (retrait ou livraison), **reçu automatique** avec QR code et suivi.
  Dans POS Marwa : liste des commandes, alerte « nouvelle commande » (bulle + son),
  vérification du stock réel, validation, **encaissement = vente dans la caisse** (stock
  déstocké, ticket, clôture), livraison, annulation. Stock en ligne = entrepôt de la caisse
  choisie moins les quantités déjà commandées (réservées). Réglages : couleur, livraison et
  frais, minimum de commande, affichage du stock, commandes seulement caisse ouverte,
  articles masqués / à la une / texte en ligne.
- **Boutiques, entrepôts, caisses : modification** (nom, code, adresse, boutique, entrepôt),
  désactivation contrôlée, **suppression d'une caisse jamais utilisée** (sinon désactivation,
  historique conservé).
- **Caisse : clôture automatique à 23h59** (option) : une caisse oubliée ouverte est clôturée
  à 23:59:59 du jour d'ouverture, espèces « non comptées, à vérifier » (badge « auto 23h59 »).
  **Fond de caisse facultatif** (option) : ouverture directe avec un fond de 0.
- **Barre de progression** en haut de l'écran pendant les chargements (pages, formulaires,
  échanges avec le serveur de plus de 350 ms).

### Modifié
- **Écrans : accès direct** : ouvert en `localhost`, l'adresse affichée (et son QR code) utilise
  automatiquement l'adresse IP du réseau local (choix possible s'il y a plusieurs cartes réseau).

## [3.4.1] — 2026-11-06

### Corrigé
- **Pressing après une réinstallation (o2switch) : dépôt impossible à enregistrer, écran des
  dépôts bloqué sur « Chargement… », pages sans mise en forme.** Les fichiers CSS/JS des modules
  (`public/assets/addons/<module>/`) ne font pas partie du paquet : ils étaient copiés seulement à
  l'installation du module. Après une réinstallation des fichiers avec une base où le module est
  déjà installé, ils manquaient (sans `pressing.js`, toucher un article n'ajoute aucune ligne).
  Ils sont maintenant recopiés automatiquement dès qu'ils manquent ou ont changé (aussi après une
  mise à jour où la version du module ne change pas) ; si la copie est impossible (droits du
  dossier), ils sont servis directement depuis `addons/<module>/public` (fichiers statiques
  seulement, jamais de PHP). `php bin/migrate.php` les recopie aussi.
- **Sauvegardes : encodage déclaré** (`SET NAMES utf8mb4`) en tête du fichier SQL. Sans lui, une
  restauration par phpMyAdmin ou `mysql` réglés en latin1 abîmait les accents (« piÃ¨ces »).

## [3.4.0] — 2026-11-06

### Corrigé
- **Mise à jour du logiciel sur o2switch : « Réponse invalide du serveur (504) »**. L'installation se
  faisait en une seule requête (sauvegarde de la base et des photos, archive complète du code
  — plus de 1 000 fichiers —, vérification puis copie de tous les fichiers) : l'hébergement la
  coupait. Elle est maintenant découpée en **étapes de quelques secondes** que la page enchaîne
  (vérification → fichiers modifiés → sauvegarde de la base → sauvegarde du code remplacé →
  copie → finalisation), avec reprise automatique si une étape est coupée.
  - **Seuls les fichiers modifiés** sont sauvegardés puis copiés (une mise à jour courante n'en
    touche que quelques dizaines).
  - Sauvegardes de la base sans l'archive des photos avant une mise à jour, une migration ou
    l'installation d'un module (les photos ne sont pas touchées) : plus rapide.
  - Nouveau : `php bin/update.php POS-Marwa-x.y.z.zip` (cPanel → Terminal ou VPS), sans limite
    de durée.

### Ajouté
- **Publications sur l'écran client** : menu du jour, promotion, annonce — **texte seul** ou
  **texte + photo**. Mise en forme automatique : « Poulet braisé 3000 F » devient une ligne de menu
  avec son prix, « # Boissons » une rubrique, « - texte » une puce. Taille du texte ajustée,
  apparitions animées (barre, mots qui montent, lignes en cascade, prix qui ressortent), fond animé,
  photo en mouvement lent. **7 palettes** ou couleurs personnalisées (fond, texte, accent),
  4 dispositions, aperçu réel en direct dans les paramètres.
- **Accès direct aux écrans** (téléviseur connecté, box Android, tablette, second PC) :
  `…/ecran/client`, `…/ecran/cuisine`, `…/ecran/pressing`, `…/ecran/hotel`, `…/ecran/clinique`.
  - Identifiant et mot de passe d'un utilisateur autorisé pour cet écran (son droit habituel).
  - Écran **mémorisé** : il se reconnecte seul après une coupure (jeton propre à l'appareil,
    seule son empreinte est conservée).
  - Session **cantonnée à son écran** : ni caisse, ni gestion, même si le compte a d'autres droits.
  - Configuration → **Écrans : accès direct** : adresses et QR codes, écrans connectés,
    bouton « Déconnecter ». Un écran est aussi déconnecté si le mot de passe du compte change, si le
    compte est désactivé ou perd le droit de l'écran.

## [3.3.0] — 2026-11-06

### Corrigé
- **Images de l'écran client qui ne s'affichent pas** (vignette cassée dans les paramètres, écran
  client sans image) : les photos et vidéos téléversées sont désormais **servies par
  l'application** (adresse `/media/…`) au lieu d'un accès direct au dossier `public/uploads`.
  Elles s'affichent dès que les pages s'affichent, quelle que soit la configuration du serveur
  (règles `.htaccess` refusées, module Apache absent, type de fichier inconnu, sous-dossier,
  réécriture d'adresse). Vérifié sous Apache avec l'accès direct au dossier bloqué.
  Concerne aussi les photos des articles, des catégories et le logo. Lecture partielle pour les
  vidéos, cache du navigateur, seuls les fichiers image / vidéo du dossier des téléversements
  sont lisibles.
- **Diagnostic** dans Écran et afficheur client : fichier absent, vide ou abîmé signalé ; une
  vignette qui ne se charge pas indique la raison (réponse du serveur, type reçu).

### Ajouté
- **Synchronisation automatique de la base après une mise à jour** : POS Marwa lit la structure
  attendue par la version installée (schéma, mises à jour du logiciel et des modules installés),
  la compare à la base, puis, après une sauvegarde : applique les mises à jour en attente,
  **crée les tables manquantes**, **ajoute les colonnes manquantes** et complète les listes de
  valeurs. Rien n'est supprimé ni modifié. Couvre les cas que les mises à jour numérotées ne
  voyaient pas : mise à jour interrompue mais marquée faite, ancienne sauvegarde restaurée,
  base copiée d'un autre poste, module installé avant une mise à jour.
- **Système → Vérification de la base** : état détaillé (tables, colonnes, valeurs, mises à jour
  en attente), bouton « Réparer et synchroniser », rapport de la dernière synchronisation.
- `php bin/migrate.php` synchronise aussi la structure.

## [3.2.0] — 2026-11-05

### Ajouté
- **Lisibilité du ticket de caisse** (Paramètres → « Ticket : … », bouton « aperçu ») :
  - taille du texte : petite, normale, grande, très grande ;
  - police Courier ou Arial (plus nette sur les imprimantes thermiques) ;
  - taille du **titre principal** (nom de l'entreprise) et du **total à payer** : normale, grande, très grande ;
  - **titre principal en gras**, **sous-titres en gras** (n° du ticket, date, caissier, rubriques),
    **nom des articles en gras** ;
  - **impression foncée** : tout le texte en gras, pour une imprimante thermique pâle ;
  - s'applique aux trois modèles de ticket et aux autres tickets (retour, acompte, addition
    restaurant, clinique, pressing) ; en impression directe ESC/POS : gras, double hauteur,
    titre et total agrandis.
- **Ajout de stock rapide** (Gestion des articles → Ajout de stock rapide, ou bouton sur la fiche
  article) :
  - recherche par nom, référence ou **scan du code-barres** ;
  - stock de l'article dans **chaque entrepôt** ;
  - choix de l'entrepôt, quantité, Entrée, puis retour à la recherche pour l'article suivant ;
  - prix d'achat facultatif (met à jour le coût moyen pondéré) ; lot et péremption pour les
    articles suivis par lot ; motif ;
  - **historique** filtrable par utilisateur et par période, avec le **nom de l'auteur** de chaque
    ajout ; chaque ajout est un mouvement de stock « Ajout rapide » daté et signé, plus le journal
    d'audit.
- **Import du stock depuis Excel (.xlsx) ou CSV** (Gestion des articles → Import du stock) :
  - **modèle Excel** pré-rempli avec les articles et leur stock actuel ;
  - deux modes : ajouter les quantités, ou remplacer par le stock compté (l'écart est calculé) ;
  - **vérification ligne par ligne avant toute modification** (article introuvable, doublon,
    entrepôt inconnu, quantité décimale, lot manquant, stock qui deviendrait négatif) ;
  - chaque ligne appliquée devient un mouvement « Import » à votre nom, rattaché à l'import n° ;
  - **traces conservées** : fichier d'origine (empreinte SHA-256, téléchargeable), auteur, date,
    commentaire, détail des lignes appliquées et refusées (stock avant / variation / après) ;
  - lecteur Excel intégré, sans bibliothèque externe : textes, nombres, dates, ligne de titre
    au-dessus des en-têtes, colonnes reconnues sous plusieurs noms (Référence, Code-barres,
    Quantité, Entrepôt, Prix achat, Lot, Péremption, Motif).

## [3.1.0] — 2026-11-05

### Corrigé — écran client
- **Écran noir avec des images téléversées** :
  - chaque image est maintenant **entièrement chargée avant d'apparaître** ; avant, elle
    s'affichait pendant son téléchargement et l'image précédente disparaissait (noir avec des
    fichiers lourds ou un réseau lent) ;
  - une image illisible ou **absente du disque** (par exemple après une réinstallation sans le
    dossier `public/uploads`) est sautée et signalée dans les paramètres (« Fichier introuvable ») ;
    sans aucune image lisible, l'écran d'accueil (logo, nom, message) s'affiche au lieu du noir ;
  - les images sans fond (PNG transparent) ne sont plus posées sur du noir ;
  - `public/uploads/.htaccess` : la directive `Header` est protégée par `<IfModule mod_headers.c>`
    (sans ce module, Apache répondait « erreur 500 » à chaque image).
- **Photos de téléphone refusées** (« Erreur lors de l'envoi du fichier ») : elles sont réduites à
  1920 px **dans le navigateur avant l'envoi**, ce qui évite la limite PHP de 2 Mo par défaut ;
  limites relevées par `public/.user.ini` et `public/.htaccess` lorsque l'hébergement le permet ;
  messages d'erreur précis (limite PHP, envoi interrompu…).
- **Fichiers 10 fois plus légers** : une photo JPEG reste en JPEG (elle était convertie en PNG de
  4 à 5 Mo) ; WEBP reste en WEBP ; le sens de prise de vue (EXIF) est appliqué.

### Ajouté — écran client
- **Effets de transition** au choix : Ken Burns (fondu + zoom lent, par défaut), fondu enchaîné,
  glissement, zoom avant, fondu avec flou, volet, ou aléatoire.
- **Fond flouté de l'image** autour des images qui n'ont pas le format de l'écran (plus de bandes
  noires), ou image recadrée plein écran, ou couleur du thème.
- **Titre des images** en surimpression, **barre de progression** et **repères** de position.
- Liste de diffusion **relue toutes les 90 secondes** : un fichier ajouté ou retiré dans les
  paramètres passe sur l'écran client sans le rouvrir.
- Mouvements réduits automatiquement si Windows demande de limiter les animations.

## [3.0.0] — 2026-11-05

### Ajouté
- **POS Marwa en ligne (mode SaaS)**, activé par `SAAS_MODE=true` (voir SAAS.md) :
  - **une base de données par client**, choisie d'après le sous-domaine (`<espace>.domaine`) ; en
    mode `create`, un **utilisateur MySQL dédié** limité à sa base ; sessions, journaux, sauvegardes
    (`storage/tenants/<espace>`) et photos (`public/uploads/t/<espace>`) séparés ; clé secrète
    propre à chaque espace ;
  - **site public** : offres, inscription avec **essai gratuit**, page de bienvenue, « se connecter à
    mon espace », conditions du service et données personnelles (loi n° 2017-28) ;
  - **création automatique de l'espace** à la première visite (schéma, boutique, caisse, compte
    administrateur avec le mot de passe choisi) ; mode **réserve de bases** pour l'hébergement
    mutualisé (o2switch) ;
  - **abonnement** : essai, actif, expiré (lecture seule, données conservées), suspendu ;
    **Mon abonnement** dans chaque espace (offre, utilisation des limites, instructions de paiement,
    déclaration d'un paiement mobile money / virement, historique, factures PDF) ;
  - **limites des offres** : utilisateurs actifs, boutiques, caisses, modules complémentaires ;
  - **console de l'exploitant** (`/console`) : tableau de bord (revenu mensuel récurrent, encaissé du
    mois, échéances), clients, vérification et validation des paiements, factures numérotées,
    prolongation motivée, suspension, offres, réserve de bases, paramètres, journal ; aucun compte
    par défaut, verrouillage après 5 échecs ;
  - **`bin/saas.php`** : clé, initialisation, compte console, liste des espaces, migration et
    sauvegarde de tous les espaces, échéances à relancer, ajout de bases à la réserve ;
  - **29 tests** (`tests/saas.php`) : isolement des données, des sessions et des droits MySQL entre
    deux clients, inscription, limites, paiements, factures, lecture seule, suspension, réserve.

### Modifié
- Les verrous MySQL de migration sont propres à chaque base (deux espaces ne s'attendent plus).
- Sauvegarde : pas d'archive des photos quand il n'y en a aucune (espace neuf).

### Limites connues
- Pas de paiement automatique (passerelle mobile money ou carte : contrat et clés d'API d'un
  opérateur nécessaires) ; pas d'envoi automatique de SMS ou d'e-mails de relance.

## [2.17.0] — 2026-11-02

### Ajouté
- **MARWA IA 1.2.0 — coach marketing** :
  - conseils adaptés à l'**activité réelle** du commerce (14 profils : alimentation, boutique,
    quincaillerie, boissons, cosmétique, informatique, papeterie, pièces détachées, restaurant,
    pharmacie, clinique, pressing, hôtel, établissement scolaire) : clientèle, canaux prioritaires,
    idées de publications, offres qui marchent, règles particulières (santé, alcool, élèves) ;
  - 15 sujets : bases du marketing, méthodes d'aujourd'hui, réseaux sociaux, WhatsApp Business,
    Facebook, TikTok / vidéos courtes, Instagram, Google Maps, campagnes publicitaires, contenu,
    promotions, fidélité, visibilité dans le quartier, influenceurs, mesure des résultats ;
  - **plan marketing personnalisé en PDF** (environ 9 pages) : situation chiffrée, méthodes, réseaux,
    publicité et budget indicatif, plan d'action sur 30 jours, calendrier de publication, textes
    prêts à publier, slogans, tableau de suivi, lexique ;
  - **textes prêts à publier** avec le vrai article et son prix (statut WhatsApp, publication
    Facebook, script TikTok, SMS) et bouton **Copier**, « un autre texte », slogans ;
  - **garde-fou de domaine** : les sujets sans rapport avec l'activité reçoivent un recadrage poli ;
    aucun avis médical personnel ;
  - leçon et quiz « Marketing », 5 notions ajoutées au lexique.

## [2.16.0] — 2026-11-02

### Ajouté
- **MARWA IA 1.1.0** :
  - **conseils et idées de gestion** par thème (ventes, fidélisation, pertes et vols, stock,
    prix et marge, trésorerie, dépenses, personnel, et selon les modules : restaurant, pharmacie,
    hôtel, établissement, pressing), accompagnés de **constats calculés sur les vrais chiffres**
    de la boutique et des écrans pour agir ;
  - **formation** des utilisateurs : leçons pas à pas selon le rôle et les modules actifs, mini-quiz
    de 3 questions corrigé et expliqué, progression enregistrée (table `ia_training`) ;
  - **contrôle de configuration** (« qu'ai-je oublié ? ») : identité de l'entreprise, moyens de
    paiement, imprimantes, sauvegardes, licence, comptes, articles sans prix d'achat ou vendus à
    perte, codes-barres, seuils, stocks négatifs, inventaires non validés, lots périmés, caisses
    non clôturées, plafonds de crédit dépassés, catégories de dépenses ; score et liens « Corriger » ;
  - **état des modules** : restaurant, hôtel (occupation, arrivées, départs), établissement
    (impayés), clinique, banques, pressing ;
  - **calculs** : prix de vente selon la marge, marge / taux de marge / taux de marque /
    coefficient, HT ↔ TTC, remise, seuil de rentabilité ;
  - **lexique** de gestion (CMP, FEFO, trésorerie, créance…) ;
  - **citations et proverbes africains** (point du jour, conseils, fin de quiz) ;
  - **point du jour** à la salutation, bouton **Écouter** (voix du navigateur), nouvel accueil.

## [2.15.0] — 2026-11-02

### Ajouté
- **Module MARWA IA 1.0.0** (assistant intelligent, local, sans Internet) :
  - conversation en français dans une page dédiée et une bulle présente sur toutes les pages
    (sauf l'écran de caisse) ;
  - rapports à la demande avec aperçu, **PDF affiché ou téléchargé** et Excel : relevé client et
    fournisseur, ventes / transactions (période, vendeur, client, mode de paiement), article,
    meilleures ventes, articles dormants, stock, seuil, péremptions, créances et dettes,
    meilleurs clients, bénéfice, dépenses, écarts de caisse, ventes par vendeur / heure /
    paiement / catégorie, détail d'une vente ;
  - bilan avec comparaison, alertes et conseils ; réapprovisionnement conseillé ; prévision du
    mois ;
  - compréhension des périodes, des noms (fautes de frappe, téléphone) et de la suite de la
    conversation ; aide sur tout le logiciel (questions fréquentes + documentation) ;
  - droits de chaque rôle respectés, historique des questions (90 jours) ;
  - modèle de langage local Ollama facultatif (adresses locales uniquement).
- Catégorie de menu **Assistant**.

### Corrigé
- Un formulaire traité en JavaScript sans rechargement de page (attribut `data-no-lock`) n'est
  plus bloqué par la protection contre le double envoi.

## [2.14.0] — 2026-11-01

### Ajouté
- **Écran client** (POS double écran ou second moniteur), dans Configuration → Écran et
  afficheur client :
  - bouton dans la caisse qui ouvre l'écran client, placé sur le second écran quand le
    navigateur l'autorise (Chrome / Edge) ;
  - panier en direct (articles, quantités, total), montant reçu et monnaie à rendre pendant
    l'encaissement, puis « Merci » avec la monnaie rendue ;
  - au repos : diffusion des **images** (JPG, PNG, WEBP, GIF) et **vidéos** (MP4, WEBM)
    téléversées, dans l'ordre choisi, avec durée par image, son des vidéos au choix ;
  - fonctionne sans Internet (liaison directe entre les fenêtres du même navigateur).
- **Afficheur client 2 lignes** (« pole display ») : ESC/POS, CD5220 ou texte simple ;
  branché sur le poste de caisse (USB / série, piloté par Chrome ou Edge) ou relié au serveur
  (port COM, /dev/ttyUSB, ou adresse réseau locale) ; article ajouté, total, monnaie rendue,
  message d'accueil ; bouton d'essai.

## [2.13.0] — 2026-10-30

### Ajouté
- **Pressing 1.5.0** :
  - service **« Lavage seul »** (tarifs indicatifs créés : lavage + repassage moins le
    repassage seul, à adapter dans Tarifs) ;
  - unité **« Au mètre carré (m²) »** pour les tapis et moquettes : surface avec virgule
    (6,25 m²), prix au m², surface totale sur le dépôt, le ticket, les étiquettes et le
    rapport ; article fourni « Tapis / moquette » ;
  - **fichier des clients pressing** (un client par numéro de téléphone, repris des dépôts
    existants) : recherche, nombre de dépôts, reste dû ; **modification** du nom, du
    téléphone, de l'adresse et d'une note, avec mise à jour au choix des dépôts non retirés,
    regroupement explicite de deux fiches de la même personne, journal d'audit ; l'adresse
    connue se remplit à la saisie d'une livraison ;
  - nouveaux rôles **Laveur**, **Repasseur** (atelier) et **Livreur** (page « Livraisons à
    domicile » : adresses, remise au client, encaissement du solde dans sa caisse) ;
  - droits « Clients pressing » et « Livraisons à domicile ».

## [2.12.0] — 2026-10-29

### Ajouté
- **Pressing 1.4.0** :
  - pourcentage du supplément **EXPRESS au choix** au dépôt (choix proposés réglables ; valeur
    libre réservée au responsable), réglages du pressing sur la page Tarifs ;
  - **livraison à domicile** (adresse, frais) et colonne **« Prêts à livrer »** sur l'écran des
    dépôts, avec « Encaisser puis livrer » et « Livré » (refusé tant qu'il reste à payer).

## [2.11.4] — 2026-10-28

### Corrigé
- **Pressing 1.3.2 : saisie des quantités au dépôt.**
  - Un clic dans une ligne du dépôt (quantité, couleur, marque, défauts) ajoutait une pièce de
    plus : on ne pouvait pas corriger une quantité ou taper un poids sans qu'elle change.
  - Les quantités des articles à la pièce utilisaient un champ numérique du navigateur qui
    avalait la virgule (« 4,5 » devenait « 445 », total faux). Toutes les quantités sont
    désormais des champs texte : « 4,5 », « 4.5 » et « ,5 » sont acceptés pour un article au
    kilo ; pour un article à la pièce, une virgule affiche un message (« se compte à la pièce…
    réglez son unité sur Au kilo dans Tarifs ») et bloque l'enregistrement au lieu d'être ignorée.

## [2.11.3] — 2026-10-28

### Corrigé
- **Caisse pressing : téléphone en double.** Quand le nom d'un client déjà venu était tapé, son
  numéro se remplissait en quittant le champ ; si le caissier tapait aussi le numéro, il
  s'ajoutait au premier (« +227 96 12 45 7+227 96 12 45 788 »). Désormais le numéro se remplit dès
  que le nom correspond, il est sélectionné quand on clique dans le champ (la saisie le
  remplace), il suit le client si l'on en choisit un autre, et un numéro tapé à la main n'est
  jamais modifié. Le serveur refuse un téléphone de plus de 15 chiffres, et un numéro doublé
  déjà enregistré n'est plus proposé. Module Pressing 1.3.1.

## [2.11.2] — 2026-10-28

### Ajouté
- **Pressing 1.3.0 : articles au kilo.** Unité par article (à la pièce ou au kilo, prix par kg),
  poids saisi avec virgule au dépôt (4,5 kg), article fourni « Linge au kilo », poids total sur
  la fiche, le ticket, les étiquettes, les listes, l'écran de l'atelier et le rapport, retrait
  partiel au poids. Les articles à la pièce restent en nombre entier. Migration automatique.

## [2.11.1] — 2026-10-27

### Corrigé
- **Assistant d'installation** (`/install`) : après une erreur de connexion à la base, le `.env` était
  déjà écrit avec les paramètres erronés et les champs de la base étaient masqués : impossible de
  corriger depuis la fenêtre. Désormais :
  - le `.env` n'est écrit (ou ses seules lignes `DB_*` corrigées) qu'après une connexion réussie et une
    vérification des droits (création, modification, index, suppression d'une table d'essai) ;
  - les champs de la base restent affichés et modifiables tant que l'installation n'est pas terminée ;
  - message précis selon l'erreur MySQL (1049 base inconnue / préfixe cPanel, 1045 accès refusé,
    1044-1142 droits, 2002 hôte) avec le détail MySQL, au lieu d'un message unique ;
  - base contenant les tables d'une autre application : refusée, sans rien modifier ;
  - installation interrompue : reprise (tables, colonnes et index déjà créés ignorés) ;
  - base POS Marwa existante (fichiers réinstallés) : données conservées, sauvegarde, structure mise à jour ;
  - hôte proposé par défaut : `localhost` ; durée d'exécution portée à 5 minutes.
- Les mots de passe saisis ne sont plus gardés dans la session après un formulaire refusé.
- `bin/install.php` : mêmes vérifications et messages en ligne de commande.
- `bin/tables-sql.php` : fichier SQL unique (tables, permissions, rôles, sans compte) à importer dans
  phpMyAdmin quand l'assistant ne peut pas créer les tables ; l'assistant crée ensuite l'administrateur.

## [2.11.0] — 2026-10-26

### Ajouté
- **Caisse hors connexion** : une fois ouverte avec la connexion, la caisse continue de vendre
  pendant une coupure Internet ou une panne du serveur.
  - Page de caisse et fichiers gardés par le service worker (`public/sw.js`, HTTPS ou poste local) ;
    réouverture de la caisse possible sans connexion.
  - Catalogue des articles vendables gardé sur l'appareil (IndexedDB, nouveau `GET /pos/catalog`,
    rafraîchi toutes les 10 min) : recherche, catégories, code-barres et conditionnements hors ligne.
  - Ventes validées hors ligne gardées dans le navigateur avec leur `client_uuid`, numéro provisoire
    `HL-…`, ticket provisoire imprimé par le navigateur.
  - Envoi automatique au retour de la connexion (événement `online`, toutes les 20 s, bouton
    « Envoyer maintenant ») ; jeton de sécurité renouvelé par `GET /pos/ping` ; aucun doublon possible.
  - Ventes refusées par le serveur présentées au caissier : réessayer, reprendre dans le panier,
    supprimer (après confirmation). Jamais effacées en silence.
  - Bandeau d'état (hors connexion, ventes à envoyer, session expirée, ventes refusées) et
    **avertissement du navigateur à la fermeture** tant que des ventes ne sont pas envoyées ;
    confirmation avant déconnexion.
  - Hors connexion, refus immédiat des opérations exigeant l'autorisation d'un responsable.
  - MARWA VOICE : annonce « vente gardée sur cet appareil » (jamais « enregistrée ») et événement
    « vente hors connexion enregistrée ».
- Archive d'hébergement `pos-marwa-2.11.0-o2switch.zip` : sans `.env`, `outils-auteur/`, tests ni
  scripts Windows.

### Modifié
- `pos.js` : les appels réseau ne lèvent plus d'exception en cas de coupure (délai maximal 15 s,
  20 s pour la validation) ; une réponse 5xx est traitée comme une coupure.
- La copie locale de la caisse est oubliée à la déconnexion.

## [2.10.0] — 2026-10-24

### Ajouté
- **Hôtel** (nouveau module `addons/hotel`, à installer depuis Modules complémentaires).
  Guide : `addons/hotel/README.md`.
  - **Plan des chambres** (écran plein écran, actualisé toutes les 20 s, thème clair ou sombre) :
    - une tuile par chambre, rangée par étage, colorée selon l'état : libre, à nettoyer, occupée,
      arrivée attendue, départ du jour, départ dépassé, hors service ;
    - filtres, recherche, compteurs (occupation, arrivées, départs, ménage) ;
    - panneau d'actions par chambre : installer un client, réserver, arrivée, séjour, prestation,
      départ, ménage.
  - **Réservations** :
    - disponibilités et devis en direct, tarif week-end ;
    - choix de la chambre ou attribution à l'arrivée ;
    - recherche d'un client déjà venu, acompte en caisse, réservation confirmée.
  - **Client sans réservation** : installation immédiate.
  - **Arrivée** : pièce d'identité exigée, chambre propre exigée (le responsable peut passer outre),
    arrivée anticipée ou tardive.
  - **Folio** :
    - nuitées portées nuit par nuit (audit de nuit, changement de chambre, départ) ;
    - taxe de séjour ;
    - prestations du catalogue ou libres, remises (droit requis) ;
    - annulation de ligne avec motif.
  - **Pendant le séjour** : changement de chambre (tarif conservé ou non), prolongation, encaissements.
  - **Départ** :
    - une nuit au moins facturée, départ tardif facultatif ;
    - solde exigé (sauf responsable avec motif → « Soldes à recouvrer ») ;
    - facture numérotée (FH…), chambre à nettoyer.
  - **Annulation et non-présentation** : acompte remboursé en espèces ou conservé.
  - **Planning** des chambres sur 7 à 31 jours : clic sur une case libre pour réserver.
  - **Ménage** : écran pour téléphone (commencer, terminé, inspectée), historique par chambre.
  - **Maintenance** : chambre hors service jusqu'à une date, remise en service automatique.
  - **Clients** : fiche, VIP, client refusé, historique, dépenses.
  - **Documents** :
    - fiche de police imprimable ;
    - registre des voyageurs (CSV / PDF) ;
    - facture A4 ou note provisoire.
  - **Rapport** : occupation nuit par nuit, CA hébergement et prestations, ADR, RevPAR, par type,
    par origine, par mode de paiement (CSV / PDF).
  - **Rôles proposés** : « Réceptionniste (hôtel) », « Ménage (hôtel) ».
- **Mode de fonctionnement « Hôtel »** :
  - les menus des autres activités (clinique, pressing) sont masqués ;
  - la caisse reste disponible (bar, restaurant) ;
  - la réception et le ménage arrivent directement sur leur écran.
- **Alertes** de la barre supérieure : départs dépassés, arrivées dépassées, chambres à nettoyer.

### Modifié
- Les paiements de l'hôtel passent par la caisse ouverte (mouvements « hotel » et
  « hotel_refund ») :
  - ils figurent dans l'état de caisse ;
  - ils sont repris par le module Comptabilité comme prestations encaissées.
- Test de la sauvegarde avant clôture comptable rendu indépendant des sauvegardes déjà présentes (la
  rotation pouvait supprimer un fichier et fausser le comptage).

## [2.9.0] — 2026-10-24

### Ajouté
- **Comptabilité générale** (nouveau module `addons/comptabilite`, à installer depuis Modules
  complémentaires — il n'est pas activé d'office). Guide : `addons/comptabilite/README.md`.
  - **Mise en place en une page** : plan comptable, premier exercice, date de reprise de la caisse.
  - **Plans proposés** :
    - SYSCOHADA révisé complet (675 comptes, classes 1 à 9) ;
    - SYSCOHADA simplifié commerce / PME (250 comptes) ;
    - PCG français abrégé ;
    - plan vide.
  - **Plan comptable** : ajout, modification, désactivation de comptes ; import CSV « numéro;libellé » ;
    ajout des comptes manquants d'un plan proposé (rien n'est écrasé).
  - **Exercices** : création, verrouillage de période (clôture mensuelle), clôture.
  - **Journaux** : AC, VT, CA, BQ, MM, OD, AN créés, modifiables, compte de contrepartie.
  - **Tiers** : clients, fournisseurs, salariés sur comptes collectifs ; ceux de la caisse sont créés
    automatiquement.
  - **Saisie au clavier** :
    - grille avec équilibre en direct et lignes ajoutées automatiquement ;
    - « Entrée » passe au champ suivant ;
    - bouton « Équilibrer » (sur la contrepartie du journal pour la banque et la caisse) ;
    - duplication d'une écriture.
  - **Brouillard puis validation** : numéro définitif chronologique par journal et par exercice ;
    une écriture validée ne se modifie plus, elle s'**extourne**.
  - **Consultation et lettrage** des comptes (codes A, B…, délettrage).
  - **États** — écran, impression A4, CSV, PDF :
    - journal, journal centralisateur, grand livre, balance générale (6 colonnes, par compte,
      groupe ou classe), balance des tiers ;
    - **bilan et compte de résultat SYSCOHADA révisé** avec la colonne N-1.
  - **Clôture** :
    - sauvegarde complète d'abord ;
    - exercice suivant créé au besoin ;
    - à-nouveaux détaillés pour les comptes lettrables ;
    - résultat en 131 / 139 ;
    - rien n'est effacé.
  - **Écritures proposées depuis la caisse** — une par source et par journée terminée, jamais en
    double :
    - ventes, annulations et retours ;
    - règlements des clients et des fournisseurs ;
    - réceptions d'achats ;
    - recettes clinique, pressing et établissement ;
    - dépenses ;
    - banques et coffres.
  - Droits `compta.view`, `compta.saisie`, `compta.valider`, `compta.admin` ; nouveau rôle
    **Comptable** ; chaque action est inscrite au journal d'audit.

### Modifié
- **Menu de gauche par catégories repliables** :
  - seule la catégorie de la page affichée est ouverte ; un clic sur une autre catégorie l'ouvre et
    replie les autres ;
  - nombre d'entrées affiché sur chaque catégorie ;
  - **recherche** dans le menu, sans tenir compte des accents ; « Entrée » ouvre le premier
    résultat ;
  - dernière catégorie choisie mémorisée.
- **Catégories rangées dans un ordre fixe** : activité, articles, achats, trésorerie & banques,
  comptabilité, finances & rapports, configuration, système & maintenance. Les modules installés
  rejoignent leur catégorie.
- Nouvelle catégorie **Système & maintenance** : modules, mise à jour, sauvegardes, licence,
  journal d'audit. La catégorie « Configuration » ne garde que les réglages.

### Tests
- Suite PHP : 133/133, dont un bloc comptable de bout en bout. Il vérifie que :
  - les soldes clients et fournisseurs en comptabilité égalent ceux de la caisse ;
  - les ventes HT + TVA égalent les ventes moins les annulations et les retours ;
  - le bilan est équilibré ;
  - le résultat net est identique dans le bilan et le compte de résultat ;
  - les soldes d'ouverture N+1 égalent les soldes de clôture N.
- Navigateur (Chromium) :
  - menu 11/11 ;
  - comptabilité 28/28 : installation par la page des modules, mise en place, génération, saisie au
    clavier, « Équilibrer », lettrage, états, impression, mobile.

### Limites connues
- Pas de comptabilité analytique, d'immobilisations et amortissements automatiques, de
  rapprochement bancaire par import de relevé ni de déclaration de TVA automatique.
- Les états sont des états de gestion : la liasse fiscale (DSF) reste l'affaire du comptable.
- Les dépôts, retraits et virements du module Banques passent par le compte 585 (virements de
  fonds) : ils sont à reclasser selon leur origine réelle.

## [2.8.0] — 2026-10-23

### Ajouté
- **Clinique 1.2 : imagerie médicale** (`addons/clinique`)
  - **Réception directe des images des appareils** : récepteur DICOM écrit en PHP (test de connexion,
    stockage), qui joue le rôle de PACS pour les radios CR/DR, échographes, scanners, etc. Il démarre
    automatiquement avec POS Marwa après `windows\imagerie-serveur.bat` (une fois).
  - **Autres arrivées** : dossier d'arrivée partagé, import depuis le navigateur (CD/DVD, clé USB,
    photo) en morceaux de 1 Mo.
  - **Classement automatique** par n° de demande ou n° de dossier, sinon « à rattacher » ; jamais par
    le nom seul. Demandes d'examen imprimables. Images en double ignorées. Appareils détectés.
  - **Visionneuse et analyse des clichés** :
    - contraste / luminosité sur les valeurs d'origine (HU), fenêtres prédéfinies ;
    - loupe, rotation, miroir, inversion, ciné ;
    - distance calibrée en mm, angle, zone (surface, moyenne, écart-type, min, max) ;
    - flèches et textes enregistrés.
  - **Compte rendu** : modèles, validation, réouverture tracée, impression avec images.
  - Aucune interprétation automatique.
- **Banques et coffres** (nouveau module `addons/banques`)
  - Comptes : banque, coffre, argent gardé par le propriétaire, mobile money.
  - **Versement des clôtures de caisse**, plafonné au montant compté.
  - Dépôts, retraits (motif), virements, frais, intérêts, ajustements.
  - Annulation tracée qui rétablit le solde, jamais d'effacement.
  - Relevé avec solde ligne par ligne, historique filtrable, exports CSV/PDF, reçus imprimables.
  - Bouton « Verser à la banque / au coffre » sur la page de la caisse.
- **Pressing 1.2 : écran des dépôts en cours**, en plein écran comme la cuisine ou la supervision
  clinique :
  - colonnes déposés / en traitement / prêts ;
  - retards, express, dépôts du jour, reste à encaisser ;
  - avancement en un clic ;
  - affichage pour les clients : numéro et prénom des dépôts prêts, sans téléphone ni montant.
- **MARWA REMOTE ASSIST 1.1 : assistance automatique**
  - Un **agent** installé par le kit sur chaque poste applique tout seul l'état décidé dans POS Marwa.
  - « Partager mon écran » crée un **code d'accès** : le technicien se connecte sans clic du caissier.
  - Contrôle autorisé → clavier activé à la reconnexion.
  - Fin du délai ou fin de l'assistance → session coupée.
  - Poste retiré ou POS Marwa injoignable 2 minutes → plus aucun accès.
- **Modules installés d'office** (`auto_install` : assistance, banques) ; un module désactivé n'est
  jamais réactivé.
- Serveur d'assistance HTN par défaut configurable une fois pour toutes (`config/licence.php` ou
  `.env`).

### Tests
- Suite PHP : 132/132 (blocs imagerie avec protocole DICOM réel, banques, écran pressing, agent
  d'assistance, installation automatique).
- Navigateur :
  - imagerie 22/22, avec envoi réel par les outils dcmtk ;
  - banques ;
  - écran pressing ;
  - agent d'assistance 11/11, exécuté par PowerShell 7 avec RustDesk simulé.

### Limites connues
- **Non testés** :
  - un vrai appareil d'imagerie ;
  - le récepteur d'images et l'agent d'assistance sous un vrai Windows.
- JPEG Lossless / JPEG-LS / JPEG 2000 : fichiers conservés mais non affichés par la visionneuse.

## [2.7.0] — 2026-10-22

### Ajouté
- **MARWA REMOTE ASSIST** (`addons/marwa_assist`, module 1.0.0) : assistance à distance de
  n'importe quel PC de la boutique, sans arrêter la caisse.
  - **Client et serveur dans le module** : RustDesk 1.5.0 (client Windows) et RustDesk Server
    OSS 1.1.16 (`hbbs` + `hbbr`, Windows et Linux).
    - Logiciels libres AGPL-3.0, non modifiés.
    - Livrés en fragments de 1 Mo vérifiés par SHA-256.
  - **Boutons** :
    - Assistance à distance ;
    - Partager mon écran : observation seule ;
    - Autoriser le contrôle à distance : identifiants d'un responsable, durée limitée,
      retour automatique en observation ;
    - Terminer.
  - **Bandeau permanent** sur toutes les pages : « écran observé », ou « contrôle à distance »
    avec compte à rebours.
  - **Kits à télécharger** :
    - poste de boutique : installation, réglage sur le serveur HTN, consentement par clic,
      clavier coupé, fenêtre jamais masquée, identifiant transmis par jeton secret ;
    - technicien : sans installation.
  - **Onglets** : postes équipés, historique détaillé, diagnostic technique sans donnée
    commerciale, réglages.
  - **Serveur HTN** : `windows\assist-serveur.bat` (pare-feu, démarrage) ou
    `php bin/assist.php serveur` ; onglet « Serveur HTN et boutiques » (état, clé, annuaire).
  - Accès sans surveillance désactivé par défaut (double confirmation).
- Tests : bloc PHP complet (129/129 pour la suite) et essai réel avec deux clients RustDesk
  et le serveur du paquet. Détail dans `addons/marwa_assist/README.md`.

### Corrigé
- Installation d'un module au nom long : le libellé des permissions est tronqué à la taille de
  la colonne (l'installation échouait).

### Limites connues
- Scripts Windows (`.bat`) et coupure automatique du clavier sur le poste serveur non testés sur
  un vrai Windows.
- Pas encore d'essai entre deux réseaux Internet réels.

## [2.6.1] — 2026-10-21

### Corrigé
- **Mise à jour par le navigateur : « Failed to fetch ».**
  - **Le paquet ne contient plus aucun `.exe`, `.dll` ou modèle vocal en clair.** La voix est
    livrée uniquement en fragments neutres (`.partNNN`), reconstitués et vérifiés par SHA-256
    sur le serveur. Un antivirus ne peut plus bloquer ces fichiers pendant l'envoi.
  - **Envoi plus robuste** :
    - avant l'envoi, chaque fichier est relu et les fichiers illisibles (verrouillés ou mis en
      quarantaine) sont nommés ;
    - jusqu'à 4 nouveaux essais par lot, puis le lot est découpé jusqu'au fichier seul ;
    - le message d'erreur indique le fichier en cause et la marche à suivre.
  - **Connexion coupée pendant l'installation** : le serveur termine l'installation, sans
    copie à moitié faite ; la page attend qu'il réponde avec la nouvelle version.
- Essai réel avec les limites de WampServer (8 Mo par envoi, 2 Mo par fichier) et 5 coupures
  réseau simulées : mise à jour complète, intégrité vérifiée, version installée confirmée.

## [2.6.0] — 2026-10-21

### Ajouté
- **Voix Piper livrée dans le dossier POS Marwa** (`addons/marwa_voice/piper`, module vocal
  1.1).
  - Contenu : moteur Piper pour Windows et voix française « siwis », la meilleure qualité
    française disponible pour Piper.
  - Aucune installation et aucun Internet : mise en place automatique au premier usage.
  - Chaque fichier est vérifié par SHA-256 ; fragments de 1 Mo au plus.
  - Licences jointes.
- **Écran cuisine qui parle** :
  - chaque nouvelle commande est lue à voix haute (numéro, table ou à emporter / livraison,
    plats, quantités, remarques, serveur) ;
  - les ajouts sont signalés comme tels ;
  - les annulations sont lues avec leurs plats et leur motif ;
  - bouton 🔊 pour relire un bon ;
  - un bon n'est lu qu'une fois et n'est jamais écarté de la file avant 10 minutes.
- **Plan de salle** : les serveurs entendent « Table T3 : deux plats prêts à servir ».
- Quantités et unités dites naturellement : « un demi », « trente-trois centilitres »,
  « un kilo ».

### Modifié
- L'écran cuisine charge les scripts des modules, comme la caisse.
- Le flux des bons indique si un bon est un ajout à une commande déjà envoyée.
- Pause de 0,35 s entre les phrases pour mieux comprendre les listes de plats.
- `installer-voix.bat` et le service vocal utilisent la voix livrée. Le téléchargement n'est
  plus qu'un secours.

### Limites connues
- Le programme Piper Windows livré a été vérifié fichier par fichier, mais n'a pas encore été
  exécuté sur un PC Windows.
- Les commandes **vocales** du cuisinier (« Commande 24 prête ») demandent la reconnaissance
  vocale, qui n'est pas encore réalisée.

## [2.5.0] — 2026-10-21

### Ajouté
- **MARWA VOICE AI 1.0 — phase 1** (`addons/marwa_voice`) : POS Marwa parle, sans Internet.
  - Annonces des ventes : total et monnaie, chiffres du serveur.
  - Annonces des refus de vente (motif lu), des coupures réseau (« vente non confirmée »,
    jamais « échouée » à tort), des échecs d'impression (« la vente est enregistrée, mais… »),
    du stock insuffisant, des codes inconnus et des messages d'erreur des pages.
  - File d'annonces : priorités, interruption par les alertes critiques, doublons ignorés,
    regroupement, annonces périmées écartées.
  - Réglages du responsable : événements, niveaux, voix, volume, débit, plage de silence.
  - Réglages de chaque poste : voix coupée, modules à ne pas lire, nom du poste.
  - Historique contrôlé par le serveur.
  - Voix locale **Piper** (installateur `windows\installer-voix.bat`, fichiers vérifiés par
    SHA-256) avec service persistant. Sinon, voix française de Windows.
  - Aucun microphone dans cette phase.

### Modifié
- Caisse : émission d'événements pour les modules (`pm:event`), sans effet sans module.
- Caisse : le message de coupure réseau ne dit plus « la vente n'a pas été enregistrée » (son
  état n'était pas vérifié). Il indique « non confirmée » et invite à revalider, sans risque de
  doublon.
- Politique de sécurité : `media-src 'self' blob:` (sons générés localement).
- `demarrer-pos-marwa.bat` : lance le service vocal si Piper est installé ; la fenêtre POS
  Marwa autorise le son sans clic préalable.

### Limites connues
- Pas encore essayé sur un vrai PC Windows avec haut-parleurs ; les scripts `.bat` n'ont pas
  été exécutés.
- Aucune voix haoussa disponible (aucune voix Piper haoussa n'existe) : les annonces sont en
  français.

## [2.4.0] — 2026-10-19

### Ajouté
- **Reconnaissance des articles 1.2** (`addons/vision`) :
  - **fond appris** (« 🧱 Apprendre le fond », cadre vide) : seul l'article posé devant le fond
    est analysé ; murs, comptoir et objets autour ne sont plus pris pour un article ; ombres et
    variations de lumière compensées ;
  - **article détouré** (fond transparent) pendant l'apprentissage, avec aperçu en direct ;
    chaque photo donne deux empreintes (article détouré + image entière) ;
  - en caisse, **« En continu » + « Ajout automatique »** : chaque article reconnu avec
    certitude sur deux images de suite est ajouté au panier ; on retire l'article et le suivant
    est reconnu ; bouton **↶ Annuler** (retire l'unité, annulation enregistrée) ;
  - seuils propres aux articles détourés (Réglages, 0,45 / 0,25) ; écart doublé pour les
    paires souvent corrigées et les articles souvent annulés.

### Modifié
- Le scanner caméra transmet l'annulation à la caisse (`onUndo`).
- Migration du module : résultat « annulé » dans le journal, taille apparente des empreintes.

### Limites connues (mesurées)
- Un article **jamais appris** qui ressemble à un article appris peut être ajouté sous le nom
  de ce dernier : n'activez l'ajout automatique que si tous les articles présentés devant
  cette caméra ont été appris. Détails et chiffres : `addons/vision/README.md`.
- Sans fond appris, le détourage d'après les bords n'améliore pas la reconnaissance sur photos
  réelles ; il n'est pas utilisé en caisse.
- Testé en simulation et avec une caméra simulée dans Chromium ; **pas encore avec une vraie
  webcam en magasin**.

## [2.3.1] — 2026-10-19

### Corrigé
- Page de connexion : le titre affichait encore l'ancien nom « POS WAN ». Un test le vérifie
  désormais.
- Le paquet 2.3.0 contenait par erreur des photos produites par les tests automatiques
  (dossier `storage/ecole/photos`). Elles sont retirées et ce dossier n'est plus jamais livré.
  Si vous avez installé la 2.3.0 sans encore utiliser le module Établissement, vous pouvez
  vider ce dossier.
- Le ZIP 2.3.0 publié en premier ne contenait pas `release.json` (vérification d'intégrité) ;
  les paquets incluent de nouveau ce fichier.

## [2.3.0] — 2026-10-19

### Ajouté
- **Module « Établissement » 1.0** (`addons/ecole`) pour écoles, collèges / lycées et
  universités :
  - années scolaires, trimestres / semestres, classes, matières, coefficients, crédits ;
  - élèves / étudiants (photo, parent / tuteur, carte scolaire à code-barres) et personnel ;
  - inscriptions avec échéancier (frais d'inscription, scolarité en tranches, remises, autres
    frais), abandon, changement de classe ;
  - caisse de l'établissement : recherche par nom, matricule, téléphone, carte ou visage ;
    paiement idempotent ; reçu ticket 80 mm ou A4 ; inscription avec premier versement ;
  - comptabilité de la période, impayés échus, salaires du personnel, annulations tracées ;
  - notes, moyennes pondérées, rangs ex æquo, bulletins A4 par élève ou par classe, par
    période ou annuels ;
  - appel par classe et du personnel, clôture de la journée, relevé des absences ;
  - **pointage par reconnaissance faciale** (webcam, caméra USB / carte d'acquisition, caméra
    IP) : contrôle de qualité, accord sur plusieurs images, seuil et écart avec la 2ᵉ
    personne, inconnus gardés pour vérification, consentement obligatoire, effacement.
- **Mode de fonctionnement « Établissement scolaire / université »** : la caisse ouvre la caisse
  de l'établissement, l'accueil et le tableau de bord sont ceux de l'établissement, les menus
  et alertes commerciaux sont masqués (rien n'est supprimé).
- Alertes : inscriptions avec frais échus impayés, visages inconnus à vérifier.

### Changé
- Une date seule s'affiche sans « 00:00 ».
- Les mouvements de caisse des modules (clinique, pressing, établissement) ont un libellé dans
  l'état de caisse.

### Base de données
- Module ecole `0001_ecole.sql` : tables `ecole_*`, compteurs EL, PE, REC, SAL.

### Vérifié
- 125 tests automatisés réussis (dont 5 pour le module : calculs, caisse, droits, tous les
  formulaires et toutes les pages, impressions) et 15 tests JavaScript.
- Essai Chromium de bout en bout, détaillé dans `addons/ecole/README.md` :
  - inscription avec photos, caisse, reçu, notes, bulletins ;
  - pointage par caméra simulée : élève et enseignant reconnus, inconnu signalé, aucun double
    pointage.
- Corrigé pendant l'essai : un visage qui en remplaçait un autre au même endroit n'était pas
  analysé ; le suivi trop court sur un ordinateur lent.
- **Non testé** avec de vraies caméras ni avec de vrais élèves.

## [2.2.1] — 2026-10-18

### Corrigé
- **Erreur 500 sur « Surveillance des articles », « Passages vus / ventes » et « Caméras »
  après la mise à jour.**
  - **Cause :** les fichiers du module Reconnaissance 1.1 avaient été copiés, mais le module
    restait en 1.0.0 dans la base, sans ses nouvelles tables.
  - **Correction :** après une mise à jour du logiciel, les modules actifs dont la version a
    changé sont maintenant mis à jour automatiquement, avec une sauvegarde préalable, comme la
    base du logiciel.
  - **En cas d'échec :** les écrans du module sont masqués (plus d'erreur 500), la cause est
    journalisée, un nouvel essai a lieu 10 minutes plus tard, et le bouton « Mettre à jour »
    reste disponible dans Modules.

## [2.2.0] — 2026-10-18

### Ajouté
- **Module Reconnaissance par photo 1.1 : caméras.**
  - Webcam / USB et carte d'acquisition (table de mixage, HDMI) choisies sur le poste.
  - Caméras IP lues par le serveur (image fixe ou MJPEG), avec identifiants chiffrés, réseau
    local uniquement et bouton « Tester ».
- **Lecteur caméra :** choix de la caméra mémorisé sur le poste ; les caméras IP sont
  disponibles en caisse, même sans HTTPS.
- **Surveillance des articles en continu :**
  - détection du mouvement et suivi ;
  - comptage par ligne rouge (sortie / retour) ou par zone ;
  - vignette et reconnaissance de l'article à chaque passage ;
  - plusieurs caméras sur un même écran.
- **Rapport « Passages vus / ventes » :**
  - rapprochement horaire de chaque passage avec une vente du même article ;
  - passages sans vente, sorties de stock par type, couverture des caméras, répartition par
    heure ;
  - analyse rédigée automatiquement ;
  - revue des passages (confirmer, corriger et apprendre, ignorer) ;
  - exports CSV et PDF ;
  - conservation limitée des vignettes.
- **Cœur :** `PMScanner.addSource` (caméras fournies par un module).

### Vérifié
- Moteur de comptage : 15 vérifications JavaScript sur images synthétiques (sens, hésitation
  sur la ligne, aller-retour, deux objets, bruit, lumière, extrémité de la ligne, zone).
- Fausse caméra IP : mot de passe, MJPEG, redirection refusée, réponse non image.
- Chromium avec une webcam simulée et une caméra IP simulée, chacune filmant un article qui
  traverse l'image :
  - **Caméra IP :** 3 passages comptés sur 3.
  - **Webcam :** 2 passages, le premier ayant eu lieu pendant le démarrage de la caméra.
  - **Reconnaissance :** juste pour le lait (webcam), fausse pour le jus (caméra IP, resté
    « incertain »).

### Base de données
- Module vision `0002_cameras_surveillance.sql` : tables `vision_cameras` et `vision_events`.

## [2.1.0] — 2026-10-18

### Ajouté
- **Module « Reconnaissance des articles par photo »** (`addons/vision`, à activer dans
  Modules complémentaires). Il reconnaît les articles par la caméra (webcam ou smartphone du
  réseau), sans code-barres :
  - **Où :** caisse, restaurant, inventaire, étiquettes, délivrance pharmacie et recherche
    d'articles.
  - **Comment :** le réseau de neurones MobileNet v2 et TensorFlow.js sont livrés avec le
    module et fonctionnent dans le navigateur, sans Internet.
  - **Apprentissage :** quelques photos par article, ou les photos des fiches.
  - **Confirmation :** 4 propositions avec photo, prix et stock. La correction pendant une
    vente apprend la photo.
  - **Options :** mode continu, ajout automatique sous seuils réglables.
  - **Suivi :** statistiques (taux de bonnes propositions, confusions) et détection des
    articles qui se ressemblent.
- **Précision mesurée sur un banc public difficile** (31 articles très proches photographiés
  en rayon) : bon article en 1ᵉʳ dans 34 % des cas, parmi les 4 propositions dans 65 % des cas
  avec 5 photos par article, 75 % avec 15 photos. Le caissier confirme donc toujours, sauf
  activation de l'ajout automatique (désactivé par défaut). Détails : `addons/vision/README.md`.
- **Modules :** clé `assets` du manifeste, qui charge les scripts et styles d'un module actif
  sur toutes les pages (gestion, caisse, restaurant).
- **Lecteur caméra extensible** (`PMScanner.addTool`) : il sait si l'écran attend un article.
- **Prise de commande restaurant :** bouton caméra (code-barres, référence, reconnaissance).

### Base de données
- Module vision `0001_vision.sql` : tables `vision_refs` (empreintes) et `vision_log`
  (journal).

## [2.0.0] — 2026-10-16 — POS Marwa

### Changé
- **POS Wan devient POS Marwa** : nom affiché, documents et documentation. Restent inchangés
  pour la compatibilité :
  - le nom de la base (`poswan`) ;
  - les clés de licence déjà délivrées ;
  - le cookie de session ;
  - le préfixe des sauvegardes.
- Le lien « Ouvrir la caisse » et l'écran d'accueil ouvrent la caisse du mode choisi.

### Ajouté
- **Modes de fonctionnement** (Paramètres → Mode de fonctionnement de la caisse) :
  - modes : Commerce général, Restaurant, Pharmacie, Clinique, Clinique + Pharmacie, Pressing ;
  - la caisse, l'accueil et les menus s'adaptent au mode ;
  - changer de mode ne supprime aucune donnée.
- **Stock en temps réel dans la caisse** :
  - actualisation toutes les 15 s et après chaque vente ;
  - stock vendable sans lots périmés ni rappelés ;
  - test de 10 ventes simultanées pour 5 unités en stock : 5 acceptées, 5 refusées, stock final 0.
- **Accès mobile par QR code** (Configuration → Accès mobile) :
  - détection de l'adresse IP locale et alerte si elle change ;
  - consignes Apache et pare-feu ;
  - page mobile `/m` qui vérifie le serveur et la caméra ;
  - page `/health`.
- **Appareils connectés** :
  - enregistrement de chaque appareil ;
  - approbation facultative des nouveaux appareils du réseau ;
  - révocation, qui coupe la session immédiatement.
- **Scan des codes-barres par la caméra** :
  - lecteur intégré du navigateur, ou ZXing ;
  - une lecture par présentation du code, bouton « +1 », photo du code si pas de HTTPS,
    saisie manuelle ;
  - disponible dans la caisse, l'inventaire, les articles, les étiquettes, la délivrance
    pharmacie et la caisse pressing ;
  - les douchettes fonctionnent toujours.
- **Inventaire** :
  - comptage par scan (+1 par lecture) et saisie manuelle enregistrée immédiatement, combinables ;
  - observations, remise à zéro, historique des corrections, auteur du comptage ;
  - filtres (non comptés, écarts, surplus, manquants, conformes) ;
  - inventaire partiel par catégorie, un seul inventaire en cours par entrepôt ;
  - rapport imprimable et exportable (CSV, PDF).
- **Étiquettes** :
  - choix des informations : code-barres, nom, prix, référence, magasin ;
  - articles ajoutés par recherche, catégorie ou scan, avec quantité par article ;
  - format en mm : planche A4 ou rouleau ;
  - aperçu en direct ;
  - modèles enregistrés et modèle par défaut ;
  - étiquette de calibrage ;
  - EAN-13 réel pour les codes EAN.
- **Clinique 1.1.0** :
  - caisse clinique : patient trouvé ou créé, prestations, paiement total ou partiel, ticket ;
  - contrôle des médicaments par scan à la délivrance.
- **Pressing 1.1.0** :
  - caisse pressing ;
  - statuts : Déposé, En attente, En traitement, Prêt, Partiellement retiré, Retiré, Annulé ;
  - retrait partiel ;
  - jours de retard et alertes (dépôts en retard et dépôts dont la date approche) ;
  - écran « Suivi des vêtements » avec filtres et exports ;
  - historique par client.
- **Windows** :
  - `demarrer-pos-marwa.bat` démarre WampServer, attend Apache/MySQL et ouvre POS Marwa une
    seule fois ;
  - raccourci Bureau ;
  - tâche planifiée à l'ouverture de session ;
  - voir `docs/DEMARRAGE_WINDOWS.md`.
- **PWA** : icône, ajout à l'écran d'accueil, ouverture plein écran.

### Corrigé
- L'en-tête `Permissions-Policy` bloquait la caméra : elle est désormais autorisée pour POS
  Marwa uniquement (`camera=(self)`).
- Clinique et pressing : un utilisateur sans droit de vente commerciale est dirigé vers la
  caisse de son activité au lieu d'une erreur 403.

### Base de données
- `0006_marwa.sql` :
  - tables `user_devices`, `inventory_count_log` et `label_templates` (3 modèles) ;
  - colonnes de comptage dans `inventory_items` ;
  - colonne `category_id` dans `inventories`.
- Pressing `0002_suivi_retraits.sql` : statut `partial`, quantités retirées.
- Les migrations s'appliquent automatiquement ; les modules se mettent à jour par
  Configuration → Modules → Mettre à jour.

## [1.6.1] — 2026-10-12

### Corrigé
- **Activation de la licence en « Erreur 500 » sous WampServer** : la vérification de la
  signature utilisait l'extension PHP `sodium`, qui n'est pas activée par défaut sous Windows.
  POS Marwa utilise maintenant l'extension si elle est présente, sinon la bibliothèque PHP pure
  `sodium_compat` (paragonie, licence ISC) intégrée dans `app/Lib/`. Même correction pour
  `bin/licence.php`.
- Une erreur technique pendant l'activation affiche sa cause au lieu d'une page d'erreur 500.
- La page Licence indique le mode de vérification utilisé (extension ou bibliothèque intégrée).

## [1.6.0] — 2026-10-12

### Corrigé
- **« Action inconnue » en cliquant sur Installer un module** : après la fenêtre de
  confirmation, le formulaire était renvoyé sans le bouton cliqué. Corrigé pour toutes les
  confirmations (le bouton est transmis), et les boutons ne restent plus grisés après
  « Annuler ». Vérifié dans Chromium (clic → confirmation → module installé).

### Ajouté
- **Mise à jour du logiciel depuis le navigateur** (Configuration → Mise à jour du logiciel) :
  sélection du dossier complet de la nouvelle version, envoi par lots (limites PHP de Wamp
  respectées), vérification (version, fichiers essentiels, empreintes `release.json`),
  sauvegarde de la base et du code, copie, mise à jour automatique de la base, page de
  maintenance pendant la copie, retour au code précédent. Mot de passe exigé.
- **À propos** (lien en bas du menu) : auteur Mahamadou Hamidou (Mohamed), ingénieur
  informaticien nigérien, contacts, version, licence. Mention de l'auteur à la connexion.
- **Contrat de licence d'utilisation** (10 articles, `LICENCE.md`), accepté à l'installation.
- **Licence et activation** : clé signée Ed25519 liée à l'installation, essai 30 jours puis
  lecture seule, bandeaux d'information ; outils de l'auteur `bin/licence.php` (création des
  clés et des licences) et `bin/release.php` (préparation d'une version).
- Permissions `system.update` et `licence.manage` (administrateur général).

## [1.5.1] — 2026-10-12

### Corrigé
- **Installation des modules en erreur (« Erreur 500 ») après une mise à jour par copie des
  fichiers** : la migration 1.4 (table `addons`) n'était appliquée que par
  `php bin/migrate.php`. La base est désormais **mise à jour automatiquement** au premier
  affichage (sauvegarde de sécurité avant, verrou contre les exécutions simultanées), et
  l'installation d'un module applique d'abord les migrations en attente.
- Une erreur technique pendant l'installation d'un module affiche maintenant sa cause à
  l'administrateur (et la journalise) au lieu d'une page d'erreur 500.
- Modules décompressés par Windows dans un sous-dossier (`addons/module-x-1.0.0/x/`) ou
  renommés (`addons/x (1)/`) : rangés automatiquement en `addons/x/`.

## [1.5.0] — 2026-10-11

### Ajouté — module « Clinique » (`addons/clinique/`)
- Dossiers patients (n° PAT, allergies, antécédents, groupe sanguin, assurance et taux de
  prise en charge), rendez-vous par médecin (chevauchements refusés), file d'attente avec
  urgence et constantes de triage.
- Consultations : observation, examen, diagnostic obligatoire pour clôturer, constantes
  contrôlées (valeurs plausibles), historique.
- **Lien avec la pharmacie** : ordonnance rédigée par le médecin (médicaments du stock ou
  hors stock), imprimée, transmise à la file « Ordonnances → pharmacie » ; la délivrance
  (partielle possible) crée une vente normale (stock, lots FEFO, caisse) et remplit le
  registre des ordonnances.
- Hospitalisation et mise en observation : lits, plan de soins (fréquence, durée),
  transmissions, courbe des constantes, transfert de lit, sortie avec facture automatique.
- **Écran de supervision des malades** (plein écran, actualisé toutes les 20 s) : alertes
  sur les constantes hors seuils (signal sonore), soins en retard / dus, bouton « Fait »,
  constantes à reprendre, lits libres, filtre par service. Seuils réglables.
- Facturation des actes avec tiers payant, encaissement en caisse, rapport CSV / PDF.
- 7 permissions ; 3 rôles créés (médecin, infirmier, accueil). Accès au dossier médical
  réservé aux soignants et journalisé.

### Modifié
- Manifeste des modules : clé `new_roles` (création de rôles à l'installation).

## [1.4.1] — 2026-10-11

### Ajouté — module « Pressing » (`addons/pressing/`)
- Tarifs par article et par service (lavage + repassage, nettoyage à sec, repassage,
  teinture), 18 articles et prix indicatifs en FCFA, modifiables.
- Dépôt tactile : client (rappel des clients connus), articles, couleur / marque / défauts
  constatés, express (supplément et délai), remise contrôlée, acompte en caisse.
- Ticket client avec QR code, étiquettes par pièce (n° à reporter sur les vêtements).
- Suivi : reçu → en cours → prêt → retiré ; retards, linge non retiré, message WhatsApp.
- Retrait : paiement du solde avec monnaie ; remise sans paiement complet réservée au
  responsable (motif) ; annulation avec remboursement en caisse.
- Rapport par période (dépôts, pièces, facturé, encaissé, reste, services, articles,
  modes de paiement) et export CSV / PDF. 4 permissions dédiées.

## [1.4.0] — 2026-10-11

### Ajouté
- **Modules complémentaires (addons)** : déposer le dossier d'un module dans `addons/`,
  puis **Gestion → Modules complémentaires → Installer** (sauvegarde automatique,
  tables, permissions, menu, paramètres, traductions, fichiers publics). Activation /
  désactivation sans perte de données, mise à jour quand la version augmente, commande
  `php bin/addons.php`. Permission `addons.manage` (administrateur général).
- Module d'exemple **Livraisons** (`addons/livraisons/`) : suivi des livraisons à domicile,
  modèle à copier pour créer ses propres modules. Guide développeur : `docs/MODULES.md`.
- **Menu de gestion à droite** (Paramètres → Position du menu : droite par défaut, gauche
  en option ; sur téléphone le menu s'ouvre depuis la droite).
- **Assistance** affichée sur l'écran de connexion : +227 92 08 12 82 / 87 22 52 02
  (numéros cliquables, modifiables dans les paramètres).

### Sécurité
- Le dossier `addons/` n'est jamais servi par Apache (`.htaccess`) ; codes de module
  contrôlés (pas de chemin arbitraire) ; aucun envoi de module par le navigateur.

## [1.3.0] — 2026-10-10

### Ajouté
- **TVA** (Paramètres → TVA) : pas de TVA, **TVA générale** au taux choisi (19 %, 18 %… ou
  libre) avec case « Exonéré » par article, ou taux article par article. Prix saisis TTC ;
  TVA détaillée par taux sur les tickets, factures, devis et tickets ESC/POS.
- **Rapport TVA** (Rapports → TVA) : ventes TTC, retours, base HT et TVA collectée nettes,
  par taux et par mois, avec export CSV et PDF.
- **Export PDF** de tous les rapports et listes exportables (ventes, articles, bénéfices,
  stock, mouvements, péremptions, créances, dépenses, ordonnancier, TVA) : PDF généré par
  POS Marwa lui-même, sans Internet ni logiciel supplémentaire (en-tête, totaux, pagination).

### Corrigé — restaurant / écran cuisine
- Les articles d'une catégorie **sans poste de préparation** étaient marqués « servis » et
  n'apparaissaient jamais sur l'écran cuisine : ils vont désormais au **poste par défaut**
  (« cuisine », réglable). Saisir `aucun` comme poste d'une catégorie pour servir sans ticket
  (boissons en bouteille…).
- Une commande **encaissée sans avoir été envoyée** (vente à emporter…) n'arrivait pas en
  cuisine : les articles non envoyés partent maintenant en cuisine à l'encaissement
  (paramètre, activé par défaut) ; un avertissement s'affiche sur l'écran d'encaissement.
- Le bouton **Bon cuisine** réimprime les derniers bons de la commande même s'ils sont déjà
  prêts ou servis (auparavant : message d'erreur).
- Tests automatisés : le serveur PHP de test est arrêté proprement en fin de suite.

### Migration
- `0004_tva_cuisine` (colonne `products.vat_exempt`, paramètres TVA et restaurant). Les
  installations existantes gardent le mode « taux par article » (comportement inchangé).

## [1.2.0] — 2026-10-10

### Ajouté
- **Imprimantes multiples** (Paramètres → Imprimantes) : imprimantes réseau (IP, port 9100) ou
  USB partagées sous Windows, pilotées en ESC/POS par le serveur ; chaque imprimante a ses
  usages (tickets de caisse, bons cuisine / bar / grill, additions) et peut être limitée à une
  caisse (ex. alimentation → imprimante A, restaurant → imprimante B). Page de test, coupe
  papier, ouverture du tiroir-caisse, copies. Repli automatique sur l'impression navigateur.
  Une panne d'imprimante n'annule jamais une vente.
- **Langues** : français, anglais, arabe (affichage de droite à gauche), haoussa, espagnol,
  portugais, turc. Langue par défaut dans les paramètres, choix par utilisateur (Mon compte)
  et sur l'écran de connexion.
- **Devise configurable** (FCFA, naira, cedi, dirham, euro, dollar… ou personnalisée) :
  symbole, position, décimales, nom en toutes lettres sur les factures.
- **Modèles d'impression** : 3 modèles de ticket (Classique, Compact, Moderne) et 3 modèles
  de facture / devis A4 (Classique, Moderne à bandeau, Épuré), avec aperçu.
- **QR code** en bas des tickets, factures, devis et additions (référence et identifiant du
  document, signature HMAC) et page **Vérifier un QR code** qui détecte les documents falsifiés.
- **Devis** : création, suivi (envoyé, accepté, refusé, annulé), impression, duplication,
  **conversion en vente** (prix du devis conservés, stock et caisse contrôlés).
- **Bons de livraison** A4 pour toute vente, avec ou sans les prix.
- **Caisse** : le bouton **Valider** encaisse directement en espèces sans fenêtre (montant
  « Argent client » ou montant exact, monnaie affichée dans la barre) ; le bouton **Espèces**
  ouvre la fenêtre d'encaissement complète (paiement mixte, carte, mobile money). Option
  désactivable dans les paramètres.
- **Mobile money** : liste des opérateurs paramétrable (Airtel Money, Moov Money, Zamani Cash,
  Nita, Amanata…), choix de l'opérateur à l'encaissement, opérateur enregistré sur le paiement.
- **Codes-barres** : bouton « Générer » dans la fiche article, « Créer un code-barres » sur un
  article qui n'en a pas, génération groupée pour tous les articles sans code (+ étiquettes).
- **Restaurant** : articles et catégories réservés au restaurant (ou à la boutique) ;
  commandes affichées sur l'écran cuisine dès l'envoi ; bouton « Bon cuisine » et bouton
  d'impression sur chaque ticket de l'écran cuisine (impression à la demande).
- **Achats** : à la réception, choix du coût par ligne — **prix moyen pondéré** (défaut),
  **nouveau prix** (tout le stock revalorisé) ou **ancien prix** — et nouveau prix de vente
  facultatif (historisé).
- Migration `0003_imprimantes_devis_langues` ; permission `quotes.manage` (accordée aux
  rôles Responsable de magasin et Caissier).

### Modifié
- L'impression automatique des bons cuisine par le navigateur est désactivée par défaut
  (écran cuisine ou imprimante de poste recommandés).

## [1.1.0] — 2026-10-10

### Ajouté — module Restaurant
- Nouveau type d'activité « Restaurant / maquis / café / fast-food » et fonctionnalités
  `restaurant` (plan de salle, commandes, cuisine) et `recipes` (fiches techniques).
- Plan de salle par salle (tables libres / occupées / addition demandée / plats prêts),
  rafraîchi automatiquement ; commandes à emporter et en livraison.
- Prise de commande tactile (même ergonomie que la caisse) : couverts, services
  (boisson, entrée, plat, dessert), notes pour la cuisine, quantités rapides.
- Envoi en cuisine : un bon par poste de préparation (cuisine, grill, bar…) défini sur
  les catégories, impression automatique des bons, articles sans poste servis directement.
- Écran cuisine / bar (KDS) : tickets en temps réel, chronomètre avec alertes de retard,
  étapes « Commencer → Prêt → Servi », rappel d'un ticket, signal sonore.
- Annulation d'un plat envoyé : permission ou autorisation d'un responsable, motif,
  bon d'annulation en cuisine, déclaration de perte (déstockage des ingrédients).
- Transfert de table, fusion de tables, addition (pré-note), paiement total ou
  **addition séparée** (par article ou en parts égales), remise, crédit client.
- Fiches techniques : les ventes déstockent les ingrédients (articles « non vendables »),
  coût matière réel, réintégration en cas d'annulation ou de retour.
- Rapport restaurant : CA, couverts, ticket moyen par couvert, serveurs, plats,
  rotation des tables, temps de préparation, annulations.
- Rôles « Serveur » et « Cuisinier / barman » ; 5 nouvelles permissions.
- Migration `0002_restaurant` : les installations existantes sont mises à jour par
  `php bin/migrate.php` (les nouvelles permissions sont accordées aux rôles système concernés).

### Corrigé
- Retour automatique à l'écran d'origine après l'impression d'un ticket (`next` contrôlé).

## [1.0.0] — 2026-10-10

### Ajouté
- Noyau applicatif PHP sans dépendance : routeur avec permissions, PDO préparé, sessions
  durcies, CSRF, CSP, validation, téléversement sécurisé, journalisation, audit.
- Assistant d'installation web et CLI (`bin/install.php`), migrations (`bin/migrate.php`).
- Caisse plein écran (tactile, clavier, douchette) inspirée de l'ancien logiciel : tuiles de
  catégories/articles, bande de quantité 2–9, panneau ticket sombre « Total / Valider »,
  barre code-barres / argent client / à rendre, paiements mixtes, crédit, remises avec
  autorisation, attente/reprise, impression ticket/facture.
- Écran de connexion avec pavé numérique PIN, identifiant/mot de passe et badge RFID (optionnel).
- « Menu de gestion » à icônes rondes regroupant tous les modules.
- Modules : articles, catégories/marques/unités, stocks, lots/FEFO, transferts, inventaires,
  fournisseurs, commandes, réceptions, retours fournisseurs, clients/crédits, sessions de
  caisse, dépenses/recettes, rapports, tableau de bord, utilisateurs/rôles, paramètres,
  boutiques/entrepôts/caisses, journal d'audit, sauvegardes/restauration.
- Types de commerce : alimentation, boutique, pharmacie, quincaillerie, dépôt de boissons,
  cosmétique, informatique, papeterie, pièces détachées.
- Suite de tests automatisés (57 tests) et documentation complète.
