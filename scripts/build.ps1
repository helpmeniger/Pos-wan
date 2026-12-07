# Construit MARWA SERVER MANAGER sous Windows (exécutable, version portable, installateur si Inno Setup est présent).
param([string]$Version = "1.0.0")
$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")
$env:CGO_ENABLED = "0"
$out = "dist"
if (Test-Path $out) { Remove-Item $out -Recurse -Force }
New-Item -ItemType Directory -Force "$out\portable\MARWA-Server-Manager" | Out-Null

go vet ./...
go test -count=1 ./...
if ($LASTEXITCODE -ne 0) { throw "Tests en échec" }

go build -trimpath -ldflags "-s -w -X github.com/helpmeniger/pos-wan/internal/engine.Version=$Version" -o "$out\marwa-server-manager.exe" ./cmd/marwa-server-manager
if ($LASTEXITCODE -ne 0) { throw "Compilation en échec" }

$p = "$out\portable\MARWA-Server-Manager"
Copy-Item "$out\marwa-server-manager.exe" $p
Copy-Item installer\portable\*.cmd $p
Copy-Item docs\LISEZMOI.txt $p
foreach ($d in "database","config","logs","backups","certificates","projects","modules","services","resources","reports") { New-Item -ItemType Directory -Force "$p\$d" | Out-Null }
Compress-Archive -Path $p -DestinationPath "$out\MARWA-Server-Manager-$Version-portable.zip" -Force

$iscc = @("${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe", "$env:ProgramFiles\Inno Setup 6\ISCC.exe") | Where-Object { Test-Path $_ } | Select-Object -First 1
if ($iscc) {
  & $iscc "/DAppVersion=$Version" "/DSourceExe=$((Resolve-Path "$out\marwa-server-manager.exe").Path)" "/O$((Resolve-Path $out).Path)" installer\marwa-server-manager.iss
  if ($LASTEXITCODE -ne 0) { throw "Inno Setup en échec" }
} else {
  Write-Warning "Inno Setup 6 introuvable : installateur non généré (choco install innosetup)."
}
Get-FileHash "$out\*.exe","$out\*.zip" -Algorithm SHA256 | Format-Table -AutoSize | Out-String | Set-Content "$out\SHA256SUMS.txt"
Get-ChildItem $out
