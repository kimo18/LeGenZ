param([Parameter(Mandatory=$true)][string]$Backup)
$ErrorActionPreference = 'Stop'
$source = (Resolve-Path -LiteralPath $Backup).Path
$testDB = "restore_check_" + [Guid]::NewGuid().ToString('N')
$engine = & (Join-Path $PSScriptRoot '../host/docker_path.ps1')
Push-Location (Join-Path $PSScriptRoot '../..')
try {
 & $engine compose cp "$source" "postgres:/tmp/$testDB.dump"
 if ($LASTEXITCODE -ne 0) { throw 'Could not copy backup' }
 & $engine compose exec -T postgres createdb -U legenz $testDB
 if ($LASTEXITCODE -ne 0) { throw 'Could not create disposable database' }
 try {
  & $engine compose exec -T postgres pg_restore --exit-on-error --no-owner -U legenz -d $testDB "/tmp/$testDB.dump"
  if ($LASTEXITCODE -ne 0) { throw 'Restore failed' }
  & $engine compose exec -T postgres psql -U legenz -d $testDB -c 'SELECT count(*) AS receipts FROM legenz.receipts'
  if ($LASTEXITCODE -ne 0) { throw 'Data check failed' }
 } finally {
  & $engine compose exec -T postgres dropdb -U legenz $testDB
 }
} finally {
 & $engine compose exec -T postgres unlink "/tmp/$testDB.dump" 2>$null
 Pop-Location
}
