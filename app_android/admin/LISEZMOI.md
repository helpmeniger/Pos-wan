# HELP-ME Admin — gestion des comptes étudiants

Application Android séparée (module `:admin`, paquet `com.hightechniger.help_me.admin`) pour :

- **créer** un compte étudiant (e-mail + mot de passe, nom, téléphone, ville, note) — le mot de passe peut être généré,
  et les identifiants sont envoyés à l'étudiant par WhatsApp ou copiés ;
- **activer / désactiver** un compte (interrupteur sur chaque ligne) — un compte désactivé ne peut plus se connecter
  et sa session ouverte est fermée à distance ;
- **libérer l'appareil** : permet à l'étudiant de se connecter sur un autre téléphone ;
- modifier les informations, envoyer un lien de nouveau mot de passe, écrire sur WhatsApp, supprimer la fiche ;
- rechercher (nom, e-mail, téléphone, ville) et filtrer (actifs, désactivés, en ligne), avec les compteurs.

## Mise en place (une seule fois)

1. **Firebase** : par défaut l'application admin utilise la configuration de l'application élève
   (`app/google-services.json`, même projet Firebase). Conseillé : dans la console Firebase, *Paramètres du projet ›
   Ajouter une application Android* avec le paquet `com.hightechniger.help_me.admin`, puis placer le
   `google-services.json` téléchargé dans `app_android/admin/`. Ne pas mettre ce fichier dans le dépôt.
2. **Compte administrateur** : créer (ou réutiliser) un utilisateur dans *Authentication*, copier son UID, puis dans
   *Firestore* créer la collection `admins` avec un document dont l'identifiant est cet UID (contenu libre, par exemple
   `nom: "HELP-ME"`). Sans ce document, l'application refuse la connexion et affiche l'UID à ajouter.
3. **Règles de sécurité** : publier `app_android/firestore.rules` (*Firestore › Règles*).
   Elles réservent la création, la lecture de tous les comptes et l'activation aux administrateurs.

## Fonctionnement des comptes (application élève)

| Champ Firestore `users/{uid}` | Sens |
|---|---|
| `isActive` | `true` : l'étudiant peut se connecter. `false` : connexion refusée (« Compte désactivé ») et session fermée. |
| `isOnline` | `true` : une session est ouverte sur un téléphone ; un autre téléphone est refusé tant que l'appareil n'est pas libéré. |
| `email`, `name`, `phone`, `city`, `note`, `createdAt`, `createdBy` | Informations de la fiche. |

À noter : quand un étudiant se déconnecte de l'application, celle-ci passe `isActive` à `false` (règle existante,
pour éviter le partage de compte) : il faut alors le réactiver depuis HELP-ME Admin.

## Compiler

```
./gradlew :admin:assembleRelease     # ou :admin:assembleDebug
```
La signature de publication utilise le même `keystore.properties` que l'application élève.
