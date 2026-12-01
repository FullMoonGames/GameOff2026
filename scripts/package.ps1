<#
.SYNOPSIS
  Builds Death & Metal and packs it as a standalone Windows release (D-065, D-067).

.DESCRIPTION
  Produces dist\DeathAndMetal-Setup-<version>.exe, the INSTALLER players run (a wizard: install folder, Start
  Menu and desktop shortcuts, an uninstaller, "launch Death & Metal" at the end), and next to it
  dist\DeathAndMetal-<version>-windows-amd64\ (DeathAndMetal.exe, README.txt, CREDITS.md), a portable .zip of that and a
  SHA-256 file. DeathAndMetal.exe is one self-contained file: the sprites are embedded, the balance file is
  embedded, there is no console window, and it imports nothing but Windows' own DLLs (checked).

  Needs Go (on PATH or in %LOCALAPPDATA%\Programs\Go\bin) and Inno Setup 6 for the installer
  (winget install JRSoftware.InnoSetup --source winget --scope user). Blender is NOT needed: the sprites are
  already packed in src\game\assets. If the go-winres tool is on PATH (or in %GOBIN%), the icon and
  version resource are regenerated for this version; otherwise the committed one is used.

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File scripts\package.ps1 -Version 0.1.0
#>
param(
    [string]$Version = "0.1.0",
    [switch]$SkipTests,
    [switch]$NoInstaller   # skip the setup .exe (the portable folder and zip are still made)
)
$ErrorActionPreference = "Stop"
$root = Split-Path $PSScriptRoot -Parent
$src = Join-Path $root "src"
$name = "DeathAndMetal"
$pkgName = "$name-$Version-windows-amd64"
$dist = Join-Path $root "dist"
$pkg = Join-Path $dist $pkgName
$zip = Join-Path $dist "$pkgName.zip"

$goBin = Join-Path $env:LOCALAPPDATA "Programs\Go\bin"
if (Test-Path $goBin) { $env:PATH = "$env:PATH;$goBin" }
if (-not (Get-Command go -ErrorAction SilentlyContinue)) { throw "Go was not found. Install it from https://go.dev/dl/" }
Write-Host "Using $(go version)"

Push-Location $src
try {
    if (-not $SkipTests) {
        Write-Host "`n== Tests"
        # Windows sometimes cannot delete go's temporary test binary right away (a virus scanner has
        # it open) and go test then exits 1 even though every test passed. Only a real failure stops us.
        $prev = $ErrorActionPreference; $ErrorActionPreference = "Continue"
        $testOut = (go test ./... 2>&1 | Out-String)
        $testExit = $LASTEXITCODE
        $ErrorActionPreference = $prev
        Write-Host $testOut
        if ($testExit -ne 0 -and ($testOut -match "(?m)^(FAIL|--- FAIL|panic:)")) { throw "tests failed: not packaging a broken build" }
        if ($testExit -ne 0) { Write-Host "(go test could not delete a temporary file; no test failed)" }
    }

    # The icon, version and manifest resource. Rebuilt with this version if the tool is there.
    $winres = Get-Command go-winres -ErrorAction SilentlyContinue
    if ($winres) { $winres = $winres.Source }
    elseif ($env:GOBIN -and (Test-Path (Join-Path $env:GOBIN "go-winres.exe"))) { $winres = Join-Path $env:GOBIN "go-winres.exe" }
    if ($winres) {
        Write-Host "`n== Resources (icon, version $Version)"
        & $winres make --in winres\winres.json --out rsrc --arch amd64 --file-version "$Version.0" --product-version "$Version.0"
        if ($LASTEXITCODE -ne 0) { throw "go-winres failed" }
    } else {
        Write-Host "`n== Resources: go-winres not found, using the committed rsrc_windows_amd64.syso"
    }

    Write-Host "`n== Build"
    if (Test-Path $pkg) { Remove-Item $pkg -Recurse -Force }
    New-Item -ItemType Directory -Path $pkg -Force | Out-Null
    $env:GOOS = "windows"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
    # -H=windowsgui: no console window.  -s -w: no symbol tables.  -trimpath: no build paths in the file.
    go build -trimpath -ldflags "-s -w -H=windowsgui -X main.version=$Version" -o (Join-Path $pkg "$name.exe") .
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue

    Write-Host "`n== Check that it is standalone"
    go run ./cmd/checkexe (Join-Path $pkg "$name.exe")
    if ($LASTEXITCODE -ne 0) { throw "the build is not standalone" }
}
finally { Pop-Location }

Copy-Item (Join-Path $PSScriptRoot "PLAYER_README.txt") (Join-Path $pkg "README.txt")
Copy-Item (Join-Path $root "CREDITS.md") (Join-Path $pkg "CREDITS.md")

Write-Host "`n== Zip"
if (Test-Path $zip) { Remove-Item $zip -Force }
Compress-Archive -Path (Join-Path $pkg "*") -DestinationPath $zip -CompressionLevel Optimal
$setup = $null
if (-not $NoInstaller) {
    Write-Host "`n== Installer"
    $iscc = Get-Command ISCC.exe -ErrorAction SilentlyContinue
    if ($iscc) { $iscc = $iscc.Source } else {
        $iscc = @(
            (Join-Path $env:LOCALAPPDATA "Programs\Inno Setup 6\ISCC.exe"),
            (Join-Path ${env:ProgramFiles(x86)} "Inno Setup 6\ISCC.exe"),
            (Join-Path $env:ProgramFiles "Inno Setup 6\ISCC.exe")
        ) | Where-Object { Test-Path $_ } | Select-Object -First 1
    }
    if (-not $iscc) { throw "Inno Setup 6 was not found. Install it with: winget install JRSoftware.InnoSetup --source winget --scope user (or pass -NoInstaller)" }
    $setup = Join-Path $dist "$name-Setup-$Version.exe"
    if (Test-Path $setup) { Remove-Item $setup -Force }
    & $iscc /Qp "/DAppVersion=$Version" (Join-Path $root "installer\deathandmetal.iss")
    if ($LASTEXITCODE -ne 0 -or -not (Test-Path $setup)) { throw "the installer could not be built" }
}

$exeHash = (Get-FileHash (Join-Path $pkg "$name.exe") -Algorithm SHA256).Hash.ToLower()
$zipHash = (Get-FileHash $zip -Algorithm SHA256).Hash.ToLower()
$sums = "$zipHash  $pkgName.zip`n$exeHash  $pkgName/$name.exe"
if ($setup) { $sums = ((Get-FileHash $setup -Algorithm SHA256).Hash.ToLower() + "  " + (Split-Path $setup -Leaf)) + "`n" + $sums }
$sums | Set-Content (Join-Path $dist "$pkgName.sha256") -Encoding ascii

Write-Host "`nDone:"
Get-ChildItem $pkg | ForEach-Object { "  {0,-14} {1,8:N1} MB" -f $_.Name, ($_.Length / 1MB) }
"  {0}  {1:N1} MB   <- portable (unzip and run)" -f (Split-Path $zip -Leaf), ((Get-Item $zip).Length / 1MB)
if ($setup) { "  {0}  {1:N1} MB   <- the installer to give to players" -f (Split-Path $setup -Leaf), ((Get-Item $setup).Length / 1MB) }
Write-Host "  $dist"
