param([switch]$PrepareNative)
$ErrorActionPreference = 'Stop'
$docker = & (Join-Path $PSScriptRoot 'docker_path.ps1')
Push-Location (Join-Path $PSScriptRoot '../..')
try {
    $container = & $docker compose --profile public ps -q tunnel
    if (!$container) { throw 'Run Start Public Playtest.cmd first.' }
    $since = & $docker inspect --format '{{.State.StartedAt}}' $container
    if (!$since) { throw 'Cannot determine the tunnel start time.' }
    for ($n = 0; $n -lt 30; $n++) {
        $lines = & $docker compose --profile public logs --no-color --since $since tunnel
        $links = [regex]::Matches(($lines -join "`n"),'https://[a-z0-9-]+\.trycloudflare\.com\b')
        if ($links.Count -and ($lines -match 'Registered tunnel connection')) {
            $url = $links[$links.Count - 1].Value
            if ($PrepareNative) {
                Set-Content -LiteralPath 'Game/network/playtest_url.txt' -Value $url -Encoding Ascii
            }
            Write-Output $url
            return
        }
        Start-Sleep -Seconds 1
    }
    throw 'No active tunnel yet. Check docker compose --profile public logs tunnel.'
} finally {
    Pop-Location
}
