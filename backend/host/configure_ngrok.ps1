$ErrorActionPreference = 'Stop'
Write-Host 'Copy your agent authtoken from https://dashboard.ngrok.com/get-started/your-authtoken'
$secret = Read-Host 'Paste ngrok authtoken here (hidden)' -AsSecureString
$ptr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secret)
try {
    $value = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($ptr).Trim()
    if ($value -notmatch '^[a-zA-Z0-9_-]{20,200}$') { throw 'Expected the agent authtoken only.' }
    $path = Join-Path $PSScriptRoot '../../.env.ngrok'
    $lines = [string[]]@('version: "3"', 'agent:', "  authtoken: $value", '  web_addr: 0.0.0.0:4040')
    [IO.File]::WriteAllLines($path, $lines, [Text.UTF8Encoding]::new($false))
    Write-Host 'Saved locally. You can close this window.'
} finally {
    [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ptr)
    $secret.Dispose()
    Remove-Variable value -ErrorAction SilentlyContinue
}
