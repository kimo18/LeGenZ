@echo off
setlocal
cd /d "%~dp0"
if exist "Game\builds\Windows\LeGenZ.exe" (
 start "" "Game\builds\Windows\LeGenZ.exe"
 exit /b
)
set "EDITOR="
for /f "delims=" %%f in ('where godot.exe 2^>nul') do set "EDITOR=%%f"
if not defined EDITOR for /d %%d in ("%USERPROFILE%\Downloads\Godot_v4.8*win64.exe") do if exist "%%d\%%~nxd" set "EDITOR=%%d\%%~nxd"
if not defined EDITOR (
 echo Import Game\project.godot with Godot 4.8 Standard and press F5.
 pause
 exit /b 1
)
"%EDITOR%" --headless --path Game --import
if errorlevel 1 exit /b 1
start "" "%EDITOR%" --path Game
