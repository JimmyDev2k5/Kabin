$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Add-Type 'using System.Runtime.InteropServices; public class SnipDpi { [DllImport("user32.dll")] public static extern System.IntPtr SetThreadDpiAwarenessContext(System.IntPtr value); }'
[void][SnipDpi]::SetThreadDpiAwarenessContext([IntPtr](-4))
$bounds = [Windows.Forms.SystemInformation]::VirtualScreen
$form = New-Object Windows.Forms.Form
$form.FormBorderStyle = 'None'
$form.StartPosition = 'Manual'
$form.Bounds = $bounds
$form.TopMost = $true
$form.ShowInTaskbar = $false
$form.Cursor = [Windows.Forms.Cursors]::Cross
$form.BackColor = [Drawing.Color]::Black
$form.Opacity = 0.25
$form.Add_Shown({ $form.Activate() })
$form.Add_KeyDown({ if ($_.KeyCode -eq 'Escape') { $form.Close() } })
$form.Add_MouseDown({
    if ($_.Button -ne 'Left') { $form.Close(); return }
    $script:start = $_.Location
    $form.Capture = $true
})
function Update-Region($point) {
    $script:region = [Drawing.Rectangle]::FromLTRB(
        [Math]::Min($start.X,$point.X), [Math]::Min($start.Y,$point.Y),
        [Math]::Max($start.X,$point.X), [Math]::Max($start.Y,$point.Y))
}
$form.Add_MouseMove({
    if ($null -ne $start) {
        Update-Region $_.Location
        $form.Invalidate()
    }
})
$form.Add_Paint({
    if ($null -ne $region) { $_.Graphics.FillRectangle([Drawing.Brushes]::White,$region) }
})
$form.Add_MouseUp({
    if ($null -ne $start) {
        Update-Region $_.Location
        $form.DialogResult = 'OK'
    }
})
$result = $form.ShowDialog()
$form.Dispose()
if ($result -eq 'OK' -and $region.Width -gt 0 -and $region.Height -gt 0) {
    Start-Sleep -Milliseconds 120
    $bitmap = [Drawing.Bitmap]::new($region.Width,$region.Height)
    $graphics = [Drawing.Graphics]::FromImage($bitmap)
    $graphics.CopyFromScreen(($bounds.X+$region.X),($bounds.Y+$region.Y),0,0,$region.Size)
    $bitmap.Save($env:KABIN_SELECTION,[Drawing.Imaging.ImageFormat]::Png)
    $graphics.Dispose()
    $bitmap.Dispose()
}
