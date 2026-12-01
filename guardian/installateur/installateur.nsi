; MARWA GUARDIAN — installateur Windows (NSIS 3)
;   makensis -DVERSION=x.y.z -DSOURCE=<dossier des .exe> -DSORTIE=<Installer-MARWA-GUARDIAN.exe> installateur.nsi
; Construit par guardian/construire.sh.
;
; - Installe les programmes dans « C:\Program Files\MARWA GUARDIAN ».
; - Installe le service Windows « MarwaGuardian » : démarre avec l'ordinateur, sans session ouverte, relancé
;   automatiquement s'il s'arrête. La surveillance ne dépend d'aucune fenêtre.
; - Notificateur lancé à chaque ouverture de session (alertes dans le centre de notifications).
; - Mise à jour : le service est arrêté, les programmes remplacés, l'historique et les réglages conservés.
; - Désinstallation : l'historique (C:\ProgramData\MarwaGuardian) est conservé.
; - Ne désactive jamais l'antivirus, SmartScreen, l'UAC ni le pare-feu ; n'ouvre aucun port vers le réseau.

Unicode true
ManifestSupportedOS all
ManifestDPIAware true
RequestExecutionLevel admin
SetCompressor /SOLID lzma

!ifndef VERSION
  !define VERSION "0.0.0"
!endif
!ifndef SORTIE
  !define SORTIE "Installer-MARWA-GUARDIAN.exe"
!endif
!ifndef SOURCE
  !define SOURCE "."
!endif
!define PRODUIT "MARWA GUARDIAN"
!define CLE "Software\MarwaGuardian"
!define CLE_DESINSTALL "Software\Microsoft\Windows\CurrentVersion\Uninstall\MarwaGuardian"

!include MUI2.nsh
!include LogicLib.nsh
!include x64.nsh
!include WinVer.nsh
!include nsDialogs.nsh
!include StrFunc.nsh
${StrStr}

Name "${PRODUIT}"
Caption "Installation de ${PRODUIT} ${VERSION}"
OutFile "${SORTIE}"
InstallDir "$PROGRAMFILES64\MARWA GUARDIAN"
BrandingText "MARWA GUARDIAN ${VERSION} — votre caisse protégée, vos données en sécurité"
VIProductVersion "${VERSION}.0"
VIAddVersionKey /LANG=1036 "ProductName" "MARWA GUARDIAN"
VIAddVersionKey /LANG=1036 "FileDescription" "Installation de MARWA GUARDIAN (surveillance et protection des données de POS Marwa)"
VIAddVersionKey /LANG=1036 "CompanyName" "Mahamadou Hamidou (Mohamed)"
VIAddVersionKey /LANG=1036 "LegalCopyright" "© 2026 Mahamadou Hamidou (Mohamed)"
VIAddVersionKey /LANG=1036 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=1036 "ProductVersion" "${VERSION}"

!define MUI_ICON "guardian.ico"
!define MUI_UNICON "guardian.ico"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE "Installation de MARWA GUARDIAN ${VERSION}"
!define MUI_WELCOMEPAGE_TEXT "MARWA GUARDIAN surveille en permanence ce PC et POS Marwa : santé de l'ordinateur, arrêts anormaux, base de données, sauvegardes et copies sur clé USB.$\r$\n$\r$\nIl s'installe comme service Windows : il démarre avec l'ordinateur, même sans session ouverte, et se relance tout seul s'il s'arrête. Aucune fenêtre ne doit rester ouverte.$\r$\n$\r$\nRien n'est envoyé sur Internet."
!define MUI_FINISHPAGE_TITLE "MARWA GUARDIAN est installé"
!define MUI_FINISHPAGE_TEXT "La surveillance est en marche et démarrera avec Windows.$\r$\n$\r$\nPour ouvrir la console plus tard : raccourci « MARWA GUARDIAN » sur le bureau ou dans le menu Démarrer."
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "Ouvrir la console MARWA GUARDIAN"
!define MUI_FINISHPAGE_RUN_FUNCTION OuvrirConsole

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
Page custom PageMotDePasse PageMotDePasseQuitter
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
UninstPage custom un.PageMotDePasse un.PageMotDePasseQuitter
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "French"

Var MiseAJour
Var ChampMdp1
Var ChampMdp2
Var MotDePasse
Var AncienneVersion
Var ChampActuel

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "MARWA GUARDIAN nécessite Windows 64 bits."
    Abort
  ${EndIf}
  ${IfNot} ${AtLeastWin10}
    MessageBox MB_ICONSTOP "MARWA GUARDIAN nécessite Windows 10 ou Windows 11."
    Abort
  ${EndIf}
  SetRegView 64
  StrCpy $MiseAJour "0"
  ReadRegStr $0 HKLM "${CLE}" "Dossier"
  ${If} $0 != ""
    StrCpy $INSTDIR $0
    StrCpy $MiseAJour "1"
    ReadRegStr $AncienneVersion HKLM "${CLE}" "Version"
  ${EndIf}
FunctionEnd

; ---------------------------------------------------------------- mot de passe de la console (nouvelle installation)
Function PageMotDePasse
  ${If} $MiseAJour == "1"
    ; Mise à jour : le mot de passe existant est conservé, mais il est demandé (protection contre le remplacement)
    StrCpy $0 $AncienneVersion 4
    ${If} $0 == "0.2."
    ${OrIf} $0 == "0.3."
    ${OrIf} $AncienneVersion == ""
      Abort ; versions sans protection : rien à vérifier
    ${EndIf}
    !insertmacro MUI_HEADER_TEXT "Mot de passe du gardien" "La mise à jour de MARWA GUARDIAN exige le mot de passe actuel."
    nsDialogs::Create 1018
    Pop $0
    ${NSD_CreateLabel} 0 0 100% 24u "Saisissez le mot de passe actuel de la console MARWA GUARDIAN."
    Pop $0
    ${NSD_CreatePassword} 0 30u 60% 13u ""
    Pop $ChampActuel
    ${NSD_SetFocus} $ChampActuel
    nsDialogs::Show
    Return
  ${EndIf}
  !insertmacro MUI_HEADER_TEXT "Mot de passe de la console" "Il protège la console MARWA GUARDIAN de cet ordinateur."
  nsDialogs::Create 1018
  Pop $0
  ${NSD_CreateLabel} 0 0 100% 30u "Choisissez le mot de passe administrateur de la console (8 caractères au moins). Gardez-le en lieu sûr : il sera demandé pour voir les alertes, les sauvegardes et changer les réglages."
  Pop $0
  ${NSD_CreateLabel} 0 36u 100% 10u "Mot de passe :"
  Pop $0
  ${NSD_CreatePassword} 0 48u 60% 13u ""
  Pop $ChampMdp1
  ${NSD_CreateLabel} 0 68u 100% 10u "Confirmer le mot de passe :"
  Pop $0
  ${NSD_CreatePassword} 0 80u 60% 13u ""
  Pop $ChampMdp2
  ${NSD_SetFocus} $ChampMdp1
  nsDialogs::Show
FunctionEnd

Function PageMotDePasseQuitter
  ${If} $MiseAJour == "1"
    ${NSD_GetText} $ChampActuel $0
    System::Call 'Kernel32::SetEnvironmentVariable(t "GUARDIAN_MOT_DE_PASSE", t r0)'
    nsExec::ExecToStack '"$INSTDIR\MarwaGuardian.exe" verifier-mdp'
    Pop $1
    Pop $2
    System::Call 'Kernel32::SetEnvironmentVariable(t "GUARDIAN_MOT_DE_PASSE", p 0)'
    ${If} $1 != 0
      MessageBox MB_ICONSTOP "Mot de passe du gardien incorrect : la mise à jour est refusée."
      Abort
    ${EndIf}
    Return
  ${EndIf}
  ${NSD_GetText} $ChampMdp1 $0
  ${NSD_GetText} $ChampMdp2 $1
  StrLen $2 $0
  ${If} $2 < 8
    MessageBox MB_ICONEXCLAMATION "Le mot de passe doit contenir au moins 8 caractères."
    Abort
  ${EndIf}
  ${If} $0 != $1
    MessageBox MB_ICONEXCLAMATION "Les deux mots de passe sont différents."
    Abort
  ${EndIf}
  StrCpy $MotDePasse $0
FunctionEnd

; ---------------------------------------------------------------- installation
Section "MARWA GUARDIAN" SecMain
  SectionIn RO
  SetRegView 64
  SetShellVarContext all

  ; Mise à jour : arrêt du service et des notificateurs pour pouvoir remplacer les programmes
  DetailPrint "Arrêt de la surveillance en cours (s'il y en a une)…"
  ; Service protégé (0.4 et plus) : droits par défaut rétablis pour pouvoir l'arrêter (mot de passe déjà vérifié)
  nsExec::Exec 'sc.exe sdset MarwaGuardian D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)(A;;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;BA)(A;;CCLCSWLOCRRC;;;IU)(A;;CCLCSWLOCRRC;;;SU)'
  Pop $0
  nsExec::ExecToLog 'sc.exe stop MarwaGuardian'
  Pop $0
  StrCpy $1 0
  ${Do}
    nsExec::ExecToStack 'sc.exe query MarwaGuardian'
    Pop $0
    Pop $2
    ${If} $0 != 0
      ${Break} ; service absent
    ${EndIf}
    ${StrStr} $4 $2 "STOPPED"
    ${If} $4 != ""
      ${Break}
    ${EndIf}
    IntOp $1 $1 + 1
    ${If} $1 > 30
      ${Break}
    ${EndIf}
    Sleep 500
  ${Loop}
  nsExec::Exec 'taskkill.exe /F /IM MarwaGuardian-Notificateur.exe'
  Pop $0

  SetOutPath "$INSTDIR"
  File "${SOURCE}\MarwaGuardian.exe"
  File "${SOURCE}\MarwaGuardian-Notificateur.exe"
  File "guardian.ico"
  File /nonfatal "${SOURCE}\LISEZ-MOI.txt"

  ; Service, droits du dossier de données, notificateur à l'ouverture de session, mot de passe, démarrage vérifié
  DetailPrint "Installation du service Windows « MarwaGuardian »…"
  ${If} $MotDePasse != ""
    System::Call 'Kernel32::SetEnvironmentVariable(t "GUARDIAN_MOT_DE_PASSE", t "$MotDePasse")'
  ${EndIf}
  nsExec::ExecToLog '"$INSTDIR\MarwaGuardian.exe" install'
  Pop $0
  System::Call 'Kernel32::SetEnvironmentVariable(t "GUARDIAN_MOT_DE_PASSE", p 0)'
  StrCpy $MotDePasse ""
  ${If} $0 != 0
    MessageBox MB_ICONSTOP "Le service MARWA GUARDIAN n'a pas pu démarrer (code $0).$\r$\n$\r$\nLe détail est affiché dans la liste ci-dessus et dans C:\ProgramData\MarwaGuardian\guardian.log.$\r$\nRelancez l'installateur ; si le problème persiste, envoyez ce fichier à l'assistance."
    Abort "Installation du service en échec"
  ${EndIf}

  ; Raccourcis : la console (aucune fenêtre noire)
  CreateShortcut "$DESKTOP\MARWA GUARDIAN.lnk" "$INSTDIR\MarwaGuardian-Notificateur.exe" "accueil" "$INSTDIR\guardian.ico"
  CreateDirectory "$SMPROGRAMS\MARWA GUARDIAN"
  CreateShortcut "$SMPROGRAMS\MARWA GUARDIAN\MARWA GUARDIAN.lnk" "$INSTDIR\MarwaGuardian-Notificateur.exe" "accueil" "$INSTDIR\guardian.ico"
  CreateShortcut "$SMPROGRAMS\MARWA GUARDIAN\Désinstaller MARWA GUARDIAN.lnk" "$INSTDIR\Desinstaller.exe"

  ; Notificateur pour la session ouverte maintenant (les suivantes : lancé par Windows à l'ouverture de session)
  Exec '"$INSTDIR\MarwaGuardian-Notificateur.exe" notificateur'

  WriteUninstaller "$INSTDIR\Desinstaller.exe"
  WriteRegStr HKLM "${CLE}" "Dossier" "$INSTDIR"
  WriteRegStr HKLM "${CLE}" "Version" "${VERSION}"
  WriteRegStr HKLM "${CLE_DESINSTALL}" "DisplayName" "MARWA GUARDIAN"
  WriteRegStr HKLM "${CLE_DESINSTALL}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${CLE_DESINSTALL}" "Publisher" "Mahamadou Hamidou (Mohamed)"
  WriteRegStr HKLM "${CLE_DESINSTALL}" "DisplayIcon" "$INSTDIR\guardian.ico"
  WriteRegStr HKLM "${CLE_DESINSTALL}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${CLE_DESINSTALL}" "UninstallString" '"$INSTDIR\Desinstaller.exe"'
  WriteRegDWORD HKLM "${CLE_DESINSTALL}" "NoModify" 1
  WriteRegDWORD HKLM "${CLE_DESINSTALL}" "NoRepair" 1
  DetailPrint "MARWA GUARDIAN ${VERSION} installé : la surveillance tourne."
SectionEnd

Function OuvrirConsole
  Exec '"$INSTDIR\MarwaGuardian-Notificateur.exe" console'
FunctionEnd

; ---------------------------------------------------------------- désinstallation (l'historique est conservé)
Var UnChamp
Var UnMdp
Function un.PageMotDePasse
  !insertmacro MUI_HEADER_TEXT "Mot de passe du gardien" "La désinstallation de MARWA GUARDIAN exige le mot de passe de la console."
  nsDialogs::Create 1018
  Pop $0
  ${NSD_CreateLabel} 0 0 100% 24u "MARWA GUARDIAN protège POS Marwa. Saisissez le mot de passe de la console pour le désinstaller."
  Pop $0
  ${NSD_CreatePassword} 0 30u 60% 13u ""
  Pop $UnChamp
  ${NSD_SetFocus} $UnChamp
  nsDialogs::Show
FunctionEnd

Function un.PageMotDePasseQuitter
  ${NSD_GetText} $UnChamp $UnMdp
  System::Call 'Kernel32::SetEnvironmentVariable(t "GUARDIAN_MOT_DE_PASSE", t "$UnMdp")'
  nsExec::ExecToStack '"$INSTDIR\MarwaGuardian.exe" verifier-mdp'
  Pop $1
  Pop $2
  ${If} $1 != 0
    System::Call 'Kernel32::SetEnvironmentVariable(t "GUARDIAN_MOT_DE_PASSE", p 0)'
    MessageBox MB_ICONSTOP "Mot de passe du gardien incorrect : la désinstallation est refusée."
    Abort
  ${EndIf}
FunctionEnd

Section "Uninstall"
  SetRegView 64
  SetShellVarContext all
  ; Le mot de passe (vérifié à la page précédente) est encore dans l'environnement : la commande le contrôle aussi
  nsExec::ExecToLog '"$INSTDIR\MarwaGuardian.exe" uninstall'
  Pop $0
  System::Call 'Kernel32::SetEnvironmentVariable(t "GUARDIAN_MOT_DE_PASSE", p 0)'
  ${If} $0 != 0
    MessageBox MB_ICONSTOP "La désinstallation a été refusée ou a échoué (code $0). Rien n'a été supprimé."
    Abort
  ${EndIf}
  nsExec::Exec 'taskkill.exe /F /IM MarwaGuardian-Notificateur.exe'
  Pop $0
  Sleep 1000
  Delete "$DESKTOP\MARWA GUARDIAN.lnk"
  RMDir /r "$SMPROGRAMS\MARWA GUARDIAN"
  Delete "$INSTDIR\MarwaGuardian.exe"
  Delete "$INSTDIR\MarwaGuardian-Notificateur.exe"
  Delete "$INSTDIR\guardian.ico"
  Delete "$INSTDIR\LISEZ-MOI.txt"
  Delete "$INSTDIR\Desinstaller.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKLM "${CLE_DESINSTALL}"
  DeleteRegKey HKLM "${CLE}"
  MessageBox MB_ICONINFORMATION "MARWA GUARDIAN est désinstallé.$\r$\n$\r$\nL'historique des alertes et les réglages sont conservés dans C:\ProgramData\MarwaGuardian (supprimez ce dossier vous-même si vous n'en avez plus besoin)."
SectionEnd
