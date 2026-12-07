# Test d'intégration Windows (à exécuter en administrateur, sur une machine de test ou un runner CI).
# Vérifie : installation du service, démarrage automatique, console locale, diagnostic réel, absence de
# modification du pare-feu sans autorisation, désinstallation avec conservation des données.
param([string]$Exe = "dist\marwa-server-manager.exe")
$ErrorActionPreference = "Stop"
function Check($cond, $msg) { if (-not $cond) { throw "ÉCHEC : $msg" } else { Write-Host "OK : $msg" } }

$root = Join-Path $env:TEMP ("marwa-it-" + [guid]::NewGuid().ToString("N").Substring(0, 8))
New-Item -ItemType Directory $root | Out-Null
Copy-Item $Exe $root
$bin = Join-Path $root "marwa-server-manager.exe"
$rulesBefore = (Get-NetFirewallRule | Measure-Object).Count
$profilesBefore = (Get-NetFirewallProfile | Where-Object Enabled -eq $true | Measure-Object).Count

& $bin version
Check ($LASTEXITCODE -eq 0) "l'exécutable démarre"

& $bin install
Check ($LASTEXITCODE -eq 0) "installation du service"
$svc = Get-Service MarwaServerManager
Check ($svc.Status -eq "Running") "service démarré"
Check ((Get-CimInstance Win32_Service -Filter "Name='MarwaServerManager'").StartMode -eq "Auto") "démarrage automatique"

$state = $null
for ($i = 0; $i -lt 30 -and -not $state; $i++) {
  try { $state = Invoke-RestMethod "http://127.0.0.1:8787/api/auth/state" } catch { Start-Sleep 1 }
}
Check ($state -ne $null -and $state.setup_required) "console locale disponible (premier démarrage)"
try { Invoke-WebRequest "http://127.0.0.1:8787/api/dashboard" -UseBasicParsing | Out-Null; $code = 200 } catch { $code = $_.Exception.Response.StatusCode.value__ }
Check ($code -eq 401) "API protégée par authentification"
Check (Test-Path (Join-Path $root "database\server_manager.db")) "base SQLite créée à côté de l'exécutable"
$acl = (Get-Acl (Join-Path $root "certificates")).Access | Where-Object { $_.IdentityReference -match "Users|Utilisateurs" }
Check (-not $acl) "dossier des certificats inaccessible aux utilisateurs standard"

$json = & $bin diagnose --json --home $root 2>$null | Out-String
$d = $json | ConvertFrom-Json
Check ($d.findings.Count -gt 0) "diagnostic réel exécuté ($($d.summary))"
Check (($d.findings | Where-Object code -eq "SYS_OK").Count -eq 1) "version de Windows reconnue"
$rulesAfter = (Get-NetFirewallRule | Measure-Object).Count
Check ($rulesBefore -eq $rulesAfter) "aucune règle de pare-feu créée sans autorisation"
Check ((Get-NetFirewallProfile | Where-Object Enabled -eq $true | Measure-Object).Count -ge $profilesBefore) "aucun profil du pare-feu désactivé"

& $bin uninstall
Check ($LASTEXITCODE -eq 0) "désinstallation du service"
Check (-not (Get-Service MarwaServerManager -ErrorAction SilentlyContinue)) "service supprimé"
Check (Test-Path (Join-Path $root "database\server_manager.db")) "données conservées après désinstallation"
Write-Host "Tous les tests d'intégration Windows sont réussis."
