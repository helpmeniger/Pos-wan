; Installateur MARWA SERVER MANAGER (Inno Setup 6)
; Compilation : ISCC.exe /DAppVersion=1.0.0 /DSourceExe=C:\chemin\marwa-server-manager.exe installer\marwa-server-manager.iss

#ifndef AppVersion
  #define AppVersion "1.0.0"
#endif
#ifndef SourceExe
  #define SourceExe "..\dist\marwa-server-manager.exe"
#endif

[Setup]
AppId={{7D3C2A61-5B1E-4C2F-9E3A-4A9D2B6F8C10}
AppName=MARWA SERVER MANAGER
AppVersion={#AppVersion}
AppVerName=MARWA SERVER MANAGER {#AppVersion}
AppPublisher=MARWA
DefaultDirName={commonpf64}\MARWA Server Manager
DefaultGroupName=MARWA Server Manager
DisableProgramGroupPage=yes
PrivilegesRequired=admin
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0.10240
OutputBaseFilename=MARWA-Server-Manager-{#AppVersion}-setup
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
UninstallDisplayName=MARWA SERVER MANAGER
UninstallDisplayIcon={app}\marwa-server-manager.exe
CloseApplications=no
SetupLogging=yes

[Languages]
Name: "french"; MessagesFile: "compiler:Languages\French.isl"

[Tasks]
Name: "service"; Description: "Installer et démarrer le service Windows (fonctionnement permanent, recommandé)"; Flags: checkedonce
Name: "desktopicon"; Description: "Créer un raccourci sur le bureau"; Flags: unchecked

[Dirs]
; Données à côté de l'exécutable (organisation portable). Les dossiers sensibles reçoivent une ACL
; « Administrateurs + SYSTEM » au premier démarrage du moteur.
Name: "{app}\database"; Flags: uninsneveruninstall
Name: "{app}\config"; Flags: uninsneveruninstall
Name: "{app}\logs"; Flags: uninsneveruninstall
Name: "{app}\backups"; Flags: uninsneveruninstall
Name: "{app}\certificates"; Flags: uninsneveruninstall
Name: "{app}\projects"; Flags: uninsneveruninstall
Name: "{app}\modules"
Name: "{app}\services"
Name: "{app}\resources"
Name: "{app}\reports"; Flags: uninsneveruninstall

[Files]
Source: "{#SourceExe}"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\docs\LISEZMOI.txt"; DestDir: "{app}"; Flags: ignoreversion isreadme

[Icons]
Name: "{group}\MARWA Server Manager"; Filename: "{app}\marwa-server-manager.exe"; Parameters: "gui"
Name: "{group}\Lisez-moi"; Filename: "{app}\LISEZMOI.txt"
Name: "{commondesktop}\MARWA Server Manager"; Filename: "{app}\marwa-server-manager.exe"; Parameters: "gui"; Tasks: desktopicon

[Run]
Filename: "{app}\marwa-server-manager.exe"; Parameters: "install"; StatusMsg: "Installation du service Windows..."; Flags: runhidden waituntilterminated; Tasks: service
Filename: "{app}\marwa-server-manager.exe"; Parameters: "gui"; Description: "Ouvrir la console d'administration"; Flags: postinstall nowait skipifsilent

[UninstallRun]
Filename: "{app}\marwa-server-manager.exe"; Parameters: "uninstall"; Flags: runhidden waituntilterminated; RunOnceId: "RemoveService"

[Code]
// Mise à jour : arrêter le service avant de remplacer l'exécutable (il est redémarré par « install »).
function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  Code: Integer;
  Exe: String;
begin
  Result := '';
  Exe := ExpandConstant('{app}\marwa-server-manager.exe');
  if FileExists(Exe) then
    Exec(Exe, 'stop', '', SW_HIDE, ewWaitUntilTerminated, Code);
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usPostUninstall then
    MsgBox('Le service a été supprimé. Les données (base de données, certificats, sauvegardes, journaux) sont conservées dans ' +
      ExpandConstant('{app}') + '. Supprimez ce dossier manuellement si vous n''en avez plus besoin.', mbInformation, MB_OK);
end;
