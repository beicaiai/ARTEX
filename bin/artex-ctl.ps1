<#
  ARTEX 本地控制脚本（Windows / 便携部署）

  用法：
    .\artex-ctl.ps1 status     查看进程 / 端口 / 数据库
    .\artex-ctl.ps1 start      启动 ARTEX（后台隐藏窗口）
    .\artex-ctl.ps1 stop       停止 ARTEX
    .\artex-ctl.ps1 restart
    .\artex-ctl.ps1 logs       跟看后端日志
    .\artex-ctl.ps1 pg start|stop|status    单独控制 PostgreSQL
    .\artex-ctl.ps1 doctor     全量体检
#>
[CmdletBinding()]
param(
    [Parameter(Position = 0)][string]$Action = 'status',
    [Parameter(Position = 1)][string]$Sub = ''
)

$Root   = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
$Bin    = Join-Path $Root 'bin'
$Exe    = Join-Path $Bin 'artex.exe'
$PGBin  = Join-Path $Root 'pgsql\pgsql\bin'
$PGData = Join-Path $Root 'pgdata'
$Logs   = Join-Path $Root 'logs'
$Port   = 8787
$PGPort = 5433

function Get-ArtexProc { Get-Process artex -ErrorAction SilentlyContinue }
function PortOpen([int]$p) { try { (New-Object Net.Sockets.TcpClient).Connect('127.0.0.1', $p); $true } catch { $false } }

switch ($Action.ToLower()) {

    'status' {
        $proc = Get-ArtexProc
        Write-Host ''
        Write-Host 'ARTEX 状态' -ForegroundColor Cyan
        if ($proc) { Write-Host ("  进程      : 运行中  PID " + ($proc.Id -join ', ')) -ForegroundColor Green }
        else { Write-Host '  进程      : 未运行' -ForegroundColor Yellow }
        Write-Host ("  8787 端口 : " + $(if (PortOpen $Port) { '通' } else { '不通' }))
        Write-Host ("  8788 端口 : " + $(if (PortOpen 8788) { '通（流量录制代理）' } else { '不通' }))
        Write-Host ("  5433 端口 : " + $(if (PortOpen $PGPort) { '通（PostgreSQL）' } else { '不通' }))
        Write-Host ("  可执行    : " + $(if (Test-Path $Exe) { $Exe } else { '缺失' }))
        Write-Host ("  配置      : " + (Join-Path $Bin 'config.json'))
        Write-Host ("  技能目录  : " + (Join-Path $Root 'skills'))
        Write-Host ("  数据目录  : " + (Join-Path $Bin 'data'))
        if (PortOpen $Port) { Write-Host '  入口      : http://127.0.0.1:8787' -ForegroundColor Green }
        Write-Host ''
    }

    'start' {
        if (Get-ArtexProc) { Write-Host 'ARTEX 已在运行' -ForegroundColor Yellow; break }
        if (-not (Test-Path $Exe)) { Write-Host "找不到 $Exe —— 需要先构建" -ForegroundColor Red; exit 1 }
        if (-not (PortOpen $PGPort)) { Write-Host 'PostgreSQL 没在听 5433，先跑: .\artex-ctl.ps1 pg start' -ForegroundColor Red; exit 1 }
        New-Item -ItemType Directory -Force -Path $Logs | Out-Null
        Start-Process -FilePath $Exe -WorkingDirectory $Bin -WindowStyle Hidden `
            -RedirectStandardOutput (Join-Path $Logs 'artex.out.log') `
            -RedirectStandardError  (Join-Path $Logs 'artex.err.log')
        Start-Sleep -Seconds 6
        if (PortOpen $Port) { Write-Host 'ARTEX 已启动 -> http://127.0.0.1:8787' -ForegroundColor Green }
        else { Write-Host '启动后端口未就绪，看 logs 里的报错' -ForegroundColor Yellow; Get-Content (Join-Path $Logs 'artex.err.log') -Tail 12 }
    }

    'stop' {
        $proc = Get-ArtexProc
        if (-not $proc) { Write-Host 'ARTEX 未运行' -ForegroundColor Yellow; break }
        $proc | Stop-Process -Force
        Start-Sleep -Seconds 2
        Write-Host 'ARTEX 已停止' -ForegroundColor Green
    }

    'restart' { & $PSCommandPath stop; Start-Sleep -Seconds 2; & $PSCommandPath start }

    'logs' {
        $f = Join-Path $Logs 'artex.err.log'
        if (Test-Path $f) { Get-Content $f -Tail 60 -Wait } else { Write-Host '还没有日志' -ForegroundColor Yellow }
    }

    'pg' {
        switch ($Sub.ToLower()) {
            'start' {
                & (Join-Path $PGBin 'pg_ctl.exe') -D $PGData -o "-p $PGPort -c listen_addresses=127.0.0.1" -l (Join-Path $Logs 'postgres.log') start
            }
            'stop'  { & (Join-Path $PGBin 'pg_ctl.exe') -D $PGData -m fast stop }
            'status' {
                Write-Host ("PostgreSQL 5433 : " + $(if (PortOpen $PGPort) { '通' } else { '不通' }))
                & (Join-Path $PGBin 'pg_isready.exe') -h 127.0.0.1 -p $PGPort
            }
            default { Write-Host '用法: .\artex-ctl.ps1 pg start|stop|status' }
        }
    }

    'doctor' {
        Write-Host ''
        Write-Host 'ARTEX 体检' -ForegroundColor Cyan
        Write-Host ("  可执行       : " + $(if (Test-Path $Exe) { 'OK  ' + [math]::Round((Get-Item $Exe).Length/1MB,1) + ' MB' } else { 'MISS' }))
        Write-Host ("  PostgreSQL   : " + $(if (Test-Path (Join-Path $PGBin 'postgres.exe')) { 'OK' } else { 'MISS' }))
        Write-Host ("  数据库集群   : " + $(if (Test-Path (Join-Path $PGData 'PG_VERSION')) { 'OK  v' + (Get-Content (Join-Path $PGData 'PG_VERSION')) } else { 'MISS' }))
        Write-Host ("  配置文件     : " + $(if (Test-Path (Join-Path $Bin 'config.json')) { 'OK' } else { 'MISS' }))
        Write-Host ("  技能目录     : " + $(if (Test-Path (Join-Path $Root 'skills')) { 'OK  ' + (Get-ChildItem (Join-Path $Root 'skills') -Directory).Count + ' 个' } else { 'MISS' }))
        Write-Host ("  Go 工具链    : " + $(if (Test-Path (Join-Path $Root 'toolchain\go\bin\go.exe')) { 'OK' } else { 'MISS（只有重新构建才需要）' }))
        Write-Host ("  8787 / 5433  : " + $(if (PortOpen $Port) { 'up' } else { 'down' }) + ' / ' + $(if (PortOpen $PGPort) { 'up' } else { 'down' }))
        Write-Host ("  LLM 是否配置 : 见 http://127.0.0.1:8787/system/llm 或环境变量 ANTHROPIC_API_KEY / OPENAI_API_KEY")
        Write-Host ''
    }

    default { Write-Host '用法: .\artex-ctl.ps1 status|start|stop|restart|logs|pg|doctor' }
}
