@echo off
setlocal
cd /d "%~dp0"
set "engine=%~dp0.tools\godot\Godot_v4.8-stable_win64.exe"
if exist "%engine%" goto launch
where godot.exe >nul 2>&1
if not errorlevel 1 (
    set "engine=godot.exe"
    goto launch
)

echo LeGenZ uses Godot 4.8. The portable Windows x64 editor stays in .tools.
choice /C YN /M "Download Godot from its official GitHub release (70 MB)"
if errorlevel 2 goto manual
if not exist ".tools" mkdir ".tools"
curl.exe --fail --location --retry 2 --output ".tools\godot-4.8.zip" "https://github.com/godotengine/godot-builds/releases/download/4.8-stable/Godot_v4.8-stable_win64.exe.zip"
if errorlevel 1 goto manual
echo Verifying and extracting Godot...
set "PSModulePath=%SystemRoot%\System32\WindowsPowerShell\v1.0\Modules"
powershell.exe -NoProfile -Command "$ErrorActionPreference = 'Stop'; $zip = '.tools\godot-4.8.zip'; if ((Get-FileHash -LiteralPath $zip -Algorithm SHA512).Hash -ne '77434F7784AF1CDEC189904028A8BA1FE491C101D95EED480F9FE09D960EB33C06BD1115B03F5AD70A644315973B869296EB1CC9B8BE45940B0ACCE4A0DD9B7A') {throw 'Godot checksum mismatch'}; Expand-Archive -LiteralPath $zip -DestinationPath '.tools\godot' -Force"
if errorlevel 1 goto manual
if not exist "%engine%" goto manual

:launch
start "" /wait "%engine%" --headless --path game --import
if errorlevel 1 goto manual
start "" "%engine%" --path game
exit /b 0

:manual
echo To play manually, import game\project.godot in Godot 4.8 and press F5.
pause
exit /b 1
