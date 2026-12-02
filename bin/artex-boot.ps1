# ARTEX autostart (hidden, idempotent). ASCII-only on purpose: safe for PS 5.1 without BOM.
# Order: PostgreSQL(5433) first, then artex(8787).
$ErrorActionPreference = 'Continue'

$Root   = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)   # ...\ARTEX
$Bin    = Join-Path $Root 'bin'
$Exe    = Join-Path $Bin 'artex.exe'
$PGBin  = Join-Path $Root 'pgsql\pgsql\bin'
$PGData = Join-Path $Root 'pgdata'
$Logs   = Join-Path $Root 'logs'
$Port   = 8787
$PGPort = 5433

function PortOpen([int]$p) {
    try { $c = New-Object Net.Sockets.TcpClient; $c.Connect('127.0.0.1', $p); $c.Close(); return $true }
    catch { return $false }
}

New-Item -ItemType Directory -Force -Path $Logs | Out-Null
$AutoLog = Join-Path $Logs 'artex-autostart.log'
function Log([string]$m) { ("{0}  {1}" -f (Get-Date -Format 'yyyy-MM-dd HH:mm:ss'), $m) | Add-Content -LiteralPath $AutoLog -Encoding UTF8 }

Log '=== autostart begin ==='

# --- 1) PostgreSQL ---
if (PortOpen $PGPort) {
    Log 'postgres: already listening on 5433'
} else {
    $pgctl = Join-Path $PGBin 'pg_ctl.exe'
    if (Test-Path -LiteralPath $pgctl) {
        $pgLog  = Join-Path $Logs 'postgres.log'
        $pgArgs = '-D "{0}" -o "-p {1} -c listen_addresses=127.0.0.1" -l "{2}" start' -f $PGData, $PGPort, $pgLog
        try { Start-Process -FilePath $pgctl -ArgumentList $pgArgs -WindowStyle Hidden | Out-Null } catch { Log ('postgres: start failed ' + $_.Exception.Message) }
        for ($i = 0; $i -lt 40; $i++) { if (PortOpen $PGPort) { break }; Start-Sleep -Milliseconds 750 }
    } else {
        Log 'postgres: pg_ctl.exe missing'
    }
    Log ('postgres: up=' + (PortOpen $PGPort))
}

# --- 2) artex ---
if (PortOpen $Port) {
    Log 'artex: already listening on 8787'
} elseif (-not (PortOpen $PGPort)) {
    Log 'artex: skipped, postgres not ready'
} elseif (-not (Test-Path -LiteralPath $Exe)) {
    Log 'artex: artex.exe missing'
} else {
    Start-Process -FilePath $Exe -WorkingDirectory $Bin -WindowStyle Hidden `
        -RedirectStandardOutput (Join-Path $Logs 'artex.out.log') `
        -RedirectStandardError  (Join-Path $Logs 'artex.err.log')
    for ($i = 0; $i -lt 45; $i++) { if (PortOpen $Port) { break }; Start-Sleep -Milliseconds 750 }
    Log ('artex: up=' + (PortOpen $Port))
}

Log '=== autostart end ==='
