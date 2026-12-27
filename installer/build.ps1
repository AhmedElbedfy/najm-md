# Builds the Najm installer around a najm.exe that is already built.
#   pwsh installer/build.ps1 -Exe najm.exe [-Version 0.3.0] [-Out najm-0.3.0.msi]
# The version defaults to the one in internal/viewer/viewer.go. Writes the
# MSI and its .sha256. Run installer/setup-wix.ps1 once first. Windows only:
# WiX uses Windows Installer itself to write the MSI.

param(
    [Parameter(Mandatory)] [string] $Exe,
    [string] $Version,
    [string] $Out
)
$ErrorActionPreference = 'Stop'

$repo = Split-Path -Parent $PSScriptRoot
if (-not $Version) {
    $line = Select-String -Path (Join-Path $repo 'internal\viewer\viewer.go') -Pattern '^const Version = "([0-9.]+)"'
    if (-not $line) { throw 'No version in internal/viewer/viewer.go.' }
    $Version = $line.Matches[0].Groups[1].Value
}
if ($Version -notmatch '^[0-9]+\.[0-9]+\.[0-9]+$') { throw "The version $Version should look like 0.3.0." }
$Exe = (Resolve-Path -LiteralPath $Exe).Path
if (-not $Out) { $Out = Join-Path (Get-Location) "najm-$Version.msi" }

wix build (Join-Path $PSScriptRoot 'najm.wxs') -arch x64 -ext WixToolset.UI.wixext `
    -d "Version=$Version" -d "Exe=$Exe" -d "RepoDir=$repo" -o $Out
if ($LASTEXITCODE) { throw 'wix build failed.' }
Remove-Item -ErrorAction SilentlyContinue ([IO.Path]::ChangeExtension($Out, '.wixpdb'))

# Windows Installer's own consistency checks (ICE), without three that object
# to something done on purpose:
#   ICE61      the MSI may replace the same version (AllowSameVersionUpgrades).
#   ICE43, 57  the Start menu shortcut is a plain one. They want a per-user
#              marker for it, but this MSI only installs for everyone.
wix msi validate -sice ICE61 -sice ICE43 -sice ICE57 $Out
if ($LASTEXITCODE) { throw 'wix msi validate found problems.' }

$sum = (Get-FileHash -Algorithm SHA256 -LiteralPath $Out).Hash.ToLower()
[IO.File]::WriteAllText("$((Resolve-Path -LiteralPath $Out).Path).sha256", "$sum  $(Split-Path $Out -Leaf)`n")
Write-Host "Built $Out ($sum)"
