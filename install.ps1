# Native Windows installer. Run with PowerShell from the release directory.
$ErrorActionPreference = 'Stop'
$cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$arch = switch ($cpu) {
    'AMD64' { 'amd64' }
    'ARM64' { 'arm64' }
    default { throw "Unsupported Windows CPU: $cpu" }
}
if (-not (Get-Command go.exe -ErrorAction SilentlyContinue)) {
    throw 'Install Go 1.22 or later from https://go.dev/dl/ and add it to PATH.'
}
$previous = $env:GOTOOLCHAIN
try {
    $env:GOTOOLCHAIN = 'local'
    $goVersion = go.exe env GOVERSION
    if ($LASTEXITCODE -ne 0 -or $goVersion -notmatch '^go\d+\.\d+(\.\d+)?$') {
        throw 'Could not identify a stable Go installation.'
    }
    if ([version]($goVersion.Substring(2)) -lt [version]'1.22') {
        throw 'Go 1.22 or later is required. See https://go.dev/dl/'
    }
} finally { $env:GOTOOLCHAIN = $previous }
if (-not (Get-Command git.exe -ErrorAction SilentlyContinue)) { throw 'Install Git and add it to PATH.' }

$dest = if ($env:AIF_INSTALL_DIR) { $env:AIF_INSTALL_DIR } else { Join-Path $HOME '.local\bin' }
$bundle = $env:AIF_DIST_DIR
if (!$bundle -and !$env:AIF_REPO) {
    if (Test-Path "$PSScriptRoot\SHA256SUMS") { $bundle = $PSScriptRoot }
    elseif (Test-Path "$PSScriptRoot\dist\SHA256SUMS") { $bundle = "$PSScriptRoot\dist" }
    else { throw 'Provide a release bundle or set AIF_REPO to owner/repository.' }
}
$release = if (!$env:AIF_VERSION -or $env:AIF_VERSION -eq 'latest') { 'latest/download' } else { "download/$env:AIF_VERSION" }
$asset = "aif-windows-$arch.exe"
$target = Join-Path $dest 'aif.exe'
if (Test-Path -LiteralPath $target -PathType Container) { throw "$target is a directory" }
$tmp = Join-Path $dest ('.aif-install-' + [guid]::NewGuid())
New-Item -ItemType Directory -Path $tmp -Force | Out-Null
try {
    foreach ($name in @('SHA256SUMS', $asset)) {
        if ($bundle) { Copy-Item -LiteralPath "$bundle\$name" -Destination "$tmp\$name" }
        else { Invoke-WebRequest -UseBasicParsing -Uri "https://github.com/$env:AIF_REPO/releases/$release/$name" -OutFile "$tmp\$name" }
    }
    $entries = @(Get-Content -LiteralPath "$tmp\SHA256SUMS" | Where-Object { ($_ -split '\s+')[1] -eq $asset })
    $actual = (Get-FileHash -LiteralPath "$tmp\$asset" -Algorithm SHA256).Hash
    if ($entries.Count -ne 1 -or ($entries[0] -split '\s+')[0] -ne $actual) { throw "SHA-256 verification failed for $asset" }
    $info = & "$tmp\$asset" --version
    if ($LASTEXITCODE -ne 0 -or $info -notlike "aif * windows/$arch") { throw "Wrong binary for windows/$arch" }
    if (!$bundle -and $env:AIF_VERSION -and $env:AIF_VERSION -ne 'latest' -and ($info -split ' ')[1] -ne $env:AIF_VERSION) {
        throw "Version mismatch: $info"
    }
    Move-Item -LiteralPath "$tmp\$asset" -Destination $target -Force
    Write-Output "Installed $info in $dest ($goVersion)"
    if (($env:Path -split ';') -notcontains $dest) { Write-Output "Add $dest to your user PATH." }
} finally { Remove-Item -LiteralPath $tmp -Recurse -Force }
