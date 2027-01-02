param(
    [string]$Godot = 'godot',
    [switch]$WithCompose,
    [ValidateSet('1', '10')][string]$Rooms = '1'
)
$ErrorActionPreference = 'Stop'

function Invoke-CheckedTool {
    param([string]$File, [string[]]$Arguments)
    & $File @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$File failed with exit code $LASTEXITCODE" }
}

function Invoke-GodotCheck {
    param([string[]]$Arguments, [string]$Expected)
    $log = & $env:GODOT_BIN --headless --path $env:GODOT_PROJECT @Arguments 2>&1
    $exit = $LASTEXITCODE
    $log | Where-Object { $_ -match 'PASS|Resource errors|ERROR|OVERFLOW|WARNING' } | Write-Host
    if ($exit -ne 0 -or ($log -match 'SCRIPT ERROR:|^ERROR:|OVERFLOW') -or ($Expected -and !($log -match $Expected))) {
        $log | Select-Object -Last 25 | Write-Host
        throw "Godot validation failed"
    }
}

$names = 'GODOT_BIN','GODOT_PROJECT','LEGENZ_FIXTURES','GAME_PORT'
$previous = @{}
foreach ($name in $names) { $previous[$name] = [Environment]::GetEnvironmentVariable($name, 'Process') }
$run = [guid]::NewGuid().ToString('N').Substring(0,10)
$fixture = Join-Path ([IO.Path]::GetTempPath()) "legenz-$run.json"
Push-Location $PSScriptRoot
try {
    $env:GODOT_BIN = (Get-Command $Godot -CommandType Application -ErrorAction Stop | Select-Object -First 1).Source
    $env:GODOT_PROJECT = (Resolve-Path Game).Path
    $env:LEGENZ_FIXTURES = $fixture
    Invoke-CheckedTool go @('-C','backend/nakama','test','-count=1','./...')
    Invoke-CheckedTool go @('-C','backend/nakama','vet','./...')
    Invoke-CheckedTool go @('-C','backend/nakama/integration','vet','./...')
    Invoke-GodotCheck @('--import')
    Invoke-GodotCheck @('--script','res://tests/check_resources.gd') 'Resource errors: 0'
    Invoke-CheckedTool go @('-C','backend/nakama/integration','test','-count=1','-run','^Test(ClientFixtures|GodotWire)$','-v')
    $argsForScreens = @('res://tests/screen_smoke.tscn','--','--profile=screen_check',"--fixtures=$fixture")
    Invoke-GodotCheck $argsForScreens 'SCREEN PASS'
    Invoke-GodotCheck ($argsForScreens + '--large') 'SCREEN PASS'
    if ($WithCompose) {
        $env:GAME_PORT = '18080'
        $engine = & (Join-Path $PSScriptRoot 'backend/host/docker_path.ps1')
        $stack = @('compose','-p',"legenzcheck$run",'-f','compose.yaml','-f','backend/compose.test.yaml')
        try {
            Invoke-CheckedTool $engine ($stack + @('config','--quiet'))
            Invoke-CheckedTool $engine ($stack + @('up','-d','--build','--wait','caddy'))
            Invoke-CheckedTool $engine ($stack + @('run','--rm','--build','-e',"LEGENZ_TEST_ROOMS=$Rooms",'probe'))
            Get-Content -Raw backend/accounts/test_accounts.py | & $engine @stack exec -T accounts python -B -c "import unittest,sys; exec(sys.stdin.read()); unittest.main()"
            if ($LASTEXITCODE) { throw 'Account tests failed' }
            & (Join-Path $PSScriptRoot 'backend/accounts/check_flow.ps1')
            Invoke-GodotCheck @('--quit-after','3000','res://tests/party_ui.tscn','--','--profile=party_qa') 'PARTY UI PASS'
            Invoke-GodotCheck @('res://tests/wire.tscn','--','--profile=wire_check','--url=http://127.0.0.1:18080') 'WIRE PASS'
        } finally {
            # This unique project only contains the disposable test accounts from this run.
            Invoke-CheckedTool $engine ($stack + @('down','--volumes'))
        }
    }
    Write-Host 'LeGenZ checks passed.'
} finally {
    Pop-Location
    foreach ($name in $names) { [Environment]::SetEnvironmentVariable($name, $previous[$name], 'Process') }
    if (Test-Path -LiteralPath $fixture) { Remove-Item -LiteralPath $fixture }
}
