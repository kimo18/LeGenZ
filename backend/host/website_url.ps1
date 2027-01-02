$ErrorActionPreference = 'Stop'
Push-Location (Join-Path $PSScriptRoot '../..')
try {
    for ($n=0; $n -lt 15; $n++) {
        $json = docker compose --profile website exec -T frontend wget -qO- -T 3 http://ngrok:4040/api/tunnels
        if ($LASTEXITCODE -eq 0 -and $json) {
            $link = ($json | ConvertFrom-Json).tunnels.public_url | Where-Object { $_ -like 'https://*' } | Select-Object -First 1
            if ($link) { Write-Output $link; return }
        }
        Start-Sleep -Seconds 2
    }
    throw 'No active ngrok URL. Check your agent authtoken and ngrok account.'
} finally {
    Pop-Location
}
