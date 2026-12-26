@echo off
REM Creates a junction to a folder outside test-docs. No admin rights needed.
cd /d "%~dp0"
if exist outside-link (echo outside-link already exists & goto :eof)
mklink /J outside-link "%~dp0..\outside-folder"
