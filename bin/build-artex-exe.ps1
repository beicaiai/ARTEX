<#
  ARTEX 单文件启动器 · 构建脚本
  用法： powershell -ExecutionPolicy Bypass -File C:\Users\BeiCai\ARTEX\bin\build-artex-exe.ps1

  做三件事：
    1. 把 bin\artex-launch.ps1 以 Base64 内嵌进 launcher\ArtexLauncher.cs（占位符可重复替换）
    2. 用 .NET Framework 的 csc 编译成 ARTEX.exe，并把 bin\icons\artex.ico 打进资源节
    3. 打印产物大小、SHA256、版本信息

  改完 artex-launch.ps1 后重跑本脚本即可，不必手工改 C#。
#>
$ErrorActionPreference = 'Stop'

$bin  = Split-Path -Parent $MyInvocation.MyCommand.Path     # ...\ARTEX\bin
$root = Split-Path -Parent $bin                             # ...\ARTEX
$src  = Join-Path $bin  'launcher'
$cs   = Join-Path $src  'ArtexLauncher.cs'
$ai   = Join-Path $src  'AssemblyInfo.cs'
$ps1  = Join-Path $bin  'artex-launch.ps1'
$ico  = Join-Path $bin  'icons\artex.ico'
$out  = Join-Path $root 'ARTEX.exe'

$csc = 'C:\Windows\Microsoft.NET\Framework64\v4.0.30319\csc.exe'
if (-not (Test-Path -LiteralPath $csc)) {
    $csc = 'C:\Windows\Microsoft.NET\Framework\v4.0.30319\csc.exe'
}
foreach ($f in @($cs, $ai, $ps1, $ico, $csc)) {
    if (-not (Test-Path -LiteralPath $f)) { throw "missing: $f" }
}

$utf8NoBom = New-Object System.Text.UTF8Encoding($false)
$utf8Bom   = New-Object System.Text.UTF8Encoding($true)

$b64 = [Convert]::ToBase64String([IO.File]::ReadAllBytes($ps1))
$text = [IO.File]::ReadAllText($cs, $utf8NoBom)
$text = [regex]::Replace($text, 'private const string EmbeddedPs1B64 = "[^"]*";',
                         'private const string EmbeddedPs1B64 = "@@PS1_B64@@";')
$text = $text.Replace('@@PS1_B64@@', $b64)
[IO.File]::WriteAllText($cs, $text, $utf8Bom)
Write-Output ("embedded ps1: " + [IO.File]::ReadAllBytes($ps1).Length + " bytes -> base64 " + $b64.Length + " chars")

if (Test-Path -LiteralPath $out) { Remove-Item -LiteralPath $out -Force }
& $csc /nologo /target:exe /platform:anycpu /optimize+ /utf8output "/win32icon:$ico" "/out:$out" $cs $ai 2>&1 |
    ForEach-Object { '  csc: ' + $_ }
if (-not (Test-Path -LiteralPath $out)) { throw 'compile failed' }

$fi = Get-Item -LiteralPath $out
$vi = [System.Diagnostics.FileVersionInfo]::GetVersionInfo($out)
Write-Output ('[OK] ' + $fi.FullName + '   ' + [math]::Round($fi.Length / 1KB, 1) + ' KB')
Write-Output ('     SHA256          ' + (Get-FileHash -LiteralPath $out -Algorithm SHA256).Hash)
Write-Output ('     icon            ' + $ico)
Write-Output ('     built           ' + $fi.LastWriteTime)
Write-Output ('     FileDescription ' + $vi.FileDescription)
Write-Output ('     ProductName     ' + $vi.ProductName)