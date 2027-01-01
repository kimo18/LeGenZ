@echo off
setlocal
cd /d "%~dp0"
if exist "%LOCALAPPDATA%\Programs\DockerDesktop\resources\bin\docker.exe" set "PATH=%LOCALAPPDATA%\Programs\DockerDesktop\resources\bin;%PATH%"
where docker >nul 2>&1 || (echo Install Docker Desktop and start Linux containers first. & pause & exit /b 1)
docker info >nul 2>&1
if errorlevel 1 (
 echo Docker is installed but the engine is unavailable.
 echo Open Docker Desktop, finish first-run setup and wait until the engine is running.
 echo If WSL 2 reports virtualization errors, check firmware virtualization and restart Windows.
 pause
 exit /b 1
)
echo Starting the local LeGenZ server. The first build downloads the container images.
docker compose up -d --build --wait
if errorlevel 1 (
 echo The host did not start. Check the build output and service logs.
 docker compose ps -a
 pause
 exit /b 1
)
docker compose ps
echo Start Play LeGenZ.cmd. Use the local address shown on the login screen.
pause
