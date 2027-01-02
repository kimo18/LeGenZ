# Only run against a newly created disposable Docker project.
$ErrorActionPreference = 'Stop'
$base = 'http://127.0.0.1:18080'
$mail = 'http://127.0.0.1:18025/api/v1'
function Invoke-AccountTest($Action, $Data, [switch]$Rejected) {
    try {
        $response = Invoke-RestMethod "$base/account/$Action" -Method Post -ContentType application/json -Body ($Data | ConvertTo-Json)
    } catch {
        if ($Rejected -and [int]$_.Exception.Response.StatusCode -eq 400) { return }
        throw
    }
    if ($Rejected) { throw "Unexpected success for $Action" }
    return $response
}
function Invoke-HallTest($Token, $Data) {
    Invoke-RestMethod "$base/v2/rpc/hall?unwrap=true" -Method Post -Headers @{Authorization="Bearer $Token"} -ContentType application/json -Body ($Data | ConvertTo-Json)
}
$tags = @()
foreach ($user in 'WireCheck','TagCheck') {
    $data = @{username=$user;email="$user@example.test";password='WireCheck-Test-123';remember='yes'}
    $pending = Invoke-AccountTest register $data
    $login = Invoke-AccountTest login $data
    if (!$pending.challenge -or $login.token -or $login.challenge -ne $pending.challenge) { throw 'Activation bypass' }
    Invoke-AccountTest register $data -Rejected
    $letter = (Invoke-RestMethod "$mail/messages").messages | Where-Object { $_.To[0].Address -eq $data.email } | Select-Object -First 1
    $body = (Invoke-RestMethod "$mail/message/$($letter.ID)").Text
    if ($body -notmatch 'code is ([0-9]{6})') { throw 'Missing code' }
    $activation = @{challenge=$pending.challenge;code=$Matches[1]}
    Invoke-AccountTest verify @{challenge=$pending.challenge;code='wrong'} -Rejected
    if (!(Invoke-AccountTest verify $activation).activated) { throw 'Activation failed' }
    Invoke-AccountTest verify $activation -Rejected
    Invoke-AccountTest login @{username=$user;password='incorrect'} -Rejected
    $login = Invoke-AccountTest login $data
    if (!$login.token -or !$login.remember) { throw 'Missing saved session' }
    $profile = (Invoke-HallTest $login.token @{Action='save';Name='WrongName';Settings=@{}}).Profile
    if ($profile.Name -ne $user -or $profile.Tag -cnotmatch '^[A-Z0-9]{4}#[A-Z0-9]{2}$' -or $tags -contains $profile.Tag) { throw 'Invalid player identity' }
    $tags += $profile.Tag
    $saved = @{remember=$login.remember}
    $resume = Invoke-AccountTest resume $saved
    if ((Invoke-HallTest $resume.token @{Action='refresh'}).Profile.Tag -ne $profile.Tag) { throw 'Unstable tag' }
    $null = Invoke-AccountTest logout $saved
    Invoke-AccountTest resume $saved -Rejected
}
$friend = (Invoke-HallTest $login.token @{Action='add';Tag=$tags[0]}).Profile.Friends[0]
if ($friend.Tag -ne $tags[0]) { throw 'Friend tag lookup failed' }
Write-Host 'ACCOUNT PASS activation, replay rejection, saved login, logout and friend lookup'
