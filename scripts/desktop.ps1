#Requires -Version 5.1
# Shared by scripts/windows-check.ps1 and installer/check.ps1: reads Najm's
# window through Windows UI Automation, takes screenshots and keeps the
# results. The script that dot-sources this has a parameter $Out, the folder
# for screenshots and results.txt.
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes, System.Windows.Forms, System.Drawing
Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
public static class Win {
  [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint f, int x, int y, uint d, UIntPtr e);

  [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)]
  struct SEI { public int cb; public uint mask; public IntPtr hwnd; public string verb, file, args, dir; public int show;
    public IntPtr inst, idlist; public string cls; public IntPtr hkey; public uint hot; public IntPtr icon, proc; }
  [DllImport("shell32.dll", CharSet = CharSet.Unicode, SetLastError = true)] static extern bool ShellExecuteExW(ref SEI i);
  // Opens a file with one registered file type, as Explorer does for "Open with".
  public static void OpenAs(string file, string cls) {
    var i = new SEI(); i.cb = Marshal.SizeOf(typeof(SEI)); i.mask = 0x1 | 0x400; i.verb = "open"; i.file = file; i.cls = cls; i.show = 1;
    if (!ShellExecuteExW(ref i)) throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error());
  }

  [ComImport, Guid("F04061AC-1659-4A3F-A954-775AA57FC083"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IAssocHandler { void GetName([MarshalAs(UnmanagedType.LPWStr)] out string n); void GetUIName([MarshalAs(UnmanagedType.LPWStr)] out string n); }
  [ComImport, Guid("973810AE-9599-4B88-9E4D-6EE98C9552DA"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
  interface IEnumAssocHandlers { [PreserveSig] int Next(uint c, [MarshalAs(UnmanagedType.Interface)] out IAssocHandler h, out uint got); }
  [DllImport("shell32.dll", CharSet = CharSet.Unicode, PreserveSig = false)] static extern void SHAssocEnumHandlers(string ext, int filter, out IEnumAssocHandlers e);
  // The names Windows lists under "Open with" for an extension.
  public static string[] OpenWithNames(string ext) {
    IEnumAssocHandlers e; SHAssocEnumHandlers(ext, 0, out e); var r = new List<string>(); IAssocHandler h; uint got;
    while (e.Next(1, out h, out got) == 0 && got == 1) { string n; h.GetUIName(out n); r.Add(n); }
    return r.ToArray();
  }
}
'@
[Win]::SetProcessDPIAware() | Out-Null
New-Item -ItemType Directory -Force $Out | Out-Null
$Out = (Resolve-Path -LiteralPath $Out).ProviderPath
$results = New-Object Collections.Generic.List[string]
$failed = 0
$AE = [Windows.Automation.AutomationElement]
$CT = [Windows.Automation.ControlType]
$all = [Windows.Automation.TreeScope]::Descendants

function Check([string]$name, [scriptblock]$test, [int]$seconds = 20) {
    $until = (Get-Date).AddSeconds($seconds); $ok = $false; $why = ''
    do {
        try { $ok = [bool](& $test); $why = '' } catch { $why = " ($($_.Exception.Message))" }
        if (-not $ok) { Start-Sleep -Milliseconds 400 }
    } until ($ok -or (Get-Date) -gt $until)
    $line = if ($ok) { "PASS  $name" } else { $script:failed++; "FAIL  $name$why" }
    $results.Add($line); Write-Host $line
}
function Shot([string]$name) {
    Start-Sleep -Milliseconds 700
    $b = [Windows.Forms.SystemInformation]::VirtualScreen
    $bmp = New-Object Drawing.Bitmap $b.Width, $b.Height
    $g = [Drawing.Graphics]::FromImage($bmp)
    $g.CopyFromScreen($b.Location, [Drawing.Point]::Empty, $b.Size)
    $bmp.Save((Join-Path $Out "$name.png"), [Drawing.Imaging.ImageFormat]::Png)
    $g.Dispose(); $bmp.Dispose()
}
function Najm { @(Get-Process najm -ErrorAction SilentlyContinue) }
function Window {
    $p = Najm | Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1
    if (-not $p) { throw 'no Najm window' }
    $AE::FromHandle($p.MainWindowHandle)
}
function Find($type, [string]$name) {
    $c = New-Object Windows.Automation.AndCondition(
        (New-Object Windows.Automation.PropertyCondition($AE::ControlTypeProperty, $type)),
        (New-Object Windows.Automation.PropertyCondition($AE::NameProperty, $name)))
    (Window).FindFirst($all, $c)
}
# True only if the element is inside the visible window, not scrolled away.
function Visible($type, [string]$name) {
    $e = Find $type $name
    if (-not $e -or $e.Current.IsOffscreen) { return $false }
    $r = $e.Current.BoundingRectangle; $w = (Window).Current.BoundingRectangle
    $r.Height -gt 0 -and $r.Top -ge $w.Top -and $r.Bottom -le $w.Bottom -and $r.Left -ge $w.Left
}
function Tabs {
    $c = New-Object Windows.Automation.PropertyCondition($AE::ControlTypeProperty, $CT::TabItem)
    @((Window).FindAll($all, $c) | ForEach-Object { $_.Current.Name })
}
function Title { (Window).Current.Name }
function Log { Get-ChildItem "$env:APPDATA\Najm\logs\*.jsonl" | Get-Content -Encoding UTF8 | ForEach-Object { $_ | ConvertFrom-Json } }
function StopNajm {
    Najm | ForEach-Object { $_.CloseMainWindow() | Out-Null }
    $until = (Get-Date).AddSeconds(10)
    while ((Najm).Count -and (Get-Date) -lt $until) { Start-Sleep -Milliseconds 300 }
}
function Click($e) {
    $r = $e.Current.BoundingRectangle
    [Win]::SetCursorPos([int]($r.Left + $r.Width / 2), [int]($r.Top + $r.Height / 2)) | Out-Null
    Start-Sleep -Milliseconds 150
    [Win]::mouse_event(2, 0, 0, 0, [UIntPtr]::Zero); [Win]::mouse_event(4, 0, 0, 0, [UIntPtr]::Zero)
}
$utf8 = New-Object Text.UTF8Encoding $false
function Put([string]$path, [string]$text) { New-Item -ItemType Directory -Force (Split-Path $path) | Out-Null; [IO.File]::WriteAllText($path, $text, $utf8) }
function Text([string]$path) { [IO.File]::ReadAllText($path, $utf8) }
function Keys([string]$k) { [Windows.Forms.SendKeys]::SendWait($k); Start-Sleep -Milliseconds 150 }
function Press([string]$label) { Check "button: $label" { Visible $CT::Button $label } 15; Click (Find $CT::Button $label); Start-Sleep -Milliseconds 300 } # not $name: a check runs in Check's scope
# Puts the cursor in a field with a mouse click, as a person does. UI
# Automation's SetFocus hands the keyboard over later, now and then after the
# typing: on GitHub's machines about 1 in 30 passwords went nowhere.
function Focus([string]$label) {
    Check "field: $label" { Visible $CT::Edit $label } 15
    Click (Find $CT::Edit $label)
    Check "the cursor is in it" { (Find $CT::Edit $label).Current.HasKeyboardFocus } 5
    Start-Sleep -Milliseconds 200
}
# Presses a key on a row of the file list, where a click would open the file.
# So this does need SetFocus: again, if the question didn't come.
function RowKey([string]$row, [string]$key, [string]$asks) {
    foreach ($try in 1..3) {
        (Find $CT::TreeItem $row).SetFocus(); Start-Sleep -Milliseconds 300; Keys $key
        $until = (Get-Date).AddSeconds(3)
        do { if (Visible $CT::Text $asks) { return }; Start-Sleep -Milliseconds 200 } until ((Get-Date) -gt $until)
        $results.Add("      $key on $row did nothing, try $try")
    }
}
function Edit { Keys '^e'; Check 'the editor opens' { Visible $CT::Edit 'Editor' } 15; Start-Sleep -Milliseconds 400 }
# Files that hold a word readable, in the folder with the documents and in
# everything Najm and its browser engine keep. Looks for UTF-8 and UTF-16.
# The engine keeps a few files to itself while it runs; those are read once
# Najm is closed, and then a file that can't be read counts as readable.
function Readable([string]$word) {
    $latin = [Text.Encoding]::GetEncoding(28591)
    $wide = $latin.GetString([Text.Encoding]::Unicode.GetBytes($word))
    foreach ($f in Get-ChildItem -LiteralPath $docs, "$env:APPDATA\Najm" -Recurse -File -Force -ErrorAction SilentlyContinue) {
        $s = $null
        try {
            $s = [IO.File]::Open($f.FullName, 'Open', 'Read', 'ReadWrite, Delete')
            $t = (New-Object IO.StreamReader $s, $latin).ReadToEnd()
            if ($t.Contains($word) -or $t.Contains($wide)) { $f.FullName }
        } catch { if (-not (Najm).Count -and (Test-Path -LiteralPath $f.FullName)) { "$($f.FullName) can't be read" } }
        finally { if ($s) { $s.Dispose() } }
    }
}
function UseBigScreen {
    try { Set-DisplayResolution -Width 1920 -Height 1080 -Force | Out-Null } catch { Write-Host "Resolution unchanged: $($_.Exception.Message)" }
}
