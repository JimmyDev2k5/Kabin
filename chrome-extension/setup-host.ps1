$ErrorActionPreference = 'Stop'
$repo = Split-Path -Parent $PSScriptRoot
$manifest = Get-Content -LiteralPath (Join-Path $PSScriptRoot 'manifest.json') -Raw | ConvertFrom-Json
$hash = [Security.Cryptography.SHA256]::Create()
try {
    $bytes = $hash.ComputeHash([Convert]::FromBase64String($manifest.key))
} finally {
    $hash.Dispose()
}
$alphabet = 'abcdefghijklmnop'
$id = -join ($bytes[0..15] | ForEach-Object { [string]$alphabet[$_ -shr 4] + $alphabet[$_ -band 15] })

$hostDirectory = Join-Path $env:LOCALAPPDATA 'Kabin\browser-host'
$exe = Join-Path $hostDirectory 'kabin-browser-host.exe'
$registration = Join-Path $hostDirectory 'com.kabin.browser_use.json'
$registryKey = 'HKCU:\Software\Google\Chrome\NativeMessagingHosts\com.kabin.browser_use'
if (Test-Path -LiteralPath $registryKey) {
    $previous = (Get-Item -LiteralPath $registryKey).GetValue('')
    if ($previous -ne $registration) { throw 'The Chrome host name is already registered to a different manifest.' }
}

New-Item -ItemType Directory -Path $hostDirectory -Force | Out-Null
Push-Location -LiteralPath $repo
try {
    go build -ldflags '-H=windowsgui' -o $exe ./cmd/kabin-browser-host
    if ($LASTEXITCODE -ne 0) { throw 'Could not build the Kabin browser host.' }
} finally {
    Pop-Location
}

$config = @{
    name = 'com.kabin.browser_use'
    description = 'Kabin Chrome Browser Use'
    path = $exe
    type = 'stdio'
    allowed_origins = @("chrome-extension://$id/")
} | ConvertTo-Json
[IO.File]::WriteAllText($registration, $config, [Text.UTF8Encoding]::new($false))
New-Item -Path $registryKey -Force | Out-Null
Set-Item -LiteralPath $registryKey -Value $registration
Write-Output "Kabin browser host ready for extension $id"
