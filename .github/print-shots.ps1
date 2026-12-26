Add-Type -AssemblyName System.Drawing
$enc = [Drawing.Imaging.ImageCodecInfo]::GetImageEncoders() | Where-Object MimeType -eq 'image/jpeg'
$ep = New-Object Drawing.Imaging.EncoderParameters 1; $ep.Param[0] = New-Object Drawing.Imaging.EncoderParameter ([Drawing.Imaging.Encoder]::Quality, 45L)
foreach ($f in Get-ChildItem $args[0] -Filter *.png) {
  $i = [Drawing.Image]::FromFile($f.FullName); $m = New-Object IO.MemoryStream; $i.Save($m, $enc, $ep)
  $b = [Convert]::ToBase64String($m.ToArray()); "SHOT-BEGIN $($f.BaseName)"
  for ($k = 0; $k -lt $b.Length; $k += 4000) { 'SHOT ' + $b.Substring($k, [Math]::Min(4000, $b.Length - $k)) }; 'SHOT-END'
}
