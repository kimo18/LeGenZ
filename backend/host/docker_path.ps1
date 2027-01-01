# Resolve the CLI even when this terminal predates a per-user Docker Desktop install.
$command = Get-Command docker -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
if ($command) {
    return $command.Source
}
if ($env:LOCALAPPDATA) {
    $local = Join-Path $env:LOCALAPPDATA 'Programs\DockerDesktop\resources\bin\docker.exe'
    if (Test-Path -LiteralPath $local -PathType Leaf) { return $local }
}
throw 'Docker CLI unavailable. Install Docker Desktop or Docker Engine with Compose.'
