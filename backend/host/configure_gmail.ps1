$ErrorActionPreference = 'Stop'
$folder = Join-Path $PSScriptRoot '../../.env.mail'
[void][IO.Directory]::CreateDirectory($folder)
$sender = (Read-Host 'Gmail address to send from').Trim()
if ($sender -notmatch '^[a-zA-Z0-9.]+@gmail\.com$') { throw 'Enter the Gmail address you used to create the app password.' }
$secret = Read-Host 'Google app password (16 characters, hidden)' -AsSecureString
$ptr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secret)
try {
    $value = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($ptr) -replace '\s', ''
    if ($value -notmatch '^[a-zA-Z0-9]{16}$') { throw 'Use a Google app password, not your account password.' }
    [IO.File]::WriteAllLines((Join-Path $folder 'gmail'), [string[]]@($sender,$value), [Text.UTF8Encoding]::new($false))
    Write-Host 'Saved for the accounts service. Close this window.'
} finally {
    [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ptr)
    $secret.Dispose()
    Remove-Variable value -ErrorAction SilentlyContinue
}
