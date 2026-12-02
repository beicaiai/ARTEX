<#
  ARTEX 一键部署脚本（换设备时跑这个）
  =====================================================================
  作用：把本包部署成与源机完全一致的状态。
    1. 复制整套环境到目标目录（默认 %USERPROFILE%\ARTEX）
    2. 就地修正 bin\config.json（skill_dir 指向新机器实际路径）
    3. 数据库：包内带 pgdata 就直接复用（状态一致）；没有就 initdb 初始化
    4. 生成桌面「ARTEX.exe」一键启动（真 exe 副本，非快捷方式，无小箭头）
    5. 自检：端口、/api/health、内置拦截规则应为 0
  用法：
    powershell -NoProfile -ExecutionPolicy Bypass -File deploy.ps1
    powershell -NoProfile -ExecutionPolicy Bypass -File deploy.ps1 -Target D:\ARTEX
    powershell -NoProfile -ExecutionPolicy Bypass -File deploy.ps1 -NoDesktop
    powershell -NoProfile -ExecutionPolicy Bypass -File deploy.ps1 -KeepRunning
  退出码：0=成功；1=包结构不对；2=数据库问题；3=后端起不来
#>
[CmdletBinding()]
param(
    [string]$Target = (Join-Path $env:USERPROFILE 'ARTEX'),
    [switch]$NoDesktop,
    [switch]$KeepRunning
)
$ErrorActionPreference = 'Stop'
try { [Console]::OutputEncoding = [Text.Encoding]::UTF8 } catch {}

function Say($m, $c='Gray'){ Write-Host $m -ForegroundColor $c }
function Ok($m){ Say ('  [OK] ' + $m) 'Green' }
function Step($m){ Say ('  >>   ' + $m) 'Cyan' }
function Bad($m){ Say ('  [X]  ' + $m) 'Red' }

# psql 包装：PS 5.1 在 Stop 偏好下会把原生命令的 stderr 当致命错误（"角色已存在"这类
# 正常提示也会中断脚本），所以这里临时降级偏好、吞掉 stderr，只取 stdout 与退出码。
function Invoke-Psql([int]$port, [string]$user, [string]$db, [string]$sql, [switch]$TuplesOnly) {
    $old = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        $args = @('-h','127.0.0.1','-p',"$port",'-U',$user,'-d',$db)
        if ($TuplesOnly) { $args += '-tAc' } else { $args += '-c' }
        $args += $sql
        $out = & $script:psqlExe @args 2>$null
        return (($out | Out-String).Trim())
    } finally {
        $ErrorActionPreference = $old
        $global:LASTEXITCODE = 0
    }
}

# 包目录：默认取脚本所在目录
$Package = Split-Path -Parent $MyInvocation.MyCommand.Path
$srcRoot = Join-Path $Package 'ARTEX'
if (-not (Test-Path (Join-Path $srcRoot 'bin\artex.exe'))) {
    if (Test-Path (Join-Path $Package 'bin\artex.exe')) { $srcRoot = $Package }
    else { Bad ("包里找不到 bin\artex.exe：" + $Package); exit 1 }
}

Say ''
Say '  ============================================================' 'DarkCyan'
Say '      ARTEX  ·  一键部署' 'White'
Say '  ============================================================' 'DarkCyan'
Say ''
Step ('源包     : ' + $srcRoot)
Step ('目标     : ' + $Target)
Say ''

function Test-Port([int]$p){
    $c = New-Object Net.Sockets.TcpClient
    try { $c.Connect('127.0.0.1', $p); return $true } catch { return $false } finally { try { $c.Dispose() } catch {} }
}

# ------------------------------------------------------------------ 1) 复制
$srcFull = (Resolve-Path $srcRoot).Path
$tgtFull = if (Test-Path $Target) { (Resolve-Path $Target).Path } else { $Target }
if ($srcFull -ne $tgtFull) {
    Step '复制文件（robocopy /MIR，已存在则覆盖更新）'
    New-Item -ItemType Directory -Force -Path $Target | Out-Null
    $old = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
    & robocopy $srcFull $Target /MIR /NFL /NDL /NJH /NJS /NP /R:1 /W:1 /XD gocache logs | Out-Null
    $rc = $LASTEXITCODE; $ErrorActionPreference = $old
    $global:LASTEXITCODE = 0
    if ($rc -ge 8) { Bad ('robocopy 失败，退出码 ' + $rc); exit 1 }
    Ok '文件就位'
} else {
    Say '  源与目标同目录，跳过复制' 'DarkGray'
}

# ------------------------------------------------------------------ 2) config.json
Step '修正 bin\config.json'
$cfg   = Join-Path $Target 'bin\config.json'
$cfgEx = Join-Path $Target 'bin\config.example.json'
if (-not (Test-Path $cfg)) { Copy-Item $cfgEx $cfg }
$j = Get-Content $cfg -Raw -Encoding UTF8 | ConvertFrom-Json
if (-not $j.database) {
    $j | Add-Member -Force database ([pscustomobject]@{
        host = '127.0.0.1'; port = 5433; user = 'artex'
        password = 'artex_local_2026'; dbname = 'artex'; sslmode = 'disable'
    })
}
$j.database.host = '127.0.0.1'
if (-not $j.database.port)     { $j.database.port = 5433 }
if (-not $j.database.user)     { $j.database.user = 'artex' }
if (-not $j.database.password) { $j.database.password = 'artex_local_2026' }
if (-not $j.database.dbname)   { $j.database.dbname = 'artex' }
$j | Add-Member -Force skill_dir (Join-Path $Target 'skills')
[IO.File]::WriteAllText($cfg, ($j | ConvertTo-Json -Depth 6), (New-Object Text.UTF8Encoding($false)))
Ok ('skill_dir = ' + $j.skill_dir)

# ------------------------------------------------------------------ 3) PostgreSQL
$PgBin  = Join-Path $Target 'pgsql\pgsql\bin'
$PgData = Join-Path $Target 'pgdata'
$Logs   = Join-Path $Target 'logs'
New-Item -ItemType Directory -Force -Path $Logs | Out-Null

if (-not (Test-Path (Join-Path $PgBin 'postgres.exe'))) {
    Bad '包内缺 pgsql\pgsql\bin\postgres.exe —— 请用完整包（含 pgsql）重新部署'; exit 2
}

if (Test-Path (Join-Path $PgData 'PG_VERSION')) {
    Ok ('沿用包内数据库集群: ' + $PgData)
} else {
    Step 'initdb 初始化数据库集群'
    New-Item -ItemType Directory -Force -Path $PgData | Out-Null
    $old = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
    & (Join-Path $PgBin 'initdb.exe') -D $PgData -U postgres --auth=trust -E UTF8 --locale=C |
        Out-File -FilePath (Join-Path $Logs 'initdb.log') -Encoding UTF8
    $ErrorActionPreference = $old
    $global:LASTEXITCODE = 0
    if (-not (Test-Path (Join-Path $PgData 'PG_VERSION'))) { Bad 'initdb 失败，见 logs\initdb.log'; exit 2 }
    Ok '集群已初始化'
}

# ------------------------------------------------------------------ 4) 起库 + 建角色/库
Step '启动 PostgreSQL(5433) 并自愈角色/库'

if (-not (Test-Port 5433)) {
    # 陈旧 postmaster.pid 自愈：文件在、进程却不在 → 清掉再起
    $pidFile = Join-Path $PgData 'postmaster.pid'
    if ((Test-Path $pidFile) -and (-not (Get-Process postgres -ErrorAction SilentlyContinue))) {
        Remove-Item $pidFile -Force -ErrorAction SilentlyContinue
    }
    $pgArgs = '-D "{0}" -o "-p 5433 -c listen_addresses=127.0.0.1" -l "{1}" start' -f $PgData, (Join-Path $Logs 'postgres.log')
    Start-Process -FilePath (Join-Path $PgBin 'pg_ctl.exe') -ArgumentList $pgArgs -WindowStyle Hidden | Out-Null
    $dl = (Get-Date).AddSeconds(60)
    while ((Get-Date) -lt $dl -and -not (Test-Port 5433)) { Start-Sleep -Milliseconds 500 }
}
if (-not (Test-Port 5433)) { Bad '数据库起不来，见 logs\postgres.log'; exit 2 }
Ok 'PostgreSQL 5433 就绪'

$script:psqlExe = Join-Path $PgBin 'psql.exe'
$env:PGCLIENTENCODING = 'UTF8'
if ($env:PGDATA) { Remove-Item Env:PGDATA }

# 先查后建：存在即跳过（避免 "already exists" 噪声，也让脚本可重复执行）
$role = Invoke-Psql 5433 'postgres' 'postgres' "SELECT 1 FROM pg_roles WHERE rolname='artex'" -TuplesOnly
if ($role -ne '1') {
    Invoke-Psql 5433 'postgres' 'postgres' "CREATE ROLE artex LOGIN PASSWORD 'artex_local_2026'" | Out-Null
    Ok '角色 artex 已创建'
} else { Ok '角色 artex 已存在' }

$db = Invoke-Psql 5433 'postgres' 'postgres' "SELECT 1 FROM pg_database WHERE datname='artex'" -TuplesOnly
if ($db -ne '1') {
    Invoke-Psql 5433 'postgres' 'postgres' "CREATE DATABASE artex OWNER artex ENCODING 'UTF8'" | Out-Null
    Ok '库 artex 已创建'
} else { Ok '库 artex 已存在' }

# ------------------------------------------------------------------ 5) 桌面一键启动
if (-not $NoDesktop) {
    Step '生成桌面 ARTEX.exe'
    $desk = [Environment]::GetFolderPath('Desktop')
    $exe  = Join-Path $Target 'ARTEX.exe'
    if (Test-Path $exe) {
        Copy-Item $exe (Join-Path $desk 'ARTEX.exe') -Force
        Ok ('桌面已放置 ' + (Join-Path $desk 'ARTEX.exe'))
    } else { Bad '缺 ARTEX.exe（启动器），跳过桌面' }
}

# ------------------------------------------------------------------ 6) 自检
Step '拉起后端自检 /api/health'
$bin = Join-Path $Target 'bin'
if (-not (Test-Port 8787)) {
    Start-Process -FilePath (Join-Path $bin 'artex.exe') -WorkingDirectory $bin -WindowStyle Hidden `
        -RedirectStandardOutput (Join-Path $Logs 'artex.out.log') `
        -RedirectStandardError  (Join-Path $Logs 'artex.err.log') | Out-Null
}
$health = ''
$dl = (Get-Date).AddSeconds(90)
while ((Get-Date) -lt $dl) {
    try {
        $r = Invoke-WebRequest -Uri 'http://127.0.0.1:8787/api/health' -UseBasicParsing -TimeoutSec 5
        if ($r.Content -match '"service"\s*:\s*"artex"') { $health = 'ok'; break }
    } catch {}
    Start-Sleep -Milliseconds 500
}
if ($health -ne 'ok') { Bad '后端未就绪，见 logs\artex.err.log'; exit 3 }
Ok '后端 8787 就绪'

$rules  = Invoke-Psql 5433 'artex' 'artex' 'SELECT count(*) FROM intercept_rules' -TuplesOnly
$assets = Invoke-Psql 5433 'artex' 'artex' 'SELECT count(*) FROM asset_intercept_rules' -TuplesOnly
$judge  = Invoke-Psql 5433 'artex' 'artex' "SELECT value FROM settings WHERE key='llm_judge_enabled'" -TuplesOnly
Ok ('工具拦截规则 ' + $rules + ' 条（默认全放行）/ 资产黑名单 ' + $assets + ' 条（防误伤，UI 可停用）/ 模型兜底审批 ' + $judge)

Say ''
Say '  ------------------------------------------------------------' 'DarkGray'
Say '   入口       : http://127.0.0.1:8787' 'Green'
Say ('   录制代理   : http://127.0.0.1:8788')
Say ('   数据库     : PostgreSQL 127.0.0.1:5433 / artex / artex_local_2026')
Say ('   安装目录   : ' + $Target)
Say ('   一键启动   : ' + (Join-Path $Target 'ARTEX.exe'))
Say '  ------------------------------------------------------------' 'DarkGray'
Say ''

if (-not $KeepRunning) {
    Step '停止自检进程（下次由一键启动拉起）'
    Get-Process artex -EA SilentlyContinue | Stop-Process -Force -EA SilentlyContinue
    $old = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
    & (Join-Path $PgBin 'pg_ctl.exe') -D $PgData -m fast stop 2>&1 | Out-Null
    $ErrorActionPreference = $old
    $global:LASTEXITCODE = 0
    Ok '已停止'
}

Say '   以后双击桌面 ARTEX.exe 即可；已在跑就直接用，不重复起。' 'DarkGray'
Say ''
exit 0