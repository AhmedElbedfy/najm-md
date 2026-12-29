#Requires -Version 5.1
<#
.SYNOPSIS
  Installs, updates, uses and removes the Najm MSI on a real Windows desktop
  and checks every step. Run by CI with Windows PowerShell 5.1.
.DESCRIPTION
  Installs three ways: silently as the signed-in user, silently as SYSTEM with
  no user (how a Group Policy push runs) and by clicking through the window.
  It needs administrator rights and changes the registry, Program Files and
  %APPDATA%\Najm, so run it on a throwaway machine only.
.PARAMETER Msi
  The MSI to release.
.PARAMETER Old
  An MSI with a lower version and a different najm.exe, for the update test.
.PARAMETER Previous
  The MSI of the last published version, for a real update.
.PARAMETER Zip
  The portable zip. Its najm.exe must be the one inside the MSI.
.PARAMETER Out
  Folder for screenshots, Windows Installer logs and results.txt.
#>
param([Parameter(Mandatory)][string]$Msi, [Parameter(Mandatory)][string]$Old, [Parameter(Mandatory)][string]$Previous, [Parameter(Mandatory)][string]$Zip, [Parameter(Mandatory)][string]$Out)
$ErrorActionPreference = 'Stop'
$desktop = Join-Path (Split-Path $PSScriptRoot -Parent) 'scripts\desktop.ps1'
. $desktop

$Msi = (Resolve-Path -LiteralPath $Msi).ProviderPath
$Old = (Resolve-Path -LiteralPath $Old).ProviderPath
$Previous = (Resolve-Path -LiteralPath $Previous).ProviderPath
$version = [regex]::Match((Split-Path $Msi -Leaf), '\d+\.\d+\.\d+').Value
$folder = Join-Path $env:ProgramFiles 'Najm'
$exe = Join-Path $folder 'najm.exe'
$link = Join-Path $env:ProgramData 'Microsoft\Windows\Start Menu\Programs\Najm.lnk'
$data = Join-Path $env:APPDATA 'Najm'
$hklm = 'HKLM:\SOFTWARE\Classes'
$hkcu = 'HKCU:\Software\Classes'
$script:n = 0

function Section([string]$text) { $results.Add("-- $text"); Write-Host "`n== $text" -ForegroundColor Cyan }
function Hash([string]$path) { (Get-FileHash -Algorithm SHA256 -LiteralPath $path).Hash }
function Value([string]$key, [string]$name = '') { $k = Get-Item -LiteralPath $key -ErrorAction SilentlyContinue; if ($k) { $k.GetValue($name) } }
function HasValue([string]$key, [string]$name) { $k = Get-Item -LiteralPath $key -ErrorAction SilentlyContinue; [bool]($k -and $k.GetValueNames() -contains $name) }
function LogFile([string]$what) { $script:n++; Join-Path $Out ('msi-{0:00}-{1}.log' -f $script:n, $what) }
# Runs msiexec and returns its exit code.
function Msiexec([string]$verb, [string]$file, [string]$what) { # $file: an MSI or a product code
    $p = Start-Process msiexec.exe -PassThru -ArgumentList "$verb `"$file`" /qn /l*v `"$(LogFile $what)`""
    if (-not $p.WaitForExit(180000)) { throw "msiexec ($what) did not finish" }
    $p.ExitCode
}
# The same, as SYSTEM and with no signed-in user.
function MsiexecAsSystem([string]$verb, [string]$file, [string]$what) {
    $a = New-ScheduledTaskAction -Execute 'msiexec.exe' -Argument "$verb `"$file`" /qn /l*v `"$(LogFile $what)`""
    Register-ScheduledTask -TaskName 'NajmCheck' -Action $a -User 'SYSTEM' -RunLevel Highest -Force | Out-Null
    try {
        Start-ScheduledTask -TaskName 'NajmCheck'
        $until = (Get-Date).AddSeconds(180)
        # Not a result yet: 267009 is "still running", 267011 is "has not run".
        do { Start-Sleep -Milliseconds 500; $r = (Get-ScheduledTaskInfo -TaskName 'NajmCheck').LastTaskResult }
        until ($r -notin 267009, 267011 -or (Get-Date) -gt $until)
        $r
    } finally { Unregister-ScheduledTask -TaskName 'NajmCheck' -Confirm:$false }
}
# What Windows lists under "Open with", asked from a new process each time.
function OpenWithList([string]$ext) {
    $tmp = Join-Path $env:TEMP 'najm-openwith'
    @(powershell -NoProfile -ExecutionPolicy Bypass -Command "`$Out = '$tmp'; . '$desktop'; [Win]::OpenWithNames('$ext')")
}
function Installed { @(Get-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*', 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*' -ErrorAction SilentlyContinue | Where-Object { $_.PSObject.Properties['DisplayName'] -and $_.DisplayName -eq 'Najm' }) }
function RunningFrom([string]$path) { $p = Najm; $p.Count -eq 1 -and $p[0].Path -eq $path }
function Register { powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $portable 'register-open-with.ps1') 2>&1 | Out-String }

function CheckInstalled([string]$wantHash, [string]$wantVersion) {
    Check 'Program Files\Najm holds najm.exe and nothing else' { @(Get-ChildItem -LiteralPath $folder -Recurse -Force).Count -eq 1 -and (Hash $exe) -eq $wantHash } 1
    Check "Windows lists one Najm, version $wantVersion" { $i = @(Installed); $i.Count -eq 1 -and $i[0].DisplayVersion -eq $wantVersion } 1
    Check 'Start menu shortcut opens the installed copy' { (New-Object -ComObject WScript.Shell).CreateShortcut($link).TargetPath -eq $exe } 1
    Check 'open command is exact' {
        $want = "`"$exe`" `"%1`""
        (Value "$hklm\Najm.Markdown\shell\open\command") -ceq $want -and (Value "$hklm\Applications\najm.exe\shell\open\command") -ceq $want } 1
    if ($wantHash -eq $newHash) { Check 'Najm and its files have their icons' { (Value "$hklm\Najm.Markdown\DefaultIcon") -ceq "`"$exe`",1" -and (Value "$hklm\Applications\najm.exe\DefaultIcon") -ceq "`"$exe`",0" } 1 }
    Check '.md, .markdown and .enc list Najm and keep the other app as default' {
        (HasValue "$hklm\.md\OpenWithProgids" 'Najm.Markdown') -and (HasValue "$hklm\.markdown\OpenWithProgids" 'Najm.Markdown') -and (HasValue "$hklm\.enc\OpenWithProgids" 'Najm.Markdown') -and
        (HasValue "$hklm\.md\OpenWithProgids" 'Other.Markdown') -and (Value "$hklm\.md") -eq 'Other.Markdown' } 1
    Check 'ordinary users cannot change the program' {
        -not ((Get-Acl -LiteralPath $exe).Access | Where-Object { $_.AccessControlType -eq 'Allow' -and "$($_.FileSystemRights)" -match 'Write|Modify|FullControl' -and
            $_.IdentityReference.Value -notmatch 'SYSTEM|Administrators|TrustedInstaller' }) } 1
}
function CheckRemoved {
    Check 'program folder is gone' { -not (Test-Path -LiteralPath $folder) } 5
    Check 'Start menu shortcut is gone' { -not (Test-Path -LiteralPath $link) } 1
    Check 'Windows no longer lists Najm' { @(Installed).Count -eq 0 } 1
    Check 'registry entries are gone' {
        -not (Test-Path 'HKLM:\SOFTWARE\Najm') -and -not (Test-Path "$hklm\Najm.Markdown") -and -not (Test-Path "$hklm\Applications\najm.exe") -and
        -not (HasValue "$hklm\.md\OpenWithProgids" 'Najm.Markdown') -and -not (HasValue "$hklm\.markdown\OpenWithProgids" 'Najm.Markdown') -and -not (HasValue "$hklm\.enc\OpenWithProgids" 'Najm.Markdown') } 1
    Check 'the other app keeps its .md entries' { (HasValue "$hklm\.md\OpenWithProgids" 'Other.Markdown') -and (Value "$hklm\.md") -eq 'Other.Markdown' } 1
    Check 'the Markdown file is untouched' { (Hash $doc) -eq $docHash } 1
    Check 'Najm''s settings and log are kept' { (Test-Path "$data\instance.key") -and (Test-Path "$data\logs") } 1
}

if ((Najm).Count) { throw 'Najm is already running on this machine.' }
if (@(Installed).Count -or (Test-Path -LiteralPath $folder)) { throw 'Najm is already installed on this machine.' }
UseBigScreen
$os = Get-CimInstance Win32_OperatingSystem
$results.Add("$($os.Caption) $($os.Version), $(Split-Path $Msi -Leaf)"); Write-Host $results[0]

# The person's own Markdown file, and a portable copy registered with the script.
$work = Join-Path $env:TEMP "Najm msi $([Guid]::NewGuid().ToString('N').Substring(0, 6))"
Expand-Archive -LiteralPath $Zip -DestinationPath $work
$portable = (Get-ChildItem -LiteralPath $work -Directory)[0].FullName
$portableExe = Join-Path $portable 'najm.exe'
$newHash = Hash $portableExe
$docs = Join-Path ([Environment]::GetFolderPath('MyDocuments')) 'Najm check'
New-Item -ItemType Directory -Force $docs | Out-Null
$doc = Join-Path $docs 'Branch notes.md'
[IO.File]::WriteAllText($doc, "# Installed copy`n`nOpened through the entry the installer made.`n")
$docHash = Hash $doc
# Another app already owns .md on this PC.
New-Item -Path "$hklm\.md\OpenWithProgids" -Force | Out-Null
Set-Item -LiteralPath "$hklm\.md" -Value 'Other.Markdown'
New-ItemProperty -LiteralPath "$hklm\.md\OpenWithProgids" -Name 'Other.Markdown' -Value '' | Out-Null

try {
    Section "Update from the published $(Split-Path $Previous -Leaf)"
    $code = Msiexec '/i' $Previous 'install-previous'
    Check "the published version installs (exit code $code)" { $code -eq 0 } 1
    $before = Hash $exe
    [Win]::OpenAs($doc, 'Najm.Markdown')
    Check 'it opens a file' { Visible $CT::Text 'Installed copy' } 60
    # The published version keeps earlier versions and unsaved text readable.
    $word = 'Zircon-Lantern'
    $plain = Join-Path $docs 'Branch 30.md'
    Put $plain "# Branch 30 $word`r`n`r`nWAN 203.0.113.9`r`n"
    [Win]::OpenAs($plain, 'Najm.Markdown')
    Check 'it opens a second file' { Visible $CT::Text "Branch 30 $word" }
    Edit; Keys '^{END}'; Keys 'saved once'; Keys '^s'; Press 'Save'
    Check 'it saves, with the earlier version readable in history' { (Text $plain) -like '*saved once' -and (Readable $word).Count -ge 2 }
    Keys '^{END}'; Keys ' not saved'; Start-Sleep 2
    $key = Hash "$data\instance.key"
    $code = Msiexec '/i' $Msi 'update-from-previous'
    Check "it updates while a file is open, no restart needed (exit code $code)" { $code -eq 0 } 1
    Check 'najm.exe is the new one' { $before -ne $newHash } 1
    CheckInstalled $newHash $version
    Check 'settings are kept' { (Hash "$data\instance.key") -eq $key } 1
    [Win]::OpenAs($doc, 'Najm.Markdown')
    Check 'the new version opens the file and can edit it' { (Visible $CT::Text 'Installed copy') -and (Visible $CT::Button 'Edit') } 60
    Shot '0-updated-from-previous'
    [Win]::OpenAs($plain, 'Najm.Markdown')
    Press 'Continue with it'
    Check 'unsaved text from the published version is back' { Find $CT::Text 'saved once not saved' }
    Keys '^s'; Press 'Save'
    Check 'and saved' { (Text $plain) -like '*saved once not saved' }
    Press "Lock$([char]0x2026)"
    Focus 'Password'; Keys 'made-up sentence for tests'; Focus 'The same password again'; Keys 'made-up sentence for tests{ENTER}'
    Check 'the file can be locked' { (Test-Path -LiteralPath "$plain.enc") -and -not (Test-Path -LiteralPath $plain) }
    Check 'the window shows it' { Visible $CT::Button 'Lock now' } # the buttons move then: a click before that misses
    Press 'History'
    Check 'the versions made before the update are still in its history' { Visible $CT::Button 'Go back to this version' }
    Shot '0-history-from-before-the-update'
    Keys '{ESC}'
    StopNajm; Start-Sleep 2
    Check 'and nothing the published version kept is readable any more' { $script:left = Readable $word; -not $left } 5
    if ($left) { $left | ForEach-Object { $results.Add("      readable: $_") } }
    [Win]::OpenAs("$plain.enc", 'Najm.Markdown')
    Check 'Open with opens a locked file' { Visible $CT::Text 'This file is locked' } 60
    StopNajm
    $code = Msiexec '/x' $Msi 'uninstall-after-previous'
    Check "uninstall works (exit code $code)" { $code -eq 0 } 1
    CheckRemoved

    Section 'Silent install over a registered portable copy'
    Register | Out-Null
    Check 'the script registered the portable copy' { (Value "$hkcu\Najm.Markdown\shell\open\command") -like "*$portableExe*" } 1
    $code = Msiexec '/i' $Old 'install-old'
    Check "silent install works (exit code $code)" { $code -eq 0 } 1
    $oldHash = Hash $exe
    Check 'the older MSI holds a different najm.exe' { $oldHash -ne $newHash } 1
    CheckInstalled $oldHash '0.0.1'
    Check 'the portable copy''s entries are gone' {
        -not (Test-Path "$hkcu\Najm.Markdown") -and -not (Test-Path "$hkcu\Applications\najm.exe") -and -not (HasValue "$hkcu\.md\OpenWithProgids" 'Najm.Markdown') } 1
    $names = OpenWithList '.md'; $results.Add("      Open with for .md: $($names -join ' | ')")
    Check 'Windows lists Najm once under Open with for .md' { @($names | Where-Object { $_ -eq 'Najm' }).Count -eq 1 } 1
    Check 'and once for .enc, the end of a locked file''s name' { @(OpenWithList '.enc' | Where-Object { $_ -eq 'Najm' }).Count -eq 1 } 1
    Check 'and once for .markdown' { @(OpenWithList '.markdown' | Where-Object { $_ -eq 'Najm' }).Count -eq 1 } 1
    [Win]::OpenAs($doc, 'Najm.Markdown')
    Check 'Open with shows the document' { Visible $CT::Text 'Installed copy' } 60
    Check 'it is the installed copy that runs' { RunningFrom $exe } 1
    Shot '1-opened-by-installed-copy'

    Section 'Update while Najm is open'
    $key = Hash "$data\instance.key"
    # Text that was typed but not saved must survive the update closing Najm.
    [Windows.Forms.SendKeys]::SendWait('^e')
    Check 'the editor opens' { Visible $CT::Edit 'Editor' } 15
    Start-Sleep 1
    [Windows.Forms.SendKeys]::SendWait('^{END}typed before the update')
    Check 'the text is typed, not saved' { (Visible $CT::Text 'typed before the update') -and (Hash $doc) -eq $docHash } 10
    Start-Sleep 2
    $code = Msiexec '/i' $Msi 'update'
    Check "silent update works, no restart needed (exit code $code)" { $code -eq 0 } 1
    CheckInstalled $newHash $version
    Check 'Najm was closed for the update' { (Najm).Count -eq 0 } 5
    Check 'settings are kept' { (Hash "$data\instance.key") -eq $key } 1
    Check 'the update did not touch the Markdown file' { (Hash $doc) -eq $docHash } 1
    Start-Process $link
    Check 'the Start menu opens the new version, which offers the unsaved text' { (Visible $CT::Button 'Continue with it') -and (RunningFrom $exe) } 60
    Shot '2-unsaved-text-after-update'
    Click (Find $CT::Button 'Continue with it')
    Check 'the text typed before the update is back' { Visible $CT::Text 'typed before the update' }
    Click (Find $CT::Button 'Discard')
    Check 'discard asks first' { Visible $CT::Text 'Discard your unsaved text?' }
    Click (Find $CT::Button 'Discard'); Start-Sleep 1
    [Win]::OpenAs($doc, 'Najm.Markdown')
    Check 'Open with uses that window' { (Visible $CT::Text 'Installed copy') -and (Najm).Count -eq 1 }
    Shot '2-after-update'
    StopNajm

    Section 'Things that must not change it'
    $said = Register
    Check 'the script says Najm is installed and changes nothing' { $said -match 'already installed' -and -not (Test-Path "$hkcu\Najm.Markdown") } 1
    $code = Msiexec '/i' $Old 'downgrade'
    Check "an older MSI is refused (exit code $code)" { $code -eq 1603 } 1
    CheckInstalled $newHash $version

    Section 'A PC without the WebView2 Runtime'
    $wv = 'HKLM:\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\ClientState\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}'
    $had = Value $wv 'EBWebView'
    Check 'this machine has WebView2 to hide' { $had } 1
    Remove-ItemProperty -LiteralPath $wv -Name 'EBWebView'
    try {
        Start-Process $exe "`"$doc`""
        $box = { [Windows.Automation.AutomationElement]::RootElement.FindFirst([Windows.Automation.TreeScope]::Children, (New-Object Windows.Automation.AndCondition(
            (New-Object Windows.Automation.PropertyCondition($AE::ClassNameProperty, '#32770')),
            (New-Object Windows.Automation.PropertyCondition($AE::ProcessIdProperty, (Najm)[0].Id))))) }
        Check 'Najm says what is missing' {
            $b = & $box; $b -and ($b.FindAll($all, [Windows.Automation.Condition]::TrueCondition) | Where-Object { $_.Current.Name -like '*WebView2 Runtime*' }) }
        Shot '3-without-webview2'
        Najm | Stop-Process -Force
    } finally { Set-ItemProperty -LiteralPath $wv -Name 'EBWebView' -Value $had }

    Section 'Silent uninstall'
    $code = Msiexec '/x' $Msi 'uninstall'
    Check "silent uninstall works (exit code $code)" { $code -eq 0 } 1
    CheckRemoved

    Section 'As SYSTEM with no user, like a Group Policy push'
    Register | Out-Null
    $code = MsiexecAsSystem '/i' $Msi 'install-as-system'
    Check "install as SYSTEM works (exit code $code)" { $code -eq 0 } 1
    CheckInstalled $newHash $version
    $results.Add("      before the installed Najm ran, this user's entry was: $(Value "$hkcu\Najm.Markdown\shell\open\command")")
    # The worst case: the portable copy it points to was already deleted.
    Remove-Item -LiteralPath $portableExe
    Start-Process $link
    Check 'the installed Najm starts from the Start menu' { (Visible $CT::Text 'Drop a Markdown file here') -and (RunningFrom $exe) } 60
    Check 'it removed the portable copy''s entries' { -not (Test-Path "$hkcu\Najm.Markdown") -and -not (Test-Path "$hkcu\Applications\najm.exe") } 5
    Check 'and noted that in its log' { Log | Where-Object { $_.event -eq 'open_with_cleanup' } } 5
    StopNajm
    [Win]::OpenAs($doc, 'Najm.Markdown')
    Check 'Open with works again, with the installed copy' { (Visible $CT::Text 'Installed copy') -and (RunningFrom $exe) } 60
    StopNajm
    $code = MsiexecAsSystem '/x' $Msi 'uninstall-as-system'
    Check "uninstall as SYSTEM works (exit code $code)" { $code -eq 0 } 1
    CheckRemoved

    Section 'Clicking through the installer'
    $p = Start-Process msiexec.exe -PassThru -ArgumentList "/i `"$Msi`" /l*v `"$(LogFile 'window')`""
    # Windows Installer's own dialogs: every enabled button in msiexec's windows.
    function Buttons {
        $top = [Windows.Automation.AutomationElement]::RootElement.FindAll([Windows.Automation.TreeScope]::Children, (New-Object Windows.Automation.PropertyCondition($AE::ProcessIdProperty, $p.Id)))
        foreach ($w in $top) { foreach ($e in $w.FindAll($all, [Windows.Automation.Condition]::TrueCondition)) { if ($e.Current.ClassName -eq 'Button' -and $e.Current.IsEnabled) { $e } } }
    }
    function Button([string]$name) { Buttons | Where-Object { $_.Current.Name.Replace('&', '') -eq $name } | Select-Object -First 1 }
    $shot = 4
    foreach ($b in 'Next', 'Install', 'Finish') {
        Check "installer window: $b" { Button $b } 45
        if (-not (Button $b)) { throw "no $b button; buttons there: $(@(Buttons | ForEach-Object { $_.Current.Name }) -join ' | ')" }
        Shot "$shot-installer-$($b.ToLower())"; $shot++
        Click (Button $b); Start-Sleep -Milliseconds 800
    }
    Check 'installer window: finished' { $p.WaitForExit(20000) -and $p.ExitCode -eq 0 } 1
    CheckInstalled $newHash $version
    # What "Uninstall" in Settings > Apps runs.
    $product = @(Installed)[0].PSChildName
    $code = Msiexec '/x' $product 'uninstall-from-settings'
    Check "uninstall by product code works (exit code $code)" { $code -eq 0 } 1
    CheckRemoved
} catch {
    $failed++; $results.Add("FAIL  the check itself stopped: $($_.Exception.Message) at line $($_.InvocationInfo.ScriptLineNumber)")
    Shot '9-stopped-here'
} finally {
    Copy-Item "$data\logs\*.jsonl" $Out -ErrorAction SilentlyContinue
    $results.Add($(if ($failed) { "$failed check(s) failed" } else { 'All checks passed' }))
    [IO.File]::WriteAllLines((Join-Path $Out 'results.txt'), $results)
    Najm | Stop-Process -Force -ErrorAction SilentlyContinue
}
Get-Content (Join-Path $Out 'results.txt')
if ($failed) { exit 1 }
