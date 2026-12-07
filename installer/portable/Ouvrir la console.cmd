@echo off
rem Ouvre la console MARWA SERVER MANAGER (demande les droits administrateur si nécessaire).
cd /d "%~dp0"
start "" marwa-server-manager.exe gui
