#Requires -Version 5.1
<#
.SYNOPSIS
  Builds najm.exe and packs the Windows zip people download.
.DESCRIPTION
  Output in dist\: najm-<version>-windows.zip and its .sha256 file.
  The zip holds najm.exe, the Open with scripts, SHA256SUMS.txt, the
  licenses and the test documents from release-files\.
#>
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
Set-Location $root

$m = Select-String -Path internal\viewer\viewer.go -Pattern '^const Version = "([0-9.]+)"'
if (-not $m) { throw 'Version not found in internal\viewer\viewer.go' }
$version = $m.Matches[0].Groups[1].Value

$dist = Join-Path $root 'dist'
$dir = Join-Path $dist "najm-$version"
if (Test-Path -LiteralPath $dir) { throw "$dir already exists. Remove it first." }
New-Item -ItemType Directory -Force $dir | Out-Null

$env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
go build -tags production -trimpath -ldflags '-s -w -H windowsgui' -o (Join-Path $dir 'najm.exe') .
if ($LASTEXITCODE -ne 0) { throw 'go build failed' }

Copy-Item build\windows\register-open-with.ps1, build\windows\unregister-open-with.ps1 $dir
Copy-Item release-files\* $dir -Recurse
Copy-Item frontend\dist\licenses.txt (Join-Path $dir 'LICENSES.txt')

function Get-Sum([string]$path) { (Get-FileHash -Algorithm SHA256 -LiteralPath $path).Hash.ToLower() }
$utf8 = New-Object Text.UTF8Encoding $false
$lines = foreach ($f in 'najm.exe', 'register-open-with.ps1', 'unregister-open-with.ps1') { "$(Get-Sum (Join-Path $dir $f))  $f" }
[IO.File]::WriteAllText((Join-Path $dir 'SHA256SUMS.txt'), (($lines -join "`n") + "`n"), $utf8)

$zip = Join-Path $dist "najm-$version-windows.zip"
Compress-Archive -Path $dir -DestinationPath $zip -Force
[IO.File]::WriteAllText("$zip.sha256", "$(Get-Sum $zip)  $(Split-Path $zip -Leaf)`n", $utf8)
Get-Content "$zip.sha256"
