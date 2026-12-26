# Module Boutique en ligne

Vos articles sur une page publique pour vos clients : photo, description, prix, disponibilité,
panier, commande et reçu automatique. Les commandes arrivent dans POS Marwa où le caissier
les vérifie, les valide, les encaisse (le stock diminue) puis les livre.

## Installation
Configuration → Modules → « Boutique en ligne » → Installer. Puis
Boutique en ligne → Réglages : choisir la **caisse de la boutique en ligne** (son entrepôt
fournit le stock affiché), la couleur, la livraison et ses frais, le numéro WhatsApp.

Adresse de la boutique : `https://votre-site/…/boutique` (QR code dans les réglages).

## Circuit d'une commande
1. **Nouvelle** : le client commande. Prix et stock recalculés par le serveur ; les quantités
   sont **réservées** (elles disparaissent du stock affiché en ligne) mais le stock réel ne bouge pas.
   Le client reçoit un **reçu** avec QR code et suivi (lien secret).
2. **Validée** : le caissier a vérifié la commande (stock réel de son entrepôt affiché par ligne).
3. **Encaissée** : une vente normale est créée dans la caisse du caissier (ticket, rapports,
   clôture) ; le **stock diminue** ; les frais de livraison sont une recette de caisse à part.
4. **Livrée / retirée**.

Annulation possible tant que la commande n'est pas encaissée (les réservations sont libérées).
Après encaissement : annulation ou retour sur la vente (menu Ventes).

## Suivi des commandes en temps réel (1.2.0)

La page **Commandes en ligne** se met à jour toute seule : toutes les 5 secondes quand elle est affichée, 15 secondes
depuis les autres pages (bulle + son), 60 secondes quand l'onglet est caché. Fonctionne tel quel sur un hébergement
mutualisé comme o2switch : ce sont de petites requêtes ordinaires (pas de WebSocket, pas de service à lancer), qui
ne prolongent pas la session et ne sont jamais mises en cache. Rien à régler dans cPanel.

## Couleur, Google, recherche par photo, historique (1.3.0)

- **Couleur** (Réglages) : boutons, bandeau d'accueil, liens et cases cochées de la boutique.
- **Google** : une page par article (`/boutique/article/N`), plan du site `/boutique/sitemap.xml` à déclarer dans
  Google Search Console, `robots.txt` (seule la boutique est ouverte), code de vérification Google dans les Réglages.
  `robots.txt` n'est lu par Google qu'à la racine du domaine : installez POS Marwa à la racine (ou sur un
  sous-domaine) pour qu'il serve. L'apparition dans Google prend de quelques jours à quelques semaines et dépend
  de Google, pas du logiciel.
- **Recherche par photo** : apprise à partir des photos des fiches (Réglages → « Recherche par photo » ; démarre
  seule quand la page est ouverte et que des photos sont nouvelles). Nécessite le dossier `addons/vision` (livré avec
  POS Marwa, module pas forcément activé). Calcul local dans le navigateur, photo du client jamais envoyée.
  Ce sont des **propositions** classées par ressemblance : la qualité dépend des photos des fiches (article seul,
  de face, fond uni) ; des articles presque identiques peuvent être confondus.
- **Historique** : commandes passées sur l'appareil rattachées au compte (lien secret + même numéro de téléphone).

## Vitrine aux couleurs de l'entreprise (1.4.0)

Menu **Boutique en ligne → Vitrine (page d'accueil)** (droit « Réglages de la boutique ») :

1. **Style et couleurs** : activer la vitrine, style Élégant ou Moderne, couleur d'accent (dorures) et fond clair.
   La couleur principale reste celle des Réglages.
2. **Bandeau principal** : photo, titre, mot en écriture dorée, phrase, texte du bouton.
3. **Engagements** (4) : icône + texte.
4. **Collections** (8) : nom, image, catégorie ouverte au clic.
5. **Blocs promotionnels** (4) : titre, texte, bouton, lien (catégorie, catalogue ou WhatsApp), photo.
6. **Pied de page** : phrase dorée, information (livraison, point relais), signature.

Chaque image s'ajoute par **fichier** (galerie ou appareil photo sur téléphone) ou par **adresse web** : clic droit
sur une image en ligne → « Copier l'adresse de l'image », puis coller. Le serveur télécharge l'image, la vérifie,
la ré-encode et la garde (les pages de la boutique n'affichent jamais d'image d'un autre site). N'utilisez que des
images dont vous avez le droit d'usage : vos photos, ou des banques d'images libres de droits.

**Modèle (.zip)** : « Exporter la vitrine » pour la sauvegarder ou la recopier sur une autre installation, « Importer »
pour la reprendre (les collections sont reliées aux catégories de même nom).

Polices : Playfair Display et Great Vibes (SIL Open Font License 1.1, fichiers `public/fonts/OFL-*.txt`), servies par
la boutique elle-même.

## Sécurité
Pas de compte client ni de paiement en ligne : le paiement se fait au retrait ou à la livraison.
Anti-robot (champ piège), 6 commandes par heure au plus par connexion, médicaments sur
ordonnance et articles réservés au restaurant jamais publiés. Les données des clients (nom,
téléphone, adresse) servent uniquement à traiter la commande (loi n° 2017-28).

## Vitrine 1.5 : slogan, marques, « À propos »

Dans **Boutique en ligne → Vitrine** :
- **Slogan** (carte « Bandeau principal ») : affiché sous la photo, phrase par phrase.
- **Nos marques** : pour chaque marque, l'univers (écrit à l'identique pour les marques d'un même univers), le nom,
  une description courte, une présentation facultative, l'action au clic et la photo. Utilisez des photos dont vous
  avez le droit d'usage (photos de vos produits, visuels fournis par la marque ou votre fournisseur).
- **À propos** : titre, texte (ligne vide entre les paragraphes ; une phrase courte seule devient un intertitre),
  citation et photo. La section s'affiche en bas de la page d'accueil, avec un lien dans l'en-tête.

