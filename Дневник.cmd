@echo off
cd /d "%~dp0"
python mobile\desktop.py
if errorlevel 1 pause
