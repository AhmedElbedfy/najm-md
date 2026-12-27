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

function Unlock([string]$with) { Focus 'Password'; Keys '^a'; Keys "$with{ENTER}" }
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
    Focus 'The same password again'; Keys '^a'; Keys "$pw{ENTER}"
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
    Shot '6-wrong-password'
    Start-Sleep 2
    Unlock $pw
    Check 'the right one opens it' { Visible $CT::Text "Branch 12 $secret" }
    Shot '7-unlocked'

    # 4. Locking by itself after one minute without use, with text not saved.
    Press 'Settings'
    Check 'Settings offers the times' { Find $CT::ComboBox 'Lock open files again after' }
    Shot '8-settings'
    # A list opens on a click, so this one needs SetFocus: again, if the key got lost.
    foreach ($try in 1..3) {
        (Find $CT::ComboBox 'Lock open files again after').SetFocus(); Start-Sleep -Milliseconds 300; Keys '{UP}'; Start-Sleep -Milliseconds 500 # from 5 minutes
        if (@(Log | Where-Object { $_.event -eq 'setting' }).Count) { break }
    }
    Check 'one minute is chosen' { @(Log | Where-Object { $_.event -eq 'setting' })[-1].detail -like 'lock after 1 idle*' } 5
    Press 'Done'
    Edit; Keys '^{END}'; Keys "{ENTER}idle words $secret"
    $since = Get-Date
    Start-Sleep 40
    Check 'after 40 seconds it is still open' { Visible $CT::Edit 'Editor' } 1
    Check 'after a minute without use it locks' { IsLocked } 60
    $results.Add("      locked after $([int]((Get-Date) - $since).TotalSeconds) seconds")
    Shot '9-locked-by-itself'
    Check 'nothing readable is left' { -not (Readable $secret) } 5
    Unlock $pw
    Check 'the text that wasn''t saved comes back by itself' { (Visible $CT::Edit 'Editor') -and (Find $CT::Text "idle words $secret") }
    Keys '^s'; Start-Sleep 1

    # 5. Windows says it was locked, right after a key press.
    Keys '^{END}'; Keys ' lastkey'
    [Win]::PostMessage((Najm)[0].MainWindowHandle, 0x2B1, [IntPtr]7, [IntPtr]::Zero) | Out-Null
    Check 'it locks when Windows locks' { (IsLocked) -and (Visible $CT::Text 'Najm locked it when Windows was locked.') } 10
    Unlock $pw
    Check 'even the last word typed is there' { Find $CT::Text "idle words $secret lastkey" }
    [Win]::PostMessage((Najm)[0].MainWindowHandle, 0x218, [IntPtr]4, [IntPtr]::Zero) | Out-Null
    Check 'it locks when the PC goes to sleep' { IsLocked } 10

    # 6. Najm is killed while a locked file is open with unsaved text.
    Unlock $pw
    Check 'unlocked again' { Visible $CT::Edit 'Editor' }
    Keys '^{END}'; Keys ' beforecrash'; Start-Sleep 2
    Najm | Stop-Process -Force; Start-Sleep 1
    Check 'after a crash nothing is readable' { -not (Readable $secret) } 5
    Start-Process $exe
    Check 'Najm says that there is unsaved text' { Visible $CT::Text "It has text you didn't save. That is encrypted too, and comes back when you unlock." } 60
    Unlock $pw
    Press 'Continue with it'
    Check 'and it is back' { Find $CT::Text "idle words $secret lastkey beforecrash" }
    Keys '^s'; Press 'Save' # asked once per start
    Check 'and saved' { -not (Test-Path "$data\drafts\*.json") }

    # 7. Another password, then the damaged file, then no password.
    Press 'Password'
    Press "Change password$dots"
    Focus 'Current password'; Keys $pw
    Focus 'New password'; Keys $pw2
    Focus 'The new password again'; Keys "$pw2{ENTER}"
    Check 'the password is changed' { Log | Where-Object { $_.event -eq 'password_changed' } }
    Keys '^l'
    Check 'Ctrl+L locks' { IsLocked }
    Unlock $pw
    Check 'the old password no longer opens it' { Visible $CT::Text "This password doesn't open the file. Check the keyboard language and Caps Lock." }
    Start-Sleep 3
    Unlock $pw2
    Check 'the new one does' { Visible $CT::Text "Branch 12 $secret" }
    StopNajm
    $b = [IO.File]::ReadAllBytes($enc); $b[$b.Length - 5] = $b[$b.Length - 5] -bxor 1; [IO.File]::WriteAllBytes($enc, $b)
    Start-Process $exe "`"$enc`""
    Check 'the damaged file shows as locked' { Visible $CT::Text 'This file is locked' } 60
    Unlock $pw2
    Check 'Najm says that it is damaged and offers its earlier versions' { (Visible $CT::Text 'This file is damaged') -and (Visible $CT::Button 'Earlier versions') }
    Shot '10-damaged'
    Press 'Earlier versions'; Press 'Go back to this version'
    Check 'an earlier version brings it back' { Visible $CT::Text "Branch 12 $secret" }
    Check 'still nothing readable' { -not (Readable $secret) } 5

    # 8. The activity log.
    Press 'Settings'; Press 'Show the log'
    Check 'the log opens' { (Visible $CT::Text 'Activity log') -and (Window).FindFirst($all, (New-Object Windows.Automation.PropertyCondition($AE::NameProperty, 'Locked with a password'))) }
    Shot '11-activity-log'
    Keys '{ESC}'
    $log = (Get-ChildItem "$data\logs\*.jsonl" | Get-Content -Raw -Encoding UTF8) -join ''
    Check 'the log holds no text and no password' { $log -notmatch $secret -and $log -notmatch 'made-up' -and $log -notmatch 'not the password' -and $log -match '"lock_file"' -and $log -match '"unlock_failed"' } 1

    # 9. No password any more.
    Press 'Password'; Press "Remove password$dots"
    Focus 'Current password'; Keys "$pw2{ENTER}"
    Check 'removing the password gives the plain file back' { (Test-Path -LiteralPath $doc) -and -not (Test-Path -LiteralPath $enc) -and (Text $doc) -like "*$secret*beforecrash" }
    Shot '12-password-removed'


    # 10. A new file, locked before anything is typed, and search.
    $ws = Join-Path ([Environment]::GetFolderPath('MyDocuments')) 'Najm'
    if (-not (Visible $CT::Button 'New')) { Keys '^n'; Press 'Use this folder' }
    Check 'the workspace is open' { Visible $CT::Button 'New' }
    Keys '^n'; Check 'new file dialog' { Visible $CT::Text 'New file' }
    Keys 'Router secrets'
    Click (Find $CT::CheckBox 'Lock it with a password before I type anything'); Start-Sleep -Milliseconds 300
    Shot '13-new-locked-file'
    Press 'Create'
    Focus 'Password'; Keys $pw; Focus 'The same password again'; Keys "$pw{ENTER}"
    $new = Join-Path $ws 'Router secrets.md.enc'
    Check 'the new file is locked and ready to type' { (Test-Path -LiteralPath $new) -and -not (Test-Path -LiteralPath (Join-Path $ws 'Router secrets.md')) -and (Visible $CT::Edit 'Editor') }
    Start-Sleep -Milliseconds 500
    Keys '^{END}'; Keys '{ENTER}Quasar-Pebble 192.0.2.1'; Keys '^s'; Start-Sleep 1
    Keys '^+f'; Keys 'quasar-pebble'
    Check 'search finds the text while it is open' { Visible $CT::Text '1 file' }
    Shot '14-search-while-open'
    Keys '^+l'
    Check 'and not once it is locked' { (Visible $CT::Text 'Nothing found.') -and (Visible $CT::Text 'This file is locked') }
    Check 'it is not readable anywhere on disk' { $docs = $ws; -not (Readable 'Quasar-Pebble') } 5
    Keys '^+f'; Keys '^a{DEL}'
    Start-Process $exe "`"$doc`""
    Check 'back to the first file' { Visible $CT::Text "Branch 12 $secret" }

    # 11. The network, then Windows really locks. Nothing can be seen after that.
    $ids = @((Najm)[0].Id) + @(Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'").ProcessId
    Check 'network: no TCP connection after all this' {
        -not (Get-NetTCPConnection -ErrorAction SilentlyContinue | Where-Object { $ids -contains $_.OwningProcess -and $_.State -ne 'Bound' }) } 3
    Press "Lock$dots"
    Focus 'Password'; Keys $pw; Focus 'The same password again'; Keys "$pw{ENTER}"
    Check 'locked once more' { (FileIsLocked) -and (Visible $CT::Button 'Lock now') }
    $n = @(Log | Where-Object { $_.event -eq 'lock' }).Count
    rundll32.exe user32.dll,LockWorkStation
    Check 'Windows'' own lock reaches Najm' { @(Log | Where-Object { $_.event -eq 'lock' -and $_.detail -eq 'windows' }).Count -gt 0 -and @(Log | Where-Object { $_.event -eq 'lock' }).Count -gt $n } 20
    Najm | Stop-Process -Force; Start-Sleep 2
    Check 'and nothing readable is left on disk' { $script:left = Readable $secret; -not $left } 5
    if ($left) { $left | ForEach-Object { $results.Add("      readable: $_") } }
} catch {
    $failed++; $results.Add("FAIL  the check itself stopped: $($_.Exception.Message) at line $($_.InvocationInfo.ScriptLineNumber)")
    Shot '99-stopped-here'
} finally {
    if ($failed) { foreach ($e in Log | Select-Object -Last 20) { $results.Add("      log: $($e.event) $($e.path) $($e.detail)") } }
    Copy-Item "$data\logs\*.jsonl" $Out -ErrorAction SilentlyContinue
    $results.Add($(if ($failed) { "$failed check(s) failed" } else { 'All checks passed' }))
    [IO.File]::WriteAllLines((Join-Path $Out 'results.txt'), $results)
    Najm | Stop-Process -Force -ErrorAction SilentlyContinue
}
Get-Content (Join-Path $Out 'results.txt')
if ($failed) { exit 1 }
