# 一键停止：MT5 Python Bridge + mecx Go 服务
$ErrorActionPreference = "Stop"
. "$PSScriptRoot\scripts\service.ps1"

Stop-MecxServices
Write-Host "All services stopped."
