param([Parameter(Mandatory=$true)][System.Net.IPAddress]$Address)
$ErrorActionPreference = 'Stop'
$ip = $Address.IPAddressToString
if ($ip -notmatch '^(10\.|192\.168\.|172\.(1[6-9]|2[0-9]|3[01])\.)') { throw "Choose a private IPv4 LAN adapter." }
if (-not (Get-NetIPAddress -IPAddress $ip -AddressFamily IPv4 -ErrorAction SilentlyContinue)) { throw "That address does not belong to this PC." }
$engine = & (Join-Path $PSScriptRoot 'docker_path.ps1')
$oldGameHost,$oldBind,$oldPort = $env:GAME_HOST,$env:BIND_ADDRESS,$env:TLS_PORT
Push-Location (Join-Path $PSScriptRoot '../..')
try {
 $env:GAME_HOST = $ip
 $env:BIND_ADDRESS = $ip
 $env:TLS_PORT = 8443
 & $engine compose up --build -d --wait
 if ($LASTEXITCODE -ne 0) { throw 'Host startup failed' }
 $cert=Join-Path $HOME 'legenz-ca.crt'
 for($i=0; $i -lt 20; $i++) {
  & $engine compose cp caddy:/data/caddy/pki/authorities/local/root.crt "$cert"
  if ($LASTEXITCODE -eq 0) { break }
  Start-Sleep -Seconds 1
 }
 if ($LASTEXITCODE -ne 0) { throw 'Public CA copy failed' }
 Write-Output "Friends use https://${ip}:8443 and import $cert in LeGenZ."
 Get-FileHash -Algorithm SHA256 -LiteralPath $cert
} finally {
 $env:GAME_HOST = $oldGameHost
 $env:BIND_ADDRESS = $oldBind
 $env:TLS_PORT = $oldPort
 Pop-Location
}
