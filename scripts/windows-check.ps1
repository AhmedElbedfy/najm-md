#Requires -Version 5.1
<#
.SYNOPSIS
  Starts the packed Najm on a real Windows desktop and checks what a user
  would see. Run by CI with Windows PowerShell 5.1.
.DESCRIPTION
  Reads the window through Windows UI Automation (what a screen reader sees)
  and saves a screenshot of every step. It uses the zip people download, with
  no special build or debug switch. It writes to HKCU and %APPDATA%\Najm, so
  run it on a throwaway machine.
.PARAMETER Zip
  The zip made by package.ps1.
.PARAMETER Out
  Folder for screenshots, the activity log and results.txt.
#>
param([Parameter(Mandatory)][string]$Zip, [Parameter(Mandatory)][string]$Out)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes, System.Windows.Forms, System.Drawing
Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
public static class Win {
  [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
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

if ((Najm).Count) { throw 'Najm is already running on this machine.' }
try { Set-DisplayResolution -Width 1920 -Height 1080 -Force | Out-Null } catch { Write-Host "Resolution unchanged: $($_.Exception.Message)" }
$os = Get-CimInstance Win32_OperatingSystem
$wv = Get-ItemProperty 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}' -ErrorAction SilentlyContinue
$results.Add("$($os.Caption) $($os.Version), WebView2 $($wv.pv)"); Write-Host $results[0]

# Unpack as a user would, into a folder whose name has a space.
$work = Join-Path $env:TEMP "Najm check $([Guid]::NewGuid().ToString('N').Substring(0, 6))"
Expand-Archive -LiteralPath $Zip -DestinationPath $work
$app = (Get-ChildItem -LiteralPath $work -Directory)[0].FullName
$exe = Join-Path $app 'najm.exe'
$docs = Join-Path $app 'test-docs'
# "Branch notes" in Arabic, spelled in code points so this script stays ASCII.
$arabic = -join [char[]](0x0645, 0x0644, 0x0627, 0x062D, 0x0638, 0x0627, 0x062A)
$arabicFile = Join-Path $docs "$arabic 1.md"
[IO.File]::WriteAllText($arabicFile, "# Arabic name`n`nOpened through Open with.`n", (New-Object Text.UTF8Encoding $false))
foreach ($n in 'Dialog', 'Dropped') { [IO.File]::WriteAllText((Join-Path $docs "$n file.md"), "# $n file`n`nText of the $n file.`n") }

try {
    # 1. Started with a file.
    Start-Process $exe "`"$docs\README.md`""
    Check 'started with a file: its heading is visible' { Visible $CT::Text 'Najm test file' } 60
    Check 'started with a file: window title' { (Title) -like 'Najm test file*Najm' }
    Check 'started with a file: contents panel is filled' { Find $CT::Text '7. Table and task list' }
    Check 'started with a file: welcome text is gone' { -not (Find $CT::Text 'Drop a Markdown file here') }
    Shot '1-started-with-file'

    Check 'network: the browser engine has no TCP connection after start' {
        $ids = @(Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'").ProcessId
        $ids.Count -gt 0 -and -not (Get-NetTCPConnection -ErrorAction SilentlyContinue | Where-Object { $ids -contains $_.OwningProcess -and $_.State -ne 'Bound' }) } 3

    # 2. A second launch while Najm runs.
    Start-Process $exe "`"$docs\sub\other.md`""
    Check 'second launch: its heading is visible' { Visible $CT::Text 'Other file' }
    Check 'second launch: two tabs in one window' { (Tabs).Count -eq 2 }
    Check 'second launch: one Najm is running' { (Najm).Count -eq 1 }
    Check 'second launch: window is in front' { [Win]::GetForegroundWindow() -eq (Najm)[0].MainWindowHandle }
    Shot '2-second-launch'
    StopNajm
    Check 'closes cleanly' { (Najm).Count -eq 0 }

    # 3. Najm opened empty first, then a file (the reported bug).
    Start-Process $exe
    Check 'empty start: welcome text is visible' { Visible $CT::Text 'Drop a Markdown file here' } 60
    Shot '3-empty-start'
    Start-Process $exe "`"$docs\README.md`""
    Check 'file after an empty start: its heading is visible' { Visible $CT::Text 'Najm test file' }
    Check 'file after an empty start: welcome text is gone' { -not (Find $CT::Text 'Drop a Markdown file here') }
    Shot '4-file-after-empty-start'

    # 4. The Open button.
    Click (Find $CT::Button 'Open')
    $dialog = { [Windows.Automation.AutomationElement]::RootElement.FindFirst($all, (New-Object Windows.Automation.AndCondition(
        (New-Object Windows.Automation.PropertyCondition($AE::ClassNameProperty, '#32770')),
        (New-Object Windows.Automation.PropertyCondition($AE::ProcessIdProperty, (Najm)[0].Id))))) }
    Check 'Open button: the Windows dialog appears' { & $dialog }
    Start-Sleep 1
    [Windows.Forms.SendKeys]::SendWait("$docs\Dialog file.md"); Shot '5-open-dialog'; [Windows.Forms.SendKeys]::SendWait('{ENTER}')
    Check 'Open button: the picked file is visible' { Visible $CT::Text 'Dialog file' }

    # 5. Open with, through the registration script.
    powershell -NoProfile -ExecutionPolicy Bypass -File "$app\register-open-with.ps1"
    $cmd = (Get-Item 'HKCU:\Software\Classes\Najm.Markdown\shell\open\command').GetValue('')
    $results.Add("      registered command: $cmd")
    Check 'Open with: registered command is exact' { $cmd -ceq "`"$exe`" `"%1`"" }
    Check 'Open with: Windows lists Najm for .md' { [Win]::OpenWithNames('.md') -contains 'Najm' }
    [Win]::OpenAs($arabicFile, 'Najm.Markdown')
    Check 'Open with: a file with an Arabic name and a space is visible' { Visible $CT::Text 'Arabic name' }
    Shot '6-open-with'
    StopNajm
    [Win]::OpenAs("$docs\README.md", 'Najm.Markdown')
    Check 'Open with while Najm is closed: the file is visible' { Visible $CT::Text 'Najm test file' } 60

    # 6. Drag and drop, with a real mouse drag from another window.
    $form = New-Object Windows.Forms.Form -Property @{ Text = 'Drag source'; TopMost = $true; StartPosition = 'Manual'; Left = 0; Top = 0; Width = 220; Height = 160 }
    $drop = Join-Path $docs 'Dropped file.md'
    $form.Add_MouseDown({
        $data = New-Object Windows.Forms.DataObject
        $list = New-Object Collections.Specialized.StringCollection; $list.Add($drop) | Out-Null
        $data.SetFileDropList($list)
        $form.DoDragDrop($data, [Windows.Forms.DragDropEffects]::All) | Out-Null
    })
    $form.Show(); [Windows.Forms.Application]::DoEvents(); Start-Sleep -Milliseconds 500
    $w = (Window).Current.BoundingRectangle
    # DoDragDrop blocks this thread, so another one moves the mouse.
    $mover = [PowerShell]::Create().AddScript({
        param($x0, $y0, $x1, $y1)
        [Win]::SetCursorPos($x0, $y0) | Out-Null; Start-Sleep -Milliseconds 300
        [Win]::mouse_event(2, 0, 0, 0, [UIntPtr]::Zero); Start-Sleep -Milliseconds 500
        for ($i = 1; $i -le 40; $i++) {
            [Win]::SetCursorPos([int]($x0 + ($x1 - $x0) * $i / 40), [int]($y0 + ($y1 - $y0) * $i / 40)) | Out-Null
            [Win]::mouse_event(1, 1, 0, 0, [UIntPtr]::Zero); Start-Sleep -Milliseconds 25
        }
        Start-Sleep -Milliseconds 500; [Win]::mouse_event(4, 0, 0, 0, [UIntPtr]::Zero)
    }).AddArgument($form.Left + 100).AddArgument($form.Top + 100).AddArgument([int]($w.Left + $w.Width * 0.6)).AddArgument([int]($w.Top + $w.Height * 0.6))
    $job = $mover.BeginInvoke()
    while (-not $job.IsCompleted) { [Windows.Forms.Application]::DoEvents(); Start-Sleep -Milliseconds 20 }
    [Windows.Forms.Application]::DoEvents(); $form.Close()
    Check 'drag and drop: the dropped file is visible' { Visible $CT::Text 'Dropped file' }
    Shot '7-drag-and-drop'

    # 7. A junction that leads outside the folder.
    cmd /c "`"$docs\make-junction.cmd`"" | Out-Null
    Check 'junction: it exists' { Test-Path "$docs\outside-link\secret.md" }
    Start-Process $exe "`"$docs\junction-test.md`""
    Check 'junction: the test file is visible' { Visible $CT::Text 'Junction test' }
    Check 'junction: the picture is refused' { Log | Where-Object { $_.event -eq 'image_blocked' -and $_.detail -eq 'outside-link/secret.png' } }
    Click (Find $CT::Hyperlink 'Link through the junction')
    Check 'junction: the link is refused' { Log | Where-Object { $_.event -eq 'link_blocked' -and $_.detail -eq 'outside-link/secret.md' } }
    Check 'junction: the file outside never opened' { -not (Log | Where-Object { $_.event -eq 'open' -and $_.path -like '*secret*' }) }
    Shot '8-junction'

    # 8. Network: Najm itself must have no sockets.
    $id = (Najm)[0].Id
    Check 'network: najm.exe has no TCP or UDP socket' {
        -not (Get-NetTCPConnection -OwningProcess $id -ErrorAction SilentlyContinue) -and -not (Get-NetUDPEndpoint -OwningProcess $id -ErrorAction SilentlyContinue) } 3
    $kids = @(Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'").ProcessId
    Check 'network: the browser engine has no TCP connection' {
        -not (Get-NetTCPConnection -ErrorAction SilentlyContinue | Where-Object { $kids -contains $_.OwningProcess -and $_.State -ne 'Bound' }) } 3
    foreach ($c in Get-NetTCPConnection -ErrorAction SilentlyContinue | Where-Object { $kids -contains $_.OwningProcess }) {
        $results.Add("      WebView2 connection: $($c.State) $($c.RemoteAddress):$($c.RemotePort)") }

    # 9. Unregister.
    powershell -NoProfile -ExecutionPolicy Bypass -File "$app\unregister-open-with.ps1"
    Check 'unregister: Najm entries are gone' {
        -not (Test-Path 'HKCU:\Software\Classes\Najm.Markdown') -and -not (Test-Path 'HKCU:\Software\Classes\Applications\najm.exe') -and
        -not ((Get-Item 'HKCU:\Software\Classes\.md\OpenWithProgids' -ErrorAction SilentlyContinue).Property -contains 'Najm.Markdown') }
    StopNajm
} catch {
    $failed++; $results.Add("FAIL  the check itself stopped: $($_.Exception.Message) at line $($_.InvocationInfo.ScriptLineNumber)")
    Shot '9-stopped-here'
} finally {
    if ($failed) { try { $results.Add('      tabs: ' + ((Tabs) -join ' | ')) } catch { } }
    foreach ($e in Log | Where-Object { $_.event -eq 'ready' }) { $results.Add("      window ready: $($e.detail)") }
    Copy-Item "$env:APPDATA\Najm\logs\*.jsonl" $Out -ErrorAction SilentlyContinue
    $results.Add($(if ($failed) { "$failed check(s) failed" } else { 'All checks passed' }))
    [IO.File]::WriteAllLines((Join-Path $Out 'results.txt'), $results)
    Najm | Stop-Process -Force -ErrorAction SilentlyContinue
}
Get-Content (Join-Path $Out 'results.txt')
if ($failed) { exit 1 }
