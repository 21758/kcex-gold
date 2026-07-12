# 一键启动：MT5 Python Bridge + mecx Go 服务
$ErrorActionPreference = "Stop"
. "$PSScriptRoot\scripts\service.ps1"

if (Test-PortListening 8090) {
    Write-Host "MT5 bridge already listening on :8090"
} else {
    Start-Mt5Bridge | Out-Null
    if (-not (Wait-HttpOk "http://127.0.0.1:8090/health" 45)) {
        Write-Error "MT5 bridge failed to start. Check .run\bridge.err.log"
    }
    Write-Host "MT5 bridge ready"
}

if (Test-PortListening 8080) {
    Write-Host "mecx server already listening on :8080"
} else {
    Start-MecxServer | Out-Null
    if (-not (Wait-HttpOk "http://127.0.0.1:8080/health" 90)) {
        Write-Error "mecx server failed to start. Check .run\server.err.log"
    }
    Write-Host "mecx server ready"
}

Write-Host ""
Write-Host "All services running:"
Write-Host "  Dashboard : http://127.0.0.1:8080"
Write-Host "  MT5 Bridge: http://127.0.0.1:8090"
Write-Host "  Logs      : .run\*.log"
Write-Host ""
Write-Host "Stop with: .\stop.ps1"
