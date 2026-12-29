# Builds the Microsoft Store package around a najm.exe that is already built.
#   pwsh store/build.ps1 -App <folder of the unpacked zip> [-Out dist-store]
# Writes two packages with the same files inside:
#   najm-X.Y.Z-store.msix  to upload in Partner Center. Not signed: Microsoft
#                          signs it. Windows refuses to install it before that.
#   najm-X.Y.Z-test.msix   to try on one PC with Windows 11, under a name of its
#                          own: Add-AppxPackage <file> -AllowUnsigned, as admin.
# Needs the Windows SDK (makeappx, makepri). Windows only.

param(
    [Parameter(Mandatory)] [string] $App,
    [string] $Out = 'dist-store'
)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing

$repo = Split-Path -Parent $PSScriptRoot
$App = (Resolve-Path -LiteralPath $App).Path
$line = Select-String -Path (Join-Path $repo 'internal\viewer\viewer.go') -Pattern '^const Version = "([0-9]+\.[0-9]+\.[0-9]+)"'
if (-not $line) { throw 'No version in internal/viewer/viewer.go.' }
$version = $line.Matches[0].Groups[1].Value
New-Item -ItemType Directory -Force $Out | Out-Null
$Out = (Resolve-Path -LiteralPath $Out).Path

# The newest SDK on this PC.
$sdk = Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\10.*\x64\makeappx.exe" |
    Sort-Object { [version]$_.Directory.Parent.Name } | Select-Object -Last 1
if (-not $sdk) { throw 'makeappx.exe not found: install the Windows SDK.' }
$makeappx = $sdk.FullName
$makepri = Join-Path $sdk.DirectoryName 'makepri.exe'

# One picture out of an .ico file, exactly as it was drawn for that size.
function FromIco([string]$ico, [int]$size, [string]$to) {
    $b = [IO.File]::ReadAllBytes($ico)
    for ($i = 0; $i -lt [BitConverter]::ToUInt16($b, 4); $i++) {
        $e = 6 + 16 * $i
        if ($b[$e] -ne $size % 256) { continue }
        $length = [BitConverter]::ToInt32($b, $e + 8); $at = [BitConverter]::ToInt32($b, $e + 12)
        [IO.File]::WriteAllBytes($to, $b[$at..($at + $length - 1)])
        return
    }
    throw "$ico has no picture of $size pixels."
}
# The logo in the middle of a clear square.
function Tile([int]$size, [int]$logo, [string]$to) {
    $src = [Drawing.Image]::FromFile((Join-Path $repo 'build\appicon.png'))
    $bmp = New-Object Drawing.Bitmap $size, $size
    $g = [Drawing.Graphics]::FromImage($bmp)
    $g.InterpolationMode = 'HighQualityBicubic'; $g.PixelOffsetMode = 'HighQuality'
    $at = [int](($size - $logo) / 2)
    $g.DrawImage($src, $at, $at, $logo, $logo)
    $bmp.Save($to, [Drawing.Imaging.ImageFormat]::Png)
    $g.Dispose(); $bmp.Dispose(); $src.Dispose()
}

function Pack([string]$file, [hashtable]$words) {
    $dir = Join-Path ([IO.Path]::GetTempPath()) "najm-store-$([Guid]::NewGuid().ToString('N'))"
    $assets = Join-Path $dir 'Assets'
    New-Item -ItemType Directory $assets | Out-Null
    Copy-Item (Join-Path $App 'najm.exe'), (Join-Path $App 'LICENSES.txt') $dir

    $app_ico = Join-Path $repo 'build\windows\icon.ico'; $file_ico = Join-Path $repo 'build\windows\file.ico'
    foreach ($s in 100, 200) {
        $f = $s / 100
        Tile (150 * $f) (96 * $f) (Join-Path $assets "Square150x150Logo.scale-$s.png")
        Tile (50 * $f) (50 * $f) (Join-Path $assets "StoreLogo.scale-$s.png")
        Tile (44 * $f) (44 * $f) (Join-Path $assets "Square44x44Logo.scale-$s.png")
    }
    foreach ($s in 16, 20, 24, 32, 40, 48, 64, 256) {
        foreach ($form in '', '_altform-unplated', '_altform-lightunplated') { FromIco $app_ico $s (Join-Path $assets "Square44x44Logo.targetsize-$s$form.png") }
        FromIco $file_ico $s (Join-Path $assets "MarkdownFile.targetsize-$s.png")
    }

    $xml = [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'AppxManifest.xml'))
    foreach ($k in $words.Keys) { $xml = $xml.Replace("@$k@", [Security.SecurityElement]::Escape($words[$k])) }
    if ($xml -match '@[A-Za-z]+@') { throw "The manifest still has $($Matches[0])." }
    [IO.File]::WriteAllText((Join-Path $dir 'AppxManifest.xml'), $xml)

    # The index that lets Windows pick the picture for a size. One file for
    # all of them: the usual settings would split it up for a bundle.
    $config = "$dir.priconfig.xml"
    & $makepri createconfig /cf $config /dq en-US /pv 10.0.0 /o | Out-Null
    if ($LASTEXITCODE) { throw 'makepri createconfig failed.' }
    $c = [xml][IO.File]::ReadAllText($config)
    $c.resources.RemoveChild($c.resources.packaging) | Out-Null
    $c.Save($config)
    & $makepri new /pr $dir /cf $config /mn (Join-Path $dir 'AppxManifest.xml') /of (Join-Path $dir 'resources.pri') /o | Out-Null
    if ($LASTEXITCODE) { throw 'makepri new failed.' }

    $to = Join-Path $Out $file
    & $makeappx pack /d $dir /p $to /o
    if ($LASTEXITCODE) { throw 'makeappx refused the package.' }
    Remove-Item -LiteralPath $dir -Recurse; Remove-Item -LiteralPath $config
    Write-Host "Built $to ($((Get-FileHash -Algorithm SHA256 -LiteralPath $to).Hash.ToLower()))"
}

# Name and publisher are what Partner Center shows under Product identity.
# They are public: every installed app shows them.
Pack "najm-$version-store.msix" @{
    Name = 'AhmedKhaledElbedfy.Najm'; Publisher = 'CN=C214AAAE-32FC-4777-9ECA-F00C89B37E6B'; PublisherName = 'Ahmed Khaled Elbedfy'
    DisplayName = 'Najm Markdown'; StartName = 'Najm'; Version = $version
}
# The number in this publisher is Windows' mark for "not signed on purpose".
Pack "najm-$version-test.msix" @{
    Name = 'Najm.StoreTest'; Publisher = 'CN=Najm Store test, OID.2.25.311729368913984317654407730594956997722=1'; PublisherName = 'Najm Store test'
    DisplayName = 'Najm (Store test)'; StartName = 'Najm (Store test)'; Version = $version
}
