# HELP-ME pour iPhone et iPad

Application iOS (SwiftUI, iOS 16 ou plus) du manuel connecté HELP-ME. Elle partage avec
l'application Android les cours (`course.json`), les images, les vidéos animées (`anim/`),
le simulateur Windows (`sim/`), le quiz (`questions.json`) et les pages « À propos » et
« Conditions d'utilisation ». Une modification de ces fichiers côté Android profite donc aux deux applications.

## Fonctions

- Connexion avec le compte créé dans l'application **HELP-ME Admin** (mêmes règles que sur Android :
  compte activé par HELP-ME, un seul téléphone à la fois, déconnexion automatique si le compte est désactivé).
- Premier démarrage : conditions d'utilisation, puis page « À propos », puis formulaire d'assistance.
- Scan d'un code-barres du manuel : la vidéo de la leçon démarre automatiquement ; en la fermant on retrouve le texte.
  Bouton **Vidéo** dans chaque leçon qui en possède une.
- 9 modules, progression « J'ai compris », simulateur Windows 11, quiz hors ligne, astuces et raccourcis.
- Formulaire étudiant envoyé par WhatsApp au **+227 92 08 12 82** (activation ou commande du manuel).

Non portées pour l'instant (Android seulement) : forum, quiz en ligne, assistant hors ligne, bloc-notes, jeux, champions, certificat.

## Construire l'application (sur un Mac)

1. Installer **Xcode 16** (App Store) puis XcodeGen : `brew install xcodegen`.
2. Dans la console Firebase du projet HELP-ME, ajouter une application **iOS** avec l'identifiant
   `com.hightechniger.helpme`, télécharger `GoogleService-Info.plist` et le copier dans `app_ios/HelpMe/`
   (ce fichier n'est jamais envoyé sur GitHub).
3. Dans le dossier `app_ios` : `xcodegen generate`, puis ouvrir `HelpMe.xcodeproj`.
4. Cible HelpMe > Signing & Capabilities : choisir l'équipe du compte **Apple Developer** (99 $/an).
5. Brancher un iPhone et cliquer sur ▶ pour l'essayer.
6. Publication : Product > Archive, puis Distribute App > App Store Connect (TestFlight puis App Store).

Sans `GoogleService-Info.plist`, l'application démarre et affiche un message expliquant qu'il manque la configuration Firebase.

## Vérification automatique

À chaque envoi sur GitHub, le workflow `.github/workflows/ios.yml` compile l'application sur un Mac de GitHub
(simulateur, sans signature) pour vérifier qu'il n'y a pas d'erreur.
