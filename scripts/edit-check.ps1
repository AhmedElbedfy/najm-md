#Requires -Version 5.1
<#
.SYNOPSIS
  Edits, saves and organizes files with the packed Najm on a real Windows
  desktop, like a person with a keyboard and a mouse, and checks the files
  on disk. Run by CI with Windows PowerShell 5.1.
.DESCRIPTION
  Uses the zip people download, with no special build or switch. It writes to
  Documents\Najm and %APPDATA%\Najm, so run it on a throwaway machine.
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
function Row([string]$name) { Find $CT::TreeItem $name }
# Presses a key on a row until its dialog opens: a click would open the file,
# and SetFocus can swallow the key (see Focus in desktop.ps1).
function RowKey([string]$name, [string]$key, [string]$dialog) {
    foreach ($try in 1..3) {
        (Row $name).SetFocus(); Start-Sleep -Milliseconds 300; Keys $key
        foreach ($i in 1..12) { if (Visible $CT::Text $dialog) { return }; Start-Sleep -Milliseconds 400 }
    }
}

$work = Join-Path $env:TEMP "Najm edit $([Guid]::NewGuid().ToString('N').Substring(0, 6))"
Expand-Archive -LiteralPath $Zip -DestinationPath $work
$exe = Join-Path (Get-ChildItem -LiteralPath $work -Directory)[0].FullName 'najm.exe'
$doc = Join-Path $work 'downloads\Branch notes.md'
Put $doc "# Branch notes`r`n`r`nPeer 198.51.100.7`r`n"
$ws = Join-Path ([Environment]::GetFolderPath('MyDocuments')) 'Najm'
if (Test-Path -LiteralPath $ws) { throw "$ws already exists on this machine." }

try {
    # 1. Edit and save a file outside the workspace.
    Start-Process $exe "`"$doc`""
    Check 'the file opens in the read view' { Visible $CT::Text 'Branch notes' } 60
    Edit
    Keys '^{END}'; Keys 'Second line'
    Check 'the preview follows typing' { Visible $CT::Text 'Second line' }
    Shot '1-editor'
    Keys '^s'
    Check 'it asks before changing a file outside the workspace' { Visible $CT::Text 'Save changes to this file?' }
    Check 'nothing is written yet' { (Text $doc) -ceq "# Branch notes`r`n`r`nPeer 198.51.100.7`r`n" } 1
    Shot '2-confirm'
    Press 'Save'
    Check 'the file is saved, with its Windows line endings' { (Text $doc) -ceq "# Branch notes`r`n`r`nPeer 198.51.100.7`r`nSecond line" }
    Check 'no temporary file is left' { @(Get-ChildItem -LiteralPath (Split-Path $doc) -Force).Count -eq 1 } 3

    # 2. The file changes on disk while text is being typed.
    Keys '^{END}'; Keys ' mine'
    Put $doc "# Branch notes`r`n`r`nPeer 203.0.113.9`r`n"
    Keys '^s'
    Check 'a change on disk is shown, not overwritten' { (Visible $CT::Text 'This file changed on disk') -and (Text $doc) -like '*203.0.113.9*' }
    Shot '3-conflict'
    Press 'Replace with my text'
    Check 'my text replaces it after I choose so' { (Text $doc) -like '*198.51.100.7*Second line mine' }
    Press 'History'
    Check 'history opens' { Visible $CT::Button 'Go back to this version' }
    Shot '4-history'
    Keys '{ESC}' # "Close" is also the name of the window's own button
    Check 'Esc closes it' { -not (Visible $CT::Button 'Go back to this version') } 5

    # 3. Another program holds the file open without sharing it.
    $hold = [IO.File]::Open($doc, 'Open', 'Read', 'None')
    try {
        Keys '^{END}'; Keys ' held'; Keys '^s'
        Check 'a file in use is not lost: the text stays unsaved' { @(Tabs).Count -eq 1 -and (Title) -like '*Branch notes*' -and (Log | Where-Object { $_.event -eq 'save_failed' }) }
        Check 'it says why' { Visible $CT::Text "This file can't be read right now; another program may have it open, or you may not have permission" } 5
        Shot '5-in-use'
    } finally { $hold.Dispose() }
    Keys '^s'
    Check 'and it saves once the file is free' { (Text $doc) -like '*Second line mine held' }

    # 4. A secret.
    Keys '^{END}'; Keys '{ENTER}{ENTER}set psksecret Example-Key-42'; Keys '^s'
    Check 'a secret stops the save' { (Visible $CT::Text 'This looks like a password or key') -and (Text $doc) -notlike '*Example-Key*' }
    Shot '6-secret'
    Press 'Use a placeholder'
    Check 'a placeholder is saved instead' { (Text $doc) -like '*set psksecret <REDACTED:secret>' }
    Check 'the log never holds the secret' { -not (Get-ChildItem "$env:APPDATA\Najm\logs\*.jsonl" | Select-String -SimpleMatch 'Example-Key') } 1

    # 5. Najm is killed with unsaved text.
    Keys '^{END}'; Keys '{ENTER}typed before the crash'; Start-Sleep 2
    Najm | Stop-Process -Force; Start-Sleep 1
    Check 'after a crash the file on disk is whole' { (Text $doc) -like '# Branch notes*REDACTED:secret>' } 1
    Start-Process $exe
    Check 'Najm offers the unsaved text' { Visible $CT::Button 'Continue with it' } 60
    Shot '7-after-crash'
    Press 'Continue with it'
    Check 'the text is back' { Visible $CT::Text 'typed before the crash' }
    Keys '^s'; Check 'it asks again after a restart' { Visible $CT::Text 'Save changes to this file?' }
    Press 'Save'
    Check 'and saves' { (Text $doc) -like '*typed before the crash' -and (Title) -notlike "$([char]0x25CF)*" } # the dot: not saved yet

    # 6. Closing the window with unsaved text.
    Keys '^{END}'; Keys ' last words'
    Najm | ForEach-Object { $_.CloseMainWindow() | Out-Null }
    Check 'closing asks about unsaved text' { Visible $CT::Text 'Save your text before closing?' }
    Shot '8-closing'
    Press 'Cancel'
    Check 'Cancel keeps Najm open' { Start-Sleep 1; (Najm).Count -eq 1 } 3
    Najm | ForEach-Object { $_.CloseMainWindow() | Out-Null }
    Check 'closing asks again' { Visible $CT::Text 'Save your text before closing?' }
    Press 'Save'
    Check 'Najm saves and closes' { (Najm).Count -eq 0 -and (Text $doc) -like '*last words' }

    # 7. The workspace: Documents\Najm.
    Start-Process $exe
    Check 'the start screen offers a workspace' { Visible $CT::Button 'Use this folder' } 60
    Shot '9-setup'
    Press 'Use this folder'
    Check 'Documents\Najm is made' { Test-Path -LiteralPath $ws }
    Put "$ws\README.md" "# Team notes`n`nStart here.`n"
    Put "$ws\network\vpn.md" "# VPN failover`n`n[Index](../README.md) and [outside](../../outside.md) and [junction](../way-out/secret.md)`n`n![x](../way-out/secret.png)`n"
    Put "$ws\..\outside.md" "# Outside`n"
    Put "$work\secret\secret.md" "# Secret`n"
    Copy-Item (Join-Path (Split-Path $exe) 'outside-folder\secret.png') "$work\secret\secret.png"
    cmd /c "mklink /J `"$ws\way-out`" `"$work\secret`"" | Out-Null
    Check 'new files appear by themselves' { (Visible $CT::TreeItem 'network') -and (Visible $CT::TreeItem 'vpn.md') -and (Visible $CT::TreeItem 'README.md') }
    Check 'a junction out of the workspace is not in the tree' { -not (Row 'way-out') -and -not (Row 'secret.md') } 1
    Click (Row 'vpn.md')
    Check 'a file opens from the tree' { Visible $CT::Text 'VPN failover' }
    Check 'its picture through the junction is refused' { Log | Where-Object { $_.event -eq 'image_blocked' -and $_.detail -eq '../way-out/secret.png' } }
    Click (Find $CT::Hyperlink 'outside')
    Check 'a link out of the workspace is refused' { Log | Where-Object { $_.event -eq 'link_blocked' -and $_.detail -eq '../../outside.md' } }
    Click (Find $CT::Hyperlink 'junction')
    Check 'a link through the junction is refused' { Log | Where-Object { $_.event -eq 'link_blocked' -and $_.detail -eq '../way-out/secret.md' } }
    Click (Find $CT::Hyperlink 'Index')
    Check '../README.md opens' { Visible $CT::Text 'Team notes' }
    Check 'nothing outside was opened' { -not (Log | Where-Object { $_.event -eq 'open' -and ($_.path -like '*secret*' -or $_.path -like '*outside*') }) } 1
    Shot '10-workspace'

    # 8. New, search, rename a folder, delete, restore.
    Keys '^n'; Check 'new file dialog' { Visible $CT::Text 'New file' }
    Keys 'Switch list{ENTER}'
    Check 'a new file opens in the editor' { (Test-Path -LiteralPath "$ws\Switch list.md") -and (Visible $CT::Edit 'Editor') }
    Start-Sleep -Milliseconds 500
    Keys '^{END}'; Keys 'Core switch in rack 2'; Keys '^s'
    Check 'it saves without asking inside the workspace' { (Text "$ws\Switch list.md") -like '*Core switch in rack 2' }
    Keys '{ESC}'
    Keys '^+f'; Keys 'rack 2'
    Check 'search finds the new text' { Visible $CT::Text '1 file' }
    Shot '11-search'
    Keys '{ESC}'
    Click (Row 'vpn.md'); Check 'vpn.md is open' { (Title) -like 'VPN failover*' }
    RowKey 'network' '{F2}' 'Rename network'
    Check 'rename dialog' { Visible $CT::Text 'Rename network' }
    Keys 'Network team{ENTER}'
    Check 'a folder with an open file is renamed' { (Test-Path -LiteralPath "$ws\Network team\vpn.md") -and -not (Test-Path -LiteralPath "$ws\network") }
    Edit; Keys '^{END}'; Keys 'after the rename'; Keys '^s'
    Check 'the open file saves in its new place' { (Text "$ws\Network team\vpn.md") -like '*after the rename' }
    Keys '{ESC}'
    Check 'Esc leaves the editor' { -not (Visible $CT::Edit 'Editor') } # it takes the focus with it
    RowKey 'README.md' '{F2}' 'Rename README.md'
    Check 'rename dialog for a file' { Visible $CT::Text 'Rename README.md' } # typing before it is open goes nowhere
    Keys 'Readme{ENTER}'
    Check 'only the case of a name can change' { @(Get-ChildItem -LiteralPath $ws -Filter 'readme.md').Name -ccontains 'Readme.md' }
    RowKey 'Switch list.md' '{DELETE}' 'Delete Switch list.md?'
    Check 'delete asks' { Visible $CT::Text 'Delete Switch list.md?' }
    Press 'Delete'
    Check 'the file is gone from the folder' { -not (Test-Path -LiteralPath "$ws\Switch list.md") }
    # A long Recent list must not push the Trash button out of view (it did once).
    Press 'Trash'
    Check 'it is in the trash' { Visible $CT::Button 'Restore Switch list.md' }
    Shot '12-trash'
    Press 'Restore Switch list.md'
    Check 'it comes back whole' { (Text "$ws\Switch list.md") -like '*Core switch in rack 2' }

    # 9. The tools around the editor.
    Put "$ws\Tools.md" "# Tools check`n`nPeer 192.0.2.44 here`n`n``````mermaid`nflowchart LR`n  A[Branch 12] --> B[Head office]`n```````n"
    Check 'the new file is in the tree' { Visible $CT::TreeItem 'Tools.md' }
    Click (Row 'Tools.md')
    Check 'a diagram shows as a picture' { Find $CT::Image 'Diagram (flowchart). Its text can be shown with the Text button.' }
    Shot '13-diagram'
    Keys '^f'; Check 'find in the document opens' { Visible $CT::Edit 'Find in this document' }
    Keys '192.0.2.44'; Check 'it finds the words' { Visible $CT::Text '1 of 1' }
    Shot '14-find'
    Keys '{ESC}'
    Press 'Edit'; Check 'Edit shows the editor alone' { (Visible $CT::Edit 'Editor') -and -not (Visible $CT::Image 'Diagram (flowchart). Its text can be shown with the Text button.') }
    Press 'Split'; Check 'Split shows both' { (Visible $CT::Edit 'Editor') -and (Visible $CT::Text 'Peer 192.0.2.44 here') }
    Keys '^{HOME}{DOWN}{DOWN}{HOME}+{END}'; Press 'Bold (Ctrl+B)'; Keys '^s'
    Check 'the Bold button makes the line bold' { (Text "$ws\Tools.md") -like '*`*`*Peer 192.0.2.44 here`*`**' }
    Shot '15-toolbar'
    # Words typed right after Ctrl+S, then the window closes at once.
    Keys '^{END}'; Keys 'one'
    [Windows.Forms.SendKeys]::SendWait('^stwo'); Najm | ForEach-Object { $_.CloseMainWindow() | Out-Null }
    Check 'closing right after Ctrl+S asks about the words typed since' { Visible $CT::Text 'Save your text before closing?' }
    Press 'Save'
    Check 'those words are saved' { (Najm).Count -eq 0 -and (Text "$ws\Tools.md") -like '*onetwo' }
    Start-Process $exe
    Check 'Najm starts again' { Visible $CT::TreeItem 'Tools.md' } 60

    # 10. The network, after everything Najm can do.
    $ids = @((Najm)[0].Id) + @(Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'").ProcessId
    Check 'network: no TCP connection after editing and searching' {
        -not (Get-NetTCPConnection -ErrorAction SilentlyContinue | Where-Object { $ids -contains $_.OwningProcess -and $_.State -ne 'Bound' }) } 3
    StopNajm
    Check 'closes without a question when all is saved' { (Najm).Count -eq 0 } 3
    Start-Process $exe
    Check 'the workspace is remembered' { Visible $CT::TreeItem 'Network team' } 60
    StopNajm
} catch {
    $failed++; $results.Add("FAIL  the check itself stopped: $($_.Exception.Message) at line $($_.InvocationInfo.ScriptLineNumber)")
    Shot '99-stopped-here'
} finally {
    if ($failed) { foreach ($e in Log | Select-Object -Last 15) { $results.Add("      log: $($e.event) $($e.path) $($e.detail)") } }
    foreach ($e in Log | Where-Object { $_.event -eq 'ready' }) { $results.Add("      window ready: $($e.detail)") }
    Copy-Item "$env:APPDATA\Najm\logs\*.jsonl" $Out -ErrorAction SilentlyContinue
    $results.Add($(if ($failed) { "$failed check(s) failed" } else { 'All checks passed' }))
    [IO.File]::WriteAllLines((Join-Path $Out 'results.txt'), $results)
    Najm | Stop-Process -Force -ErrorAction SilentlyContinue
}
Get-Content (Join-Path $Out 'results.txt')
if ($failed) { exit 1 }
