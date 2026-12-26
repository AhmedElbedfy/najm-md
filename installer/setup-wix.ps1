# Installs the WiX Toolset command line and its UI extension, at a fixed
# version. Needs the .NET SDK (6 or newer).
#   pwsh installer/setup-wix.ps1
# WiX 5 is under the Microsoft Reciprocal License, like Fanar's installer
# uses. WiX 6 and later come with the Open Source Maintenance Fee terms, so
# don't move past 5 without Ahmed's decision.

$ErrorActionPreference = 'Stop'
$wix = '5.0.2'

if (-not (Get-Command wix -ErrorAction SilentlyContinue) -or ((wix --version) -notlike "$wix*")) {
    dotnet tool install --global wix --version $wix
    if ($LASTEXITCODE) { throw 'Installing the WiX command line failed.' }
    $tools = Join-Path $HOME '.dotnet\tools'
    if ($env:PATH -notlike "*$tools*") { $env:PATH = "$tools;$env:PATH" }
}
wix extension add --global "WixToolset.UI.wixext/$wix"
if ($LASTEXITCODE) { throw 'Adding the WiX UI extension failed.' }
wix --version
