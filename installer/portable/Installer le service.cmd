@echo off
rem Installe MARWA SERVER MANAGER comme service Windows (démarrage automatique). Données conservées dans ce dossier.
cd /d "%~dp0"
net session >nul 2>&1 || (powershell -NoProfile -Command "Start-Process -Verb RunAs -FilePath \"%~f0\"" & exit /b)
marwa-server-manager.exe install
pause
