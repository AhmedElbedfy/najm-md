#Requires -Version 5.1
<#
.SYNOPSIS
  Locks files with a password in the packed Najm on a real Windows desktop,
  like a person with a keyboard and a mouse, and looks for readable copies
  left anywhere. Run by CI with Windows PowerShell 5.1.
.DESCRIPTION
  Uses the zip people download, with no special build or switch. It writes to
  Documents\Najm and %APPDATA%\Najm and locks the Windows session at the end,
  so run it on a throwaway machine.
.PARAMETER Zip
  The zip made by package.ps1.
.PARAMETER Out
  Folder for screenshots, the activity log and results.txt.
#>
param([Parameter(Mandatory)][string]$Zip, [Parameter(Mandatory)][string]$Out)
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'desktop.ps1')

if ((Najm).Count) { throw 'Najm is already running on this machine.' }
UseBigScreen
$dots = [string][char]0x2026
$pw = 'made-up sentence for tests'
$pw2 = 'another made-up sentence'
$secret = 'Zircon-Lantern' # in every text that gets locked, in no name or password
$data = "$env:APPDATA\Najm"

$work = Join-Path $env:TEMP "Najm lock $([Guid]::NewGuid().ToString('N').Substring(0, 6))"
Expand-Archive -LiteralPath $Zip -DestinationPath $work
$exe = Join-Path (Get-ChildItem -LiteralPath $work -Directory)[0].FullName 'najm.exe'
$docs = Join-Path $work 'documents'
$doc = Join-Path $docs 'Branch 12.md'
$enc = "$doc.enc"
Put $doc "# Branch 12 $secret`r`n`r`nWAN 198.51.100.7`r`n"

Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public static class Fg { [DllImport("user32.dll")] static extern IntPtr GetForegroundWindow(); [DllImport("user32.dll")] static extern int GetWindowThreadProcessId(IntPtr h, out int p); public static int Pid() { int p; GetWindowThreadProcessId(GetForegroundWindow(), out p); return p; } }'
Add-Type -TypeDefinition @'
using System; using System.Collections.Generic; using System.Diagnostics; using System.Runtime.InteropServices; using System.Text; using System.Threading;
public static class Watch {
  [DllImport("user32.dll")] static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll")] static extern int GetWindowThreadProcessId(IntPtr h, out int p);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int GetClassName(IntPtr h, StringBuilder b, int n);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int GetWindowText(IntPtr h, StringBuilder b, int n);
  public static List<string> Seen = new List<string>();
  public static void Start() { var t = new Thread(Run); t.IsBackground = true; t.Priority = ThreadPriority.Highest; t.Start(); }
  static void Run() { var last = new IntPtr(-1); while (true) { var h = GetForegroundWindow(); if (h != last) { last = h; int p; GetWindowThreadProcessId(h, out p); string n = "?";
      try { n = Process.GetProcessById(p).ProcessName; } catch { } var c = new StringBuilder(200); GetClassName(h, c, 200); var w = new StringBuilder(200); GetWindowText(h, w, 200);
      lock (Seen) Seen.Add(DateTime.UtcNow.ToString("HH:mm:ss.fff") + " " + n + " [" + c + "] " + w); } Thread.Sleep(1); } }
}
'@
[Watch]::Start()
function Keys([string]$k) { $a = [DateTime]::UtcNow.ToString('HH:mm:ss.fff'); [Windows.Forms.SendKeys]::SendWait($k); $results.Add("      diag keys $a to $([DateTime]::UtcNow.ToString('HH:mm:ss.fff')) $($k.Length)"); Start-Sleep -Milliseconds 150 }
function Where1 { $f = $AE::FocusedElement; "front=$((Get-Process -Id ([Fg]::Pid())).ProcessName) focus=$($f.Current.ControlType.ProgrammaticName -replace 'ControlType.'):$($f.Current.Name)" }
function Len([string]$label) { $e = Find $CT::Edit $label; $p = $null; if ($e -and $e.TryGetCurrentPattern([Windows.Automation.ValuePattern]::Pattern, [ref]$p)) { $p.Current.Value.Length } else { 'none' } }
function Focus([string]$label) {
    Check "field: $label" { Visible $CT::Edit $label } 15
    $results.Add("      diag before: $(Where1)")
    (Find $CT::Edit $label).SetFocus(); $t = Get-Date; $ms = -1
    while (((Get-Date) - $t).TotalMilliseconds -lt 3000) { if ((Find $CT::Edit $label).Current.HasKeyboardFocus) { $ms = [int]((Get-Date) - $t).TotalMilliseconds; break }; Start-Sleep -Milliseconds 30 }
    Start-Sleep -Milliseconds 200
    $results.Add("      diag $label focused after $ms ms; $(Where1)")
}
function Enter([string]$label) { $results.Add("      diag $label typed length $(Len $label); $(Where1)"); Keys '{ENTER}' }
function Unlock([string]$with) { Focus 'Password'; Keys '^a'; Keys $with; Enter 'Password' }
function Dump { (Window).FindAll($all, [Windows.Automation.Condition]::TrueCondition) | ForEach-Object { $v = ''; $p = $null; if ($_.TryGetCurrentPattern([Windows.Automation.ValuePattern]::Pattern, [ref]$p)) { $v = "=<$($p.Current.Value.Length)>" }; "$($_.Current.ControlType.ProgrammaticName -replace 'ControlType.'):$($_.Current.Name)$v$(if ($_.Current.IsOffscreen) { '(off)' })$(if ($_.Current.HasKeyboardFocus) { '(focus)' })" } }
function IsLocked { (Visible $CT::Text 'This file is locked') -and -not (Find $CT::Text "Branch 12 $secret") }
function FileIsLocked { (Test-Path -LiteralPath $enc) -and -not (Test-Path -LiteralPath $doc) -and [IO.File]::ReadAllText($enc, [Text.Encoding]::GetEncoding(28591)).StartsWith('MAJARRA') }

try {
    # 1. Two earlier versions in history, then a secret, then the lock.
    Start-Process $exe "`"$doc`""
    Check 'the file opens' { Visible $CT::Text "Branch 12 $secret" } 60
    Edit
    Keys '^{END}'; Keys "Second version $secret"; Keys '^s'
    Press 'Save'
    Check 'a plain version is saved' { (Text $doc) -like "*Second version $secret" }
    Check 'its earlier versions are readable, as before' { (Readable $secret).Count -ge 2 } 5
    Keys '^{END}'; Keys "{ENTER}{ENTER}set psksecret $secret-42"; Start-Sleep 1; Keys '^s'
    Check 'the secret warning offers to lock the file' { Visible $CT::Button 'Lock this file instead' }
    Shot '1-lock-this-file-instead'
    Press 'Lock this file instead'
    Check 'the dialog says that a lost password is final' { Visible $CT::Text "A lost password can't be recovered. Not by Najm, not by its maker, not by anyone. Keep it in your password manager." }
    Focus 'Password'; Keys 'short{ENTER}'
    Check 'a short password is refused' { Visible $CT::Text 'Use at least 8 characters.' }
    Focus 'Password'; Keys '^a'; Keys $pw
    Focus 'The same password again'; Keys 'made-up sentence for test{ENTER}'
    Check 'a typing mistake is caught' { (Visible $CT::Text 'The two passwords are different. Use Show to compare them.') -and (Test-Path -LiteralPath $doc) }
    Shot '2-lock-dialog'
    Focus 'The same password again'; Keys '^a'; Keys $pw; Enter 'The same password again'
    Check 'the file is locked: only the .enc file is there' { FileIsLocked }
    Check 'it stays open to its owner, with the text just typed' { (Visible $CT::Edit 'Editor') -and (Visible $CT::Button 'Lock now') -and (Find $CT::Text "set psksecret $secret-42") }
    Check 'the window title gives nothing away' { (Title) -like 'Branch 12.md.enc*' -and (Title) -notlike "*$secret*" } 5
    Shot '3-locked-and-open'
    Check 'no readable copy is left in the folder or in Najm''s own' { $script:left = Readable $secret; -not $left } 5
    if ($left) { $left | ForEach-Object { $results.Add("      readable: $_") } }

    # 2. Typing and saving.
    Keys '^{END}'; Keys "{ENTER}typed after the lock $secret"; Start-Sleep 2
    Check 'text that isn''t saved is not readable either' { $script:left = Readable $secret; -not $left -and (Test-Path "$data\drafts\*.json") } 5
    if ($left) { $left | ForEach-Object { $results.Add("      readable: $_") } }
    $before = (Get-FileHash -LiteralPath $enc).Hash
    Keys '^s'
    Check 'Ctrl+S saves without asking about secrets' { (Get-FileHash -LiteralPath $enc).Hash -ne $before -and -not (Visible $CT::Button 'Keep it') -and -not (Test-Path "$data\drafts\*.json") }
    Press 'History'
    Check 'its history opens' { Visible $CT::Button 'Go back to this version' }
    Shot '4-history-of-a-locked-file'
    Keys '{ESC}'

    # 3. Lock now, wrong password, right password.
    Press 'Lock now'
    Check 'the file locks and its text is gone from the window' { (IsLocked) -and -not (Find $CT::Edit 'Editor') }
    Shot '5-locked'
    Unlock 'not the password'
    Check 'a wrong password is refused' { Visible $CT::Text "This password doesn't open the file. Check the keyboard language and Caps Lock." }
    if ($failed) { $results.Add('      all text: ' + ((Dump) -join ' | ')) }
    Shot '6-wrong-password'
    Start-Sleep 2
    Unlock $pw
    Check 'the right one opens it' { Visible $CT::Text "Branch 12 $secret" }
    Shot '7-unlocked'

} catch {
    $failed++; $results.Add("FAIL  the check itself stopped: $($_.Exception.Message) at line $($_.InvocationInfo.ScriptLineNumber)")
    Shot '99-stopped-here'
} finally {
    foreach ($x in [Watch]::Seen) { $results.Add("      diag front $x") }
    if ($failed) { foreach ($e in Log) { $results.Add("      log: $($e.time) $($e.event) $($e.detail)") } }
    Copy-Item "$data\logs\*.jsonl" $Out -ErrorAction SilentlyContinue
    $results.Add($(if ($failed) { "$failed check(s) failed" } else { 'All checks passed' }))
    [IO.File]::WriteAllLines((Join-Path $Out 'results.txt'), $results)
    Najm | Stop-Process -Force -ErrorAction SilentlyContinue
}
Get-Content (Join-Path $Out 'results.txt')
if ($failed) { exit 1 }
