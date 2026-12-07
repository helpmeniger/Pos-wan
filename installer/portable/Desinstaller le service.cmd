@echo off
rem Supprime le service Windows. Les données (base, certificats, sauvegardes, journaux) sont conservées.
cd /d "%~dp0"
net session >nul 2>&1 || (powershell -NoProfile -Command "Start-Process -Verb RunAs -FilePath \"%~f0\"" & exit /b)
marwa-server-manager.exe uninstall
pause
