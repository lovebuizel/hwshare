# Build an unsigned/signed MSIX for Microsoft Store submission.
# Prerequisites:
#   1. Partner Center app created; fill store\identity.json
#   2. Windows SDK (MakeAppx.exe, optionally SignTool.exe)
#   3. wails build already produces build\bin\hwshare.exe (this script can run it)
#
# Usage:
#   .\store\build-msix.ps1
#   .\store\build-msix.ps1 -SkipWailsBuild
#   .\store\build-msix.ps1 -Sign -PfxPath .\store\hwshare.pfx -PfxPassword '***'

[CmdletBinding()]
param(
    [switch]$SkipWailsBuild,
    [switch]$Sign,
    [string]$PfxPath = "",
    [string]$PfxPassword = ""
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
if (-not $Root) { $Root = (Get-Location).Path }
# When script lives in store\, parent is repo root
$Root = Resolve-Path (Join-Path $PSScriptRoot "..")
Set-Location $Root

$IdentityPath = Join-Path $PSScriptRoot "identity.json"
if (-not (Test-Path $IdentityPath)) {
    throw "Missing store\identity.json — copy identity.example.json and fill Partner Center values."
}
$Id = Get-Content $IdentityPath -Raw | ConvertFrom-Json

foreach ($key in @("PackageIdentityName", "Publisher", "PublisherDisplayName")) {
    if (-not $Id.$key -or $Id.$key -like "REPLACE*") {
        throw "identity.json field '$key' is not filled in."
    }
}

$Version = if ($Id.Version) { $Id.Version } else { "1.0.0.0" }
if ($Version -notmatch '^\d+\.\d+\.\d+\.\d+$') {
    throw "Version must be like 1.0.0.0 (four-part)."
}

if (-not $SkipWailsBuild) {
    Write-Host "==> wails build"
    wails build
    if ($LASTEXITCODE -ne 0) { throw "wails build failed" }
}

$Exe = Join-Path $Root "build\bin\hwshare.exe"
if (-not (Test-Path $Exe)) {
    throw "Missing $Exe — run wails build first."
}

$Staging = Join-Path $Root "store\staging"
$Assets = Join-Path $Staging "Assets"
$OutDir = Join-Path $Root "store\out"
Remove-Item $Staging -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force -Path $Assets, $OutDir | Out-Null

Copy-Item $Exe (Join-Path $Staging "hwshare.exe")

# Manifest
$manifestTemplate = Get-Content (Join-Path $PSScriptRoot "AppxManifest.xml") -Raw
# Remove placeholder WebView2 PackageDependency block (handled via Store / Evergreen).
$manifestTemplate = [regex]::Replace(
    $manifestTemplate,
    '(?s)<PackageDependency\s+Name="Microsoft\.WebView2[^"]*".*?/>\s*',
    ''
)
$manifest = $manifestTemplate `
    -replace 'REPLACE_WITH_PACKAGE_IDENTITY_NAME', [regex]::Escape($Id.PackageIdentityName).Replace('\','') `
    -replace 'CN=REPLACE_WITH_PUBLISHER_CN', $Id.Publisher `
    -replace 'REPLACE_WITH_PUBLISHER_DISPLAY_NAME', $Id.PublisherDisplayName

# Safer replacements without regex escape issues
$manifest = Get-Content (Join-Path $PSScriptRoot "AppxManifest.xml") -Raw
$manifest = [regex]::Replace($manifest, '(?s)<PackageDependency\s+Name="Microsoft\.WebView2[^"]*".*?/>\s*', '')
$manifest = $manifest.Replace('REPLACE_WITH_PACKAGE_IDENTITY_NAME', $Id.PackageIdentityName)
$manifest = $manifest.Replace('CN=REPLACE_WITH_PUBLISHER_CN', ($Id.Publisher -replace '^CN=', 'CN='))
if ($Id.Publisher -notlike 'CN=*') {
    $manifest = $manifest.Replace('CN=REPLACE_WITH_PUBLISHER_CN', $Id.Publisher)
    # If publisher already includes CN=, template has CN=REPLACE... — fix:
}
$manifest = $manifest.Replace('REPLACE_WITH_PACKAGE_IDENTITY_NAME', $Id.PackageIdentityName)
# Re-read clean and do simple replaces
$manifest = Get-Content (Join-Path $PSScriptRoot "AppxManifest.xml") -Raw
$manifest = [regex]::Replace($manifest, '(?s)\s*<PackageDependency\s+Name="Microsoft\.WebView2[^"]*".*?/>', '')
$manifest = $manifest.Replace('REPLACE_WITH_PACKAGE_IDENTITY_NAME', $Id.PackageIdentityName)
$pub = $Id.Publisher
if ($pub -notlike 'CN=*') { $pub = "CN=$pub" }
$manifest = $manifest.Replace('CN=REPLACE_WITH_PUBLISHER_CN', $pub)
$manifest = $manifest.Replace('REPLACE_WITH_PUBLISHER_DISPLAY_NAME', $Id.PublisherDisplayName)
$manifest = $manifest.Replace('Version="1.0.0.0"', "Version=`"$Version`"")

Set-Content -Path (Join-Path $Staging "AppxManifest.xml") -Value $manifest -Encoding UTF8

# Generate simple PNG logos from existing icon if present; else solid-color placeholders via .NET
function New-PlaceholderPng([string]$Path, [int]$W, [int]$H, [string]$Label) {
    Add-Type -AssemblyName System.Drawing
    $bmp = New-Object System.Drawing.Bitmap $W, $H
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    $g.Clear([System.Drawing.Color]::FromArgb(238, 243, 236))
    $brush = New-Object System.Drawing.SolidBrush ([System.Drawing.Color]::FromArgb(15, 122, 90))
    $font = New-Object System.Drawing.Font "Segoe UI", ([Math]::Max(8, [int]($W / 10))), ([System.Drawing.FontStyle]::Bold)
    $sf = New-Object System.Drawing.StringFormat
    $sf.Alignment = [System.Drawing.StringAlignment]::Center
    $sf.LineAlignment = [System.Drawing.StringAlignment]::Center
    $g.DrawString($Label, $font, $brush, (New-Object System.Drawing.RectangleF 0, 0, $W, $H), $sf)
    $bmp.Save($Path, [System.Drawing.Imaging.ImageFormat]::Png)
    $g.Dispose(); $bmp.Dispose(); $font.Dispose(); $brush.Dispose()
}

$logoSizes = @{
    "StoreLogo.png"           = @(50, 50)
    "Square44x44Logo.png"     = @(44, 44)
    "Square71x71Logo.png"     = @(71, 71)
    "Square150x150Logo.png"   = @(150, 150)
    "Square310x310Logo.png"   = @(310, 310)
    "Wide310x150Logo.png"     = @(310, 150)
    "SplashScreen.png"        = @(620, 300)
}

$customIcon = Join-Path $Root "build\appicon.png"
foreach ($name in $logoSizes.Keys) {
    $dims = $logoSizes[$name]
    $dest = Join-Path $Assets $name
    if (Test-Path $customIcon) {
        Add-Type -AssemblyName System.Drawing
        $src = [System.Drawing.Image]::FromFile($customIcon)
        $bmp = New-Object System.Drawing.Bitmap $dims[0], $dims[1]
        $g = [System.Drawing.Graphics]::FromImage($bmp)
        $g.Clear([System.Drawing.Color]::FromArgb(238, 243, 236))
        $g.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
        $scale = [Math]::Min($dims[0] / $src.Width, $dims[1] / $src.Height) * 0.75
        $dw = [int]($src.Width * $scale)
        $dh = [int]($src.Height * $scale)
        $dx = [int](($dims[0] - $dw) / 2)
        $dy = [int](($dims[1] - $dh) / 2)
        $g.DrawImage($src, $dx, $dy, $dw, $dh)
        $bmp.Save($dest, [System.Drawing.Imaging.ImageFormat]::Png)
        $g.Dispose(); $bmp.Dispose(); $src.Dispose()
    } else {
        New-PlaceholderPng $dest $dims[0] $dims[1] "hw"
    }
}

function Find-MakeAppx {
    $candidates = @(
        "${env:ProgramFiles(x86)}\Windows Kits\10\bin\*\x64\makeappx.exe",
        "${env:ProgramFiles}\Windows Kits\10\bin\*\x64\makeappx.exe"
    )
    Get-ChildItem $candidates -ErrorAction SilentlyContinue | Sort-Object FullName -Descending | Select-Object -First 1
}

$makeappx = Find-MakeAppx
if (-not $makeappx) {
    throw "MakeAppx.exe not found. Install Windows SDK (MakeAppx) from https://developer.microsoft.com/windows/downloads/windows-sdk/"
}

$MsixPath = Join-Path $OutDir "hwshare_$Version.msix"
if (Test-Path $MsixPath) { Remove-Item $MsixPath -Force }

Write-Host "==> MakeAppx pack"
& $makeappx.FullName pack /d $Staging /p $MsixPath /o
if ($LASTEXITCODE -ne 0) { throw "MakeAppx failed" }

if ($Sign) {
    if (-not $PfxPath -or -not (Test-Path $PfxPath)) {
        throw "-Sign requires -PfxPath pointing to a .pfx whose subject matches Publisher CN"
    }
    $signtool = Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\*\x64\signtool.exe" -ErrorAction SilentlyContinue |
        Sort-Object FullName -Descending | Select-Object -First 1
    if (-not $signtool) { throw "SignTool.exe not found (Windows SDK)" }
    Write-Host "==> SignTool"
    & $signtool.FullName sign /fd SHA256 /a /f $PfxPath /p $PfxPassword $MsixPath
    if ($LASTEXITCODE -ne 0) { throw "SignTool failed" }
}

Write-Host ""
Write-Host "Done: $MsixPath"
Write-Host "Next: Partner Center → Packages → upload this .msix"
Write-Host "Note: For Store submission, Partner Center can re-sign; local sign is mainly for sideload testing."
Write-Host "WebView2: ensure Evergreen Runtime is installed on test PCs (most Win10/11 already have it)."
