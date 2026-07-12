$ErrorActionPreference = "Stop"

$Root = $PSScriptRoot

$Venv = Join-Path $Root "bridge\.venv"

$Py = Join-Path $Venv "Scripts\python.exe"

$Pip = Join-Path $Venv "Scripts\pip.exe"



if (-not (Test-Path $Py)) {

    Write-Host "Creating Python venv..."

    py -3 -m venv $Venv

}



Write-Host "Installing bridge dependencies..."

& $Pip install -q -r (Join-Path $Root "bridge\requirements.txt")



if (-not (Test-Path (Join-Path $Root ".env"))) {

    Write-Host "Copy exness\.env.example to exness\.env and fill MT5_PASSWORD if auto-login is needed"

}



Write-Host "Starting MT5 bridge on http://127.0.0.1:8090 ..."

Write-Host "(或使用项目根目录 .\start.ps1 一键启动全部服务)"

Set-Location (Join-Path $Root "bridge")

& $Py run.py

