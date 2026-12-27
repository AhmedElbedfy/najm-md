#Requires -Version 5.1
<#
.SYNOPSIS
  Removes what register-open-with.ps1 added, for the current user only.
  It removes only Najm's own entries and leaves every other app's alone.
#>
$ErrorActionPreference = 'Stop'
$hkcu = [Microsoft.Win32.Registry]::CurrentUser
$progId = 'Najm.Markdown'

$hkcu.DeleteSubKeyTree("Software\Classes\$progId", $false)
$hkcu.DeleteSubKeyTree('Software\Classes\Applications\najm.exe', $false)
foreach ($ext in '.md', '.markdown', '.enc') {
    $k = $hkcu.OpenSubKey("Software\Classes\$ext\OpenWithProgids", $true)
    if ($k) { try { $k.DeleteValue($progId, $false) } finally { $k.Close() } }
}

Add-Type -Namespace Najm -Name Shell -MemberDefinition '[DllImport("shell32.dll")] public static extern void SHChangeNotify(int e, uint f, System.IntPtr a, System.IntPtr b);'
[Najm.Shell]::SHChangeNotify(0x08000000, 0, [IntPtr]::Zero, [IntPtr]::Zero)
Write-Host "Najm removed from Open with (current user). If you had made Najm the default for .md, Windows will ask you to pick another app next time."
