#Requires -Version 5.1
<#
.SYNOPSIS
  Installs, uses and removes the Store package's test copy on a real Windows
  desktop, beside the portable copy. Run by CI with Windows PowerShell 5.1.
.DESCRIPTION
  Needs administrator rights and Windows 11 or Server 2025 (-AllowUnsigned).
  It writes to %APPDATA%\Najm and Documents, so run it on a throwaway machine.
.PARAMETER Packages
  The folder build.ps1 wrote both packages to.
.PARAMETER App
  The unpacked portable zip whose najm.exe is in the packages.
.PARAMETER Out
  Folder for screenshots and results.txt.
#>
param([Parameter(Mandatory)][string]$Packages, [Parameter(Mandatory)][string]$App, [Parameter(Mandatory)][string]$Out)
$ErrorActionPreference = 'Stop'
. (Join-Path (Split-Path $PSScriptRoot -Parent) 'scripts\desktop.ps1')
Add-Type -AssemblyName System.IO.Compression.FileSystem

$store = (Get-Item (Join-Path $Packages '*-store.msix')).FullName
$trial = (Get-Item (Join-Path $Packages '*-test.msix')).FullName  # not $test: a check runs in Check's scope
$portable = Join-Path (Resolve-Path -LiteralPath $App).ProviderPath 'najm.exe'
$usual = "$env:APPDATA\Najm"
# With two copies running, the helpers look at the one $only says.
$only = '*'
function Najm { @(Get-Process najm -ErrorAction SilentlyContinue | Where-Object { $_.Path -like $script:only }) }
function Hash([string]$path) { (Get-FileHash -Algorithm SHA256 -LiteralPath $path).Hash }
function Files([string]$msix) {
    $z = [IO.Compression.ZipFile]::OpenRead($msix)
    try { $z.Entries | ForEach-Object { $s = $_.Open(); try { "$($_.FullName) $([BitConverter]::ToString([Security.Cryptography.SHA256]::Create().ComputeHash($s)))" } finally { $s.Dispose() } } } finally { $z.Dispose() }
}
# What Windows made for a file type of the package, to open a file with it.
function PackageType([string]$ext) {
    foreach ($root in 'HKCU:\Software\Classes', 'HKLM:\SOFTWARE\Classes') {
        $k = Get-Item -LiteralPath "$root\$ext\OpenWithProgids" -ErrorAction SilentlyContinue
        if ($k) { $k.GetValueNames() | Where-Object { $_ -like 'AppX*' -and (Get-Item -LiteralPath "HKCU:\Software\Classes\$_\Application" -ErrorAction SilentlyContinue).GetValue('AppUserModelID') -like 'Najm.StoreTest*' } | Select-Object -First 1 }
    }
}

UseBigScreen
$os = Get-CimInstance Win32_OperatingSystem
$results.Add("$($os.Caption) $($os.Version), $(Split-Path $store -Leaf)"); Write-Host $results[0]
$docs = Join-Path ([Environment]::GetFolderPath('MyDocuments')) 'Najm store check'
$doc = Join-Path $docs 'Branch notes.md'; $other = Join-Path $docs 'Branch 30.md'
Put $doc "# Store copy`r`n`r`nWAN 203.0.113.9`r`n"
Put $other "# Portable copy`r`n`r`nOpened by the other Najm.`r`n"
$pkg = $null

try {
    Check 'the two packages differ only in who they are' {
        $names = Compare-Object (Files $store) (Files $trial) | ForEach-Object { $_.InputObject.Split(' ')[0] } | Sort-Object -Unique
        -not ($names | Where-Object { $_ -notin 'AppxManifest.xml', 'AppxBlockMap.xml', 'resources.pri' }) } 1

    # The copy people already have, with text of its own.
    Start-Process $portable "`"$other`""
    Check 'the portable copy opens a file' { Visible $CT::Text 'Portable copy' } 60
    $key = Hash "$usual\instance.key"

    Add-AppxPackage -Path $trial -AllowUnsigned
    $pkg = Get-AppxPackage -Name 'Najm.StoreTest'
    Check 'the package installs' { $pkg } 1
    Check 'it holds the najm.exe that passed the other checks' { (Hash (Join-Path $pkg.InstallLocation 'najm.exe')) -eq (Hash $portable) } 1
    $family = $pkg.PackageFamilyName
    $mine = "$env:LOCALAPPDATA\Packages\$family\LocalCache\Najm"

    # Both at once: two windows, and each file in the one it was opened with.
    $type = PackageType '.md'
    Check 'Windows offers it for .md' { $type } 5
    Check 'and for .markdown and .enc' { (PackageType '.markdown') -and (PackageType '.enc') } 5
    [Win]::OpenAs($doc, $type)
    $only = "$($pkg.InstallLocation)\*"; $najmFolder = $mine
    Check 'Open with starts the Store copy with the file' { Visible $CT::Text 'Store copy' } 60
    Check 'the portable copy is still open beside it' { @(Get-Process najm).Count -eq 2 } 1
    Check 'each has its own tabs' { (Tabs).Count -eq 1 } 1
    Shot '1-both-copies'
    Check 'its folder is its own' { (Test-Path "$mine\instance.key") -and (Test-Path "$mine\WebView2") -and (Hash "$mine\instance.key") -ne $key } 5
    Check 'its log is there' { Log | Where-Object { $_.path -like '*Branch notes.md' } } 5
    Check 'the portable copy never heard of that file' { -not (Get-ChildItem "$usual\logs\*.jsonl" | Select-String -SimpleMatch 'Branch notes.md') } 1
    [Win]::OpenAs($other, $type)
    Check 'a second file goes to the same window' { (Tabs).Count -eq 2 -and (Najm).Count -eq 1 }

    # Edit, save, lock.
    [Win]::OpenAs($doc, $type)
    Check 'back on the first file' { Visible $CT::Text 'Store copy' }
    Edit; Keys '^{END}'; Keys 'saved from the Store copy'; Keys '^s'; Press 'Save'
    Check 'it saves to the real file' { (Text $doc) -like '*saved from the Store copy' }
    Check 'with the earlier version in its own history' { @(Get-ChildItem "$mine\history" -Recurse -File).Count -ge 1 }
    Press "Lock$([char]0x2026)"
    Focus 'Password'; Keys 'made-up sentence for tests'; Focus 'The same password again'; Keys 'made-up sentence for tests{ENTER}'
    Check 'the file can be locked' { (Test-Path -LiteralPath "$doc.enc") -and -not (Test-Path -LiteralPath $doc) }
    Check 'the window shows it' { Visible $CT::Button 'Lock now' }
    StopNajm; Start-Sleep 2
    Check 'and no readable copy is left' { -not (Readable 'saved from the Store copy') } 5
    [Win]::OpenAs("$doc.enc", (PackageType '.enc'))
    Check 'Open with opens the locked file' { Visible $CT::Text 'This file is locked' } 60
    StopNajm

    # From the Start menu.
    Start-Process "shell:AppsFolder\$family!Najm"
    Check 'the Start menu starts it' { Window } 60
    Start-Sleep 3; Shot '2-from-start-menu'
    Check 'network: its browser engine has no TCP connection' {
        $ids = @(Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'").ProcessId
        $ids.Count -gt 0 -and -not (Get-NetTCPConnection -ErrorAction SilentlyContinue | Where-Object { $ids -contains $_.OwningProcess -and $_.State -ne 'Bound' }) } 3
    StopNajm

    Remove-AppxPackage $pkg.PackageFullName
    Check 'it uninstalls, with its own folder' { -not (Get-AppxPackage -Name 'Najm.StoreTest') -and -not (Test-Path -LiteralPath $mine) } 15
    Check 'your files stay' { (Test-Path -LiteralPath "$doc.enc") -and (Test-Path -LiteralPath $other) } 1
    $only = $portable; $najmFolder = $usual
    Check 'the portable copy still runs, with its folder as it was' { (Visible $CT::Text 'Portable copy') -and (Hash "$usual\instance.key") -eq $key } 5
    StopNajm
} catch {
    $failed++; $results.Add("FAIL  the check itself stopped: $($_.Exception.Message) at line $($_.InvocationInfo.ScriptLineNumber)")
    Shot '9-stopped-here'
} finally {
    $results.Add($(if ($failed) { "$failed check(s) failed" } else { 'All checks passed' }))
    [IO.File]::WriteAllLines((Join-Path $Out 'results.txt'), $results)
    Get-Process najm -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
}
Get-Content (Join-Path $Out 'results.txt')
if ($failed) { exit 1 }
