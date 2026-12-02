<#
  ARTEX 一键启动 · 引擎脚本
  =====================================================================
  作用：把 ARTEX 跑起来需要的东西一次性拉齐，然后打开浏览器。
        幂等——已经在跑就直接用，不会重复起。

  它会做这些事：
    1. 定位 ARTEX 根目录（脚本位置 / ARTEX_HOME / 常见路径 / 各固定盘搜索）
    2. 自愈 config.json（丢了就按默认值重建）
    3. 起 PostgreSQL(5433)；发现陈旧的 postmaster.pid 会自动清掉再重试
    4. 自愈数据库角色 artex 与库 artex（缺哪个补哪个）
    5. 起 artex(8787)，等 /api/health 真返回 ok 才继续
    6. 打开 http://127.0.0.1:8787
    7. 打印状态：端口、数据库、LLM 是否配好、管理员密码是否设过

  用法：
    powershell -NoProfile -ExecutionPolicy Bypass -File artex-launch.ps1
    powershell -NoProfile -ExecutionPolicy Bypass -File artex-launch.ps1 -NoBrowser
    powershell -NoProfile -ExecutionPolicy Bypass -File artex-launch.ps1 -Root "D:\ARTEX"

  退出码：0 = 全部就绪；1 = 没找到 ARTEX；2 = 数据库起不来；3 = artex 起不来
#>
[CmdletBinding()]
param(
    [string]$Root       = '',
    [switch]$NoBrowser,
    [switch]$Quiet,
    [int]   $TimeoutSec = 90
)

$ErrorActionPreference = 'Continue'
# 不强行切 UTF-8：本机控制台是 GBK(936)，强切后中文会被逐字节重复显示。
# 让 PowerShell 用与控制台一致的编码输出即可（脚本本身带 BOM，中文解析不受影响）。
$env:PGCLIENTENCODING = 'UTF8'

# ------------------------------------------------------------------ 输出小工具
function Say  ($m, $c = 'Gray')   { if (-not $Quiet) { Write-Host $m -ForegroundColor $c } }
function Step ($m)                { Say ("  >>   " + $m) 'Cyan' }
function Ok   ($m)                { Say ("  [OK] " + $m) 'Green' }
function Warn ($m)                { Say ("  [!]  " + $m) 'Yellow' }
function Bad  ($m)                { Say ("  [X]  " + $m) 'Red' }
function Note ($m)                { Say ("       " + $m) 'DarkGray' }

# ------------------------------------------------------------------ 定位根目录
function Resolve-ArtexRoot([string]$Hint) {
    $cands = New-Object System.Collections.Generic.List[string]
    if ($Hint)               { $cands.Add($Hint) }
    if ($env:ARTEX_HOME)     { $cands.Add($env:ARTEX_HOME) }
    if ($PSScriptRoot)       { $cands.Add((Split-Path -Parent $PSScriptRoot)) }   # <root>\bin\xxx.ps1
    if ($env:USERPROFILE)    { $cands.Add((Join-Path $env:USERPROFILE 'ARTEX')) }
    

    # 各固定盘根下的 ARTEX
    try {
        foreach ($d in [IO.DriveInfo]::GetDrives()) {
            if ($d.DriveType -eq 'Fixed' -and $d.IsReady) { $cands.Add((Join-Path $d.RootDirectory.FullName 'ARTEX')) }
        }
    } catch {}

    foreach ($c in $cands) {
        if ([string]::IsNullOrWhiteSpace($c)) { continue }
        try { $full = [IO.Path]::GetFullPath($c) } catch { continue }
        if (Test-Path -LiteralPath (Join-Path $full 'bin\artex.exe')) { return $full }
    }
    return $null
}

function Test-Port([int]$p) {
    $c = New-Object Net.Sockets.TcpClient
    try { $c.Connect('127.0.0.1', $p); return $true }
    catch { return $false }
    finally { try { $c.Dispose() } catch {} }
}

function Wait-Port([int]$p, [int]$Seconds) {
    $deadline = (Get-Date).AddSeconds($Seconds)
    while ((Get-Date) -lt $deadline) {
        if (Test-Port $p) { return $true }
        Start-Sleep -Milliseconds 500
    }
    return (Test-Port $p)
}

# ------------------------------------------------------------------ 开场
Say ''
Say '  ============================================================' 'DarkCyan'
Say '      ARTEX  ·  AI 自主渗透测试系统  ·  一键启动' 'White'
Say '  ============================================================' 'DarkCyan'
Say ''

$Root = Resolve-ArtexRoot -Hint $Root
if (-not $Root) {
    Bad '没找到 ARTEX 安装目录（缺 bin\artex.exe）。'
    Note '把脚本放进 ARTEX 目录里、或设环境变量 ARTEX_HOME、或用 -Root 指定，都能解决。'
    Say ''
    if (-not $Quiet) { Read-Host '  按回车退出' | Out-Null }
    exit 1
}

$Bin     = Join-Path $Root 'bin'
$Exe     = Join-Path $Bin  'artex.exe'
$Cfg     = Join-Path $Bin  'config.json'
$CfgEx   = Join-Path $Bin  'config.example.json'
$PGBin   = Join-Path $Root 'pgsql\pgsql\bin'
$PGData  = Join-Path $Root 'pgdata'
$Logs    = Join-Path $Root 'logs'
$PgCtl   = Join-Path $PGBin 'pg_ctl.exe'
$Psql    = Join-Path $PGBin 'psql.exe'
$PgReady = Join-Path $PGBin 'pg_isready.exe'

New-Item -ItemType Directory -Force -Path $Logs | Out-Null
$LaunchLog = Join-Path $Logs 'artex-launch.log'
function LogLine([string]$m) {
    try { ("{0}  {1}" -f (Get-Date -Format 'yyyy-MM-dd HH:mm:ss'), $m) | Add-Content -LiteralPath $LaunchLog -Encoding UTF8 } catch {}
}

Note ("安装目录 : " + $Root)
LogLine ('launch: root=' + $Root)
Say ''

# ------------------------------------------------------------------ 读配置
$dbHost = '127.0.0.1'; $dbPort = 5433; $dbUser = 'artex'
$dbPass = 'artex_local_2026'; $dbName = 'artex'
$CfgOk  = $false
if (Test-Path -LiteralPath $Cfg) {
    try {
        $j = Get-Content -LiteralPath $Cfg -Raw -Encoding UTF8 | ConvertFrom-Json
        if ($j.database) {
            if ($j.database.host)   { $dbHost = [string]$j.database.host }
            if ($j.database.port)   { $dbPort = [int]$j.database.port }
            if ($j.database.user)   { $dbUser = [string]$j.database.user }
            if ($j.database.password) { $dbPass = [string]$j.database.password }
            if ($j.database.dbname) { $dbName = [string]$j.database.dbname }
        }
        $CfgOk = $true
    } catch { Warn 'config.json 解析失败，将按默认值重建' }
}

if (-not $CfgOk) {
    Step '自愈 config.json'
    $obj = [ordered]@{
        database  = [ordered]@{ host = $dbHost; port = $dbPort; user = $dbUser; password = $dbPass; dbname = $dbName; sslmode = 'disable' }
        skill_dir = (Join-Path $Root 'skills')
    }
    [IO.File]::WriteAllText($Cfg, ($obj | ConvertTo-Json -Depth 5), (New-Object Text.UTF8Encoding($false)))
    Ok ('已重建 ' + $Cfg)
    LogLine 'config.json regenerated'
}

# ------------------------------------------------------------------ skill_dir 归一化（换机部署关键）
# 不管 config.json 里写的是哪台机器的旧路径，每次启动都把它校正为当前安装目录下的 skills。
if (-not $CfgOk) { $j = Get-Content -LiteralPath $Cfg -Raw -Encoding UTF8 | ConvertFrom-Json }
try {
    $wantSkill = (Join-Path $Root 'skills')
    $cur = [string]$j.skill_dir
    if ($j -and $cur -ne $wantSkill) {
        $j | Add-Member -Force skill_dir $wantSkill
        [IO.File]::WriteAllText($Cfg, ($j | ConvertTo-Json -Depth 5), (New-Object Text.UTF8Encoding($false)))
        Note ('skill_dir 已校正: ' + $wantSkill)
        LogLine ('skill_dir normalized -> ' + $wantSkill)
    }
} catch { }

$Port      = 8787
$ProxyPort = 8788
$PGPort    = $dbPort

# ------------------------------------------------------------------ 1) PostgreSQL
Step ('PostgreSQL (端口 ' + $PGPort + ')')

function Start-Pg {
    if (-not (Test-Path -LiteralPath $PgCtl)) { Bad ('找不到 pg_ctl.exe : ' + $PgCtl); return $false }
    $pgArgs = '-D "{0}" -o "-p {1} -c listen_addresses=127.0.0.1" -l "{2}" start' -f $PGData, $PGPort, (Join-Path $Logs 'postgres.log')
    try { Start-Process -FilePath $PgCtl -ArgumentList $pgArgs -WindowStyle Hidden | Out-Null }
    catch { Warn ('pg_ctl 启动失败: ' + $_.Exception.Message); return $false }
    return (Wait-Port $PGPort $TimeoutSec)
}

if (Test-Port $PGPort) {
    Ok '数据库已在运行'
} else {
    Note '数据库没在听，正在拉起…'
    $up = Start-Pg

    # 陈旧 postmaster.pid 自愈：文件在、进程却不在 → 清掉重试一次
    if (-not $up) {
        $pidFile  = Join-Path $PGData 'postmaster.pid'
        $pgProcs  = Get-Process postgres -ErrorAction SilentlyContinue
        if ((Test-Path -LiteralPath $pidFile) -and (-not $pgProcs)) {
            Warn '发现陈旧的 postmaster.pid（没有 postgres 进程），清掉后重试'
            Remove-Item -LiteralPath $pidFile -Force -ErrorAction SilentlyContinue
            LogLine 'removed stale postmaster.pid'
            $up = Start-Pg
        }
    }

    if ($up) {
        Ok '数据库已启动'
    } else {
        Bad '数据库起不来'
        $pgLog = Join-Path $Logs 'postgres.log'
        if (Test-Path -LiteralPath $pgLog) {
            Say '  ---- postgres.log 末尾 15 行 ----' 'DarkYellow'
            Get-Content -LiteralPath $pgLog -Tail 15 -ErrorAction SilentlyContinue | ForEach-Object { Say ('  ' + $_) 'DarkYellow' }
            Say '  --------------------------------' 'DarkYellow'
        }
        LogLine 'postgres failed to start'
        Say ''
        if (-not $Quiet) { Read-Host '  按回车退出' | Out-Null }
        exit 2
    }
}

# ------------------------------------------------------------------ 2) 数据库角色 / 库 自愈
if (Test-Path -LiteralPath $Psql) {
    try {
        $roleExists = (& $Psql -h 127.0.0.1 -p $PGPort -U postgres -d postgres -tAc "SELECT 1 FROM pg_roles WHERE rolname='$dbUser'" 2>$null | Out-String).Trim()
        if ($roleExists -ne '1') {
            Step ("自愈数据库角色 " + $dbUser)
            & $Psql -h 127.0.0.1 -p $PGPort -U postgres -d postgres -c "CREATE ROLE $dbUser LOGIN PASSWORD '$dbPass'" 2>&1 | Out-Null
            Ok ('角色 ' + $dbUser + ' 已创建')
            LogLine ('created role ' + $dbUser)
        }
        $dbExists = (& $Psql -h 127.0.0.1 -p $PGPort -U postgres -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='$dbName'" 2>$null | Out-String).Trim()
        if ($dbExists -ne '1') {
            Step ("自愈数据库 " + $dbName)
            & $Psql -h 127.0.0.1 -p $PGPort -U postgres -d postgres -c "CREATE DATABASE $dbName OWNER $dbUser ENCODING 'UTF8'" 2>&1 | Out-Null
            Ok ('库 ' + $dbName + ' 已创建')
            LogLine ('created database ' + $dbName)
        }
    } catch { Warn ('数据库自愈跳过: ' + $_.Exception.Message) }
}

# ------------------------------------------------------------------ 3) artex
Step ('ARTEX 后端 (端口 ' + $Port + ')')

function Test-Health {
    try {
        $r = Invoke-WebRequest -Uri ("http://127.0.0.1:{0}/api/health" -f $Port) -UseBasicParsing -TimeoutSec 5
        return ($r.StatusCode -eq 200 -and $r.Content -match '"service"\s*:\s*"artex"')
    } catch { return $false }
}

$healthOk = $false
if (Test-Port $Port) {
    if (Test-Health) {
        Ok '后端已在运行'
        $healthOk = $true
    } else {
        Warn ('端口 ' + $Port + ' 被别的程序占了，而且不是 ARTEX')
        Note '先关掉占用方，或改 config.json 里的端口，再跑一次。'
    }
} else {
    Note '后端没在听，正在拉起…'
    try {
        Start-Process -FilePath $Exe -WorkingDirectory $Bin -WindowStyle Hidden `
            -RedirectStandardOutput (Join-Path $Logs 'artex.out.log') `
            -RedirectStandardError  (Join-Path $Logs 'artex.err.log') | Out-Null
    } catch {
        Bad ('artex.exe 启动失败: ' + $_.Exception.Message)
    }

    $deadline = (Get-Date).AddSeconds($TimeoutSec)
    while ((Get-Date) -lt $deadline) {
        if (Test-Health) { $healthOk = $true; break }
        Start-Sleep -Milliseconds 500
    }

    if ($healthOk) {
        Ok '后端已启动并就绪'
    } else {
        Bad ('后端在 ' + $TimeoutSec + ' 秒内没就绪')
        $errLog = Join-Path $Logs 'artex.err.log'
        if (Test-Path -LiteralPath $errLog) {
            Say '  ---- artex.err.log 末尾 15 行 ----' 'DarkYellow'
            Get-Content -LiteralPath $errLog -Tail 15 -ErrorAction SilentlyContinue | ForEach-Object { Say ('  ' + $_) 'DarkYellow' }
            Say '  --------------------------------' 'DarkYellow'
        }
        LogLine 'artex failed to become ready'
        Say ''
        if (-not $Quiet) { Read-Host '  按回车退出' | Out-Null }
        exit 3
    }
}

# ------------------------------------------------------------------ 4) 状态汇总
Say ''
Say '  ------------------------------------------------------------' 'DarkGray'

# 数据库连接 / 表数量
$tblCount = ''
try {
    if (Test-Path -LiteralPath $Psql) {
        $tblCount = (& $Psql -h 127.0.0.1 -p $PGPort -U $dbUser -d $dbName -tAc "SELECT count(*) FROM information_schema.tables WHERE table_schema='public'" 2>$null | Out-String).Trim()
    }
} catch {}

# LLM 是否配置
$llmCount = ''
try {
    if (Test-Path -LiteralPath $Psql) {
        $llmCount = (& $Psql -h 127.0.0.1 -p $PGPort -U $dbUser -d $dbName -tAc "SELECT count(*) FROM llm_profiles" 2>$null | Out-String).Trim()
    }
} catch {}

# 管理员密码是否已设
$authSet = ''
try {
    if (Test-Path -LiteralPath $Psql) {
        $authSet = (& $Psql -h 127.0.0.1 -p $PGPort -U $dbUser -d $dbName -tAc "SELECT count(*) FROM settings WHERE key='auth.password_hash'" 2>$null | Out-String).Trim()
    }
} catch {}

function DisplayWidth([string]$s) {
    $w = 0
    foreach ($ch in $s.ToCharArray()) {
        $code = [int]$ch
        if (($code -ge 0x1100 -and $code -le 0x115F) -or
            ($code -ge 0x2E80 -and $code -le 0xA4CF) -or
            ($code -ge 0xAC00 -and $code -le 0xD7A3) -or
            ($code -ge 0xF900 -and $code -le 0xFAFF) -or
            ($code -ge 0xFE30 -and $code -le 0xFE6F) -or
            ($code -ge 0xFF00 -and $code -le 0xFF60) -or
            ($code -ge 0xFFE0 -and $code -le 0xFFE6)) { $w += 2 } else { $w += 1 }
    }
    return $w
}

function Row($label, $value, $color = 'White') {
    $pad = 13 - (DisplayWidth $label)
    if ($pad -lt 1) { $pad = 1 }
    Say ('   ' + $label + (' ' * $pad) + ': ' + $value) $color
}

Row '入口'      ('http://127.0.0.1:' + $Port) 'Green'
Row '录制代理'  ('http://127.0.0.1:' + $ProxyPort)
$dbDesc = 'PostgreSQL ' + $dbHost + ':' + $PGPort + ' / ' + $dbName
if ($tblCount) { $dbDesc += ' / ' + $tblCount + ' 张表' }
Row '数据库' $dbDesc
Row '程序'      $Exe
Row '日志'      $Logs

if ($llmCount -eq '0') {
    Row 'LLM' '/system/llm 还没配 → 引擎是 idle 的' 'Yellow'
} elseif ($llmCount) {
    Row 'LLM' ($llmCount + ' 个配置') 'Green'
}

if ($authSet -eq '0') {
    Row '管理员' '还没设密码 → 打开后会跳 /setup' 'Yellow'
} elseif ($authSet) {
    Row '管理员' '密码已设置' 'Green'
}

Say '  ------------------------------------------------------------' 'DarkGray'

# ------------------------------------------------------------------ 5) 打开浏览器
if ($healthOk -and (-not $NoBrowser)) {
    try {
        Start-Process ("http://127.0.0.1:{0}" -f $Port) | Out-Null
        Say ''
        Ok '浏览器已打开'
    } catch {
        Warn ('自动打开浏览器失败，手动访问 http://127.0.0.1:' + $Port)
    }
}

Say ''
LogLine 'launch: ready'

# ------------------------------------------------------------------ 6) 收尾
if (-not $Quiet) {
    Say '  本窗口 8 秒后自动关闭（按任意键立即关闭）…' 'DarkGray'
    $sw = [Diagnostics.Stopwatch]::StartNew()
    while ($sw.Elapsed.TotalSeconds -lt 8) {
        $pressed = $false
        try { $pressed = [Console]::KeyAvailable } catch { $pressed = $false }
        if ($pressed) { try { $null = [Console]::ReadKey($true) } catch {}; break }
        Start-Sleep -Milliseconds 200
    }
}

exit 0
