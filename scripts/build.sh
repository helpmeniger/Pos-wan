#!/usr/bin/env bash
# Construit MARWA SERVER MANAGER pour Windows 64 bits : exécutable + version portable (zip).
# Usage : scripts/build.sh [version]
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="${1:-1.0.0}"
export GOTOOLCHAIN=local CGO_ENABLED=0
OUT=dist
EXE=marwa-server-manager.exe
rm -rf "$OUT" && mkdir -p "$OUT/portable/MARWA-Server-Manager"

echo "== Tests"
go vet ./...
go test -count=1 ./...

echo "== Compilation windows/amd64 $VERSION"
GOOS=windows GOARCH=amd64 go build -trimpath \
  -ldflags "-s -w -X github.com/helpmeniger/pos-wan/internal/engine.Version=$VERSION" \
  -o "$OUT/$EXE" ./cmd/marwa-server-manager

P="$OUT/portable/MARWA-Server-Manager"
cp "$OUT/$EXE" "$P/"
cp installer/portable/*.cmd "$P/"
cp docs/LISEZMOI.txt "$P/LISEZMOI.txt"
for d in database config logs backups certificates projects modules services resources reports; do mkdir -p "$P/$d"; done
(cd "$OUT/portable" && zip -qr "../MARWA-Server-Manager-$VERSION-portable.zip" MARWA-Server-Manager)
( cd "$OUT" && sha256sum "$EXE" "MARWA-Server-Manager-$VERSION-portable.zip" > SHA256SUMS.txt )
echo "== Résultat"
ls -la "$OUT"
