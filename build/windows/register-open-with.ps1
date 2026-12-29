#Requires -Version 5.1
<#
.SYNOPSIS
  Adds Najm to "Open with" for .md, .markdown and .md.enc files, for the current
  Windows user only. No administrator rights needed.

.DESCRIPTION
  Writes only under HKCU\Software\Classes:
    Najm.Markdown                        file type entry (icon and open command)
    Applications\najm.exe                makes Najm show in "Open with"
    .md\OpenWithProgids     Najm.Markdown
    .markdown\OpenWithProgids Najm.Markdown
    .enc\OpenWithProgids    Najm.Markdown (locked files end in .md.enc)
  It never deletes or replaces your current default app. Windows only lets
  you choose the default yourself: right-click a .md file, Open with,
  Choose another app, pick Najm and tick "Always".

  Run it again if you move najm.exe. Undo with unregister-open-with.ps1.

  Only for the portable copy. If Najm was installed with the MSI, everyone on
  the PC already has it in "Open with", and this script changes nothing.

.PARAMETER ExePath
  Path to najm.exe. Default: najm.exe next to this script.

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File .\register-open-with.ps1
#>
param([string]$ExePath = (Join-Path $PSScriptRoot 'najm.exe'))

$ErrorActionPreference = 'Stop'
$exe = (Resolve-Path -LiteralPath $ExePath).ProviderPath
if ([IO.Path]::GetFileName($exe) -ne 'najm.exe') { throw "Expected a file named najm.exe, got: $exe" }

# The MSI writes this value (installer/najm.wxs). Entries for this user would
# hide the installed copy's.
$installed = [string](Get-ItemProperty -LiteralPath 'HKLM:\SOFTWARE\Najm' -Name Program -ErrorAction SilentlyContinue).Program
if ($installed -and (Test-Path -LiteralPath $installed)) {
    Write-Host "Najm is already installed on this PC ($installed), and it is in Open with for everyone. Nothing was changed."
    return
}

$hkcu = [Microsoft.Win32.Registry]::CurrentUser
$progId = 'Najm.Markdown'
$open = '"{0}" "%1"' -f $exe
$icon = '"{0}",0' -f $exe
$fileIcon = '"{0}",1' -f $exe # the icon of a Markdown file

# CreateSubKey opens a key that exists or creates it. It never wipes
# values that are already there.
function Set-Value([string]$subKey, [string]$name, [string]$value) {
    $k = $hkcu.CreateSubKey($subKey)
    try { $k.SetValue($name, $value, [Microsoft.Win32.RegistryValueKind]::String) } finally { $k.Close() }
}

# File type entry
Set-Value "Software\Classes\$progId" '' 'Markdown document'
Set-Value "Software\Classes\$progId" 'FriendlyTypeName' 'Markdown document'
Set-Value "Software\Classes\$progId\DefaultIcon" '' $fileIcon
Set-Value "Software\Classes\$progId\shell\open\command" '' $open

# The app itself, so it is listed in "Open with"
Set-Value 'Software\Classes\Applications\najm.exe' 'FriendlyAppName' 'Najm'
Set-Value 'Software\Classes\Applications\najm.exe\DefaultIcon' '' $icon
Set-Value 'Software\Classes\Applications\najm.exe\shell\open\command' '' $open
foreach ($ext in '.md', '.markdown', '.enc') { # a locked file is name.md.enc
    Set-Value 'Software\Classes\Applications\najm.exe\SupportedTypes' $ext ''
    # An empty value named after the ProgID adds Najm to this type's Open with list.
    $k = $hkcu.CreateSubKey("Software\Classes\$ext\OpenWithProgids")
    try { $k.SetValue($progId, [byte[]]@(), [Microsoft.Win32.RegistryValueKind]::None) } finally { $k.Close() }
}

# Tell Explorer that file associations changed.
Add-Type -Namespace Najm -Name Shell -MemberDefinition '[DllImport("shell32.dll")] public static extern void SHChangeNotify(int e, uint f, System.IntPtr a, System.IntPtr b);'
[Najm.Shell]::SHChangeNotify(0x08000000, 0, [IntPtr]::Zero, [IntPtr]::Zero)

Write-Host "Najm added to Open with for .md, .markdown and .md.enc (current user only)."
Write-Host "Opens with: $open"
Write-Host "To make Najm the default: right-click a .md file > Open with > Choose another app > Najm > Always."
