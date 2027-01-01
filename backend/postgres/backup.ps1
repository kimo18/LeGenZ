param([string]$Destination = (Join-Path $HOME ("LeGenZ-{0}.dump" -f (Get-Date -Format yyyyMMdd-HHmmss))))
$ErrorActionPreference = 'Stop'
$Destination = [IO.Path]::GetFullPath($Destination)
if (Test-Path -LiteralPath $Destination) { throw "Destination already exists." }
$engine = & (Join-Path $PSScriptRoot '../host/docker_path.ps1')
$archive = "/tmp/legenz-" + [guid]::NewGuid().ToString('N') + ".dump"
Push-Location (Join-Path $PSScriptRoot '../..')
try {
 & $engine compose exec -T postgres pg_dump -U legenz -d nakama -Fc -f $archive
 if ($LASTEXITCODE -ne 0) { throw 'Backup failed' }
 & $engine compose exec -T postgres pg_restore -l $archive | Out-Null
 if ($LASTEXITCODE -ne 0) { throw 'Archive check failed' }
 & $engine compose cp "postgres:$archive" "$Destination"
 if ($LASTEXITCODE -ne 0) { throw 'Copy failed' }
 Write-Output "Backup saved to $Destination"
} finally {
 & $engine compose exec -T postgres unlink "$archive" 2>$null
 Pop-Location
}
