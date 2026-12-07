# Marwa Zakat al-Mal (module `zakat` 1.1.0, POS Marwa 3.17)

Calcule la **zakat du commerce** (zakat al-tijâra) à partir des données de POS Marwa, à tout moment,
et garde la trace de chaque année arrêtée et des versements. Menu **Trésorerie & banques → Zakat al-Mal**
(propriétaire).

## Règle appliquée
Avis majoritaire des écoles juridiques, dont l'école **malikite** suivie au Niger, et norme AAOIFI n° 35 :

| | Compté | D'où vient le montant |
|---|---|---|
| 1. Liquidités | espèces des caisses ouvertes, clôtures pas encore versées, comptes banque / coffre / propriétaire / mobile money | caisse, module Banques et coffres |
| 2. Marchandises | stock destiné à la vente, à sa **valeur marchande** du jour (prix de gros, sinon prix de vente ; réglable) ; lots périmés ou rappelés retirés | stock |
| 3. Créances | clients qui doivent (créances douteuses à part, non comptées par défaut), avances faites aux fournisseurs | comptes clients et fournisseurs |
| 4. Dettes (déduites) | dettes fournisseurs, avances et avoirs des clients, autres dettes exigibles saisies | comptes, saisie |

- **Assiette** = 1 + 2 + 3 − 4. **Nisab** = 85 g d'or (ou 595 g d'argent) × prix du gramme saisi.
- **Zakat** = 2,5 % de l'assiette si elle atteint le nisab, au terme de l'**année lunaire** (hawl, dates de l'hégire,
  calendrier Umm al-Qura). Année solaire au choix : 2,577 %.
- Non soumis : biens d'exploitation (local, matériel, véhicules) — notés pour mémoire.
- **Intérêts bancaires (riba)** reçus pendant le hawl : retirés de l'assiette, signalés comme à donner en totalité.
- Le **chiffre d'affaires** et les entrées / sorties de l'année (ventes, retours, achats, dépenses, recettes) sont
  affichés avec le capital du début et ce qui reste : ils expliquent l'évolution du capital, la zakat ne porte
  pas sur eux.

## Trésorerie : lue dans POS Marwa, en lecture seule
Le module n'ouvre, ne clôture et ne modifie aucune caisse. Il lit ce que POS Marwa a enregistré, dans les deux modes :
- **avec ouverture / clôture** (réglage « Exiger une caisse ouverte pour vendre ») : sessions de caisse et leurs mouvements ;
- **sans ouverture** : ventes, règlements et dépenses enregistrés sans session (`cash_movements`).

L'argent est rangé dans trois réservoirs ; un transfert de l'un à l'autre ne crée aucune richesse :

| Réservoir | Calcul |
|---|---|
| Caisses ouvertes | fond + espèces de la session (comme à la clôture) |
| Espèces hors des caisses, pas encore déposées | clôtures − fonds de caisse remis à l'ouverture + opérations en espèces sans session + sorties de caisse − apports en caisse − versements et dépôts en espèces + retraits en espèces |
| Comptes (Banques et coffres) | soldes ; un virement entre comptes s'annule de lui-même |

- Encaissements carte, virement, chèque, mobile money : jamais ajoutés au hasard. S'il existe un compte du même genre,
  son solde est utilisé (à tenir à jour) ; sinon la donnée est affichée comme « non récupérée ».
- Si de l'argent est sorti sans être enregistré, un **constat** facultatif des espèces réellement détenues hors des
  caisses sert de nouveau point de départ (simple déclaration : aucune caisse n'est touchée).
- Les éléments saisis à la main ne doivent concerner que des soldes absents de POS Marwa.

## Utilisation
1. **Réglages** : début du hawl, nisab (or / argent), prix du gramme du jour, valeur des marchandises.
2. **Ce que POS Marwa ne connaît pas** : épargne hors POS, marchandises non suivies, prêts accordés, dettes
   (salaires, loyer, impôts), biens d'exploitation.
3. Le calcul s'affiche et se met à jour à chaque ouverture ; une alerte apparaît 15 jours avant la fin du hawl.
4. **Arrêter la zakat de l'année** : le calcul est conservé tel quel (n° ZKAAAA-…), imprimable ; le hawl
   suivant commence à la fin de celui-ci. Refusé si le prix du gramme date de plus de 30 jours.
5. **Versements** par catégorie de bénéficiaires (Coran 9:60), avec reste à verser. Option : enregistrer aussi
   en dépense « Zakat » et sortir l'argent de la caisse ouverte. Un versement erroné s'annule avec un motif
   (la dépense est contrepassée), jamais effacé.

## Limites
- Les soldes sont ceux du jour du calcul : POS Marwa ne reconstitue pas les soldes d'une date passée.
- Le calcul dépend des données saisies (stock, prix, comptes). Situations particulières (associés,
  dettes à long terme, biens personnels, bétail, récoltes, or porté) : demandez l'avis d'un savant.
- Bénéficiaires : données personnelles protégées par la loi n° 2017-28 ; ne nommez une personne que si nécessaire.
