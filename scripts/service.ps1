$ErrorActionPreference = "Stop"

function Get-ProjectRoot {
    return (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
}

function Get-RunDir {
    $dir = Join-Path (Get-ProjectRoot) ".run"
    if (-not (Test-Path $dir)) {
        New-Item -ItemType Directory -Force -Path $dir | Out-Null
    }
    return $dir
}

function Get-ListenerPids([int]$Port) {
    $pids = @()
    $matches = netstat -ano | Select-String ":(?:$Port)\s+.*LISTENING"
    foreach ($line in $matches) {
        $parts = ($line -split '\s+') | Where-Object { $_ -ne "" }
        if ($parts.Count -ge 1) {
            $procId = [int]$parts[-1]
            if ($procId -gt 0) { $pids += $procId }
        }
    }
    return $pids | Select-Object -Unique
}

function Test-PortListening([int]$Port) {
    return @(Get-ListenerPids $Port).Count -gt 0
}

function Wait-HttpOk([string]$Url, [int]$TimeoutSec = 30) {
    $deadline = (Get-Date).AddSeconds($TimeoutSec)
    while ((Get-Date) -lt $deadline) {
        try {
            $resp = Invoke-WebRequest -Uri $Url -UseBasicParsing -TimeoutSec 3
            if ($resp.StatusCode -ge 200 -and $resp.StatusCode -lt 300) {
                return $true
            }
        } catch {
            Start-Sleep -Milliseconds 500
        }
    }
    return $false
}

function Stop-PortListeners([int]$Port) {
    foreach ($procId in Get-ListenerPids $Port) {
        try {
            & taskkill /PID $procId /F /T 2>$null | Out-Null
            Write-Host "Stopped PID $procId (port $Port)"
        } catch {
            Write-Warning "Failed to stop PID $procId on port $Port"
        }
    }
}

function Ensure-Mt5BridgeReady {
    $root = Get-ProjectRoot
    $exnessRoot = Join-Path $root "exness"
    $venv = Join-Path $exnessRoot "bridge\.venv"
    $py = Join-Path $venv "Scripts\python.exe"
    $pip = Join-Path $venv "Scripts\pip.exe"

    if (-not (Test-Path $py)) {
        Write-Host "Creating Python venv for MT5 bridge..."
        & py -3 -m venv $venv
    }

    Write-Host "Installing MT5 bridge dependencies..."
    & $pip install -q -r (Join-Path $exnessRoot "bridge\requirements.txt")
    return @{
        Python = $py
        WorkDir = Join-Path $exnessRoot "bridge"
    }
}

function Start-Mt5Bridge {
    $runDir = Get-RunDir
    $bridge = Ensure-Mt5BridgeReady
    $logOut = Join-Path $runDir "bridge.out.log"
    $logErr = Join-Path $runDir "bridge.err.log"

    $proc = Start-Process -FilePath $bridge.Python -ArgumentList "run.py" `
        -WorkingDirectory $bridge.WorkDir `
        -WindowStyle Hidden -PassThru `
        -RedirectStandardOutput $logOut `
        -RedirectStandardError $logErr

    $proc.Id | Out-File -Encoding ascii (Join-Path $runDir "bridge.pid")
    Write-Host "MT5 bridge starting (PID $($proc.Id)) -> http://127.0.0.1:8090"
    return $proc
}

function Start-MecxServer {
    $root = Get-ProjectRoot
    $runDir = Get-RunDir
    $logOut = Join-Path $runDir "server.out.log"
    $logErr = Join-Path $runDir "server.err.log"

    $proc = Start-Process -FilePath "go" -ArgumentList "run", "./cmd/server" `
        -WorkingDirectory $root `
        -WindowStyle Hidden -PassThru `
        -RedirectStandardOutput $logOut `
        -RedirectStandardError $logErr

    $proc.Id | Out-File -Encoding ascii (Join-Path $runDir "server.pid")
    Write-Host "mecx server starting (PID $($proc.Id)) -> http://127.0.0.1:8080"
    return $proc
}

function Stop-MecxServices {
    $runDir = Get-RunDir
    Write-Host "Stopping mecx services..."

    foreach ($name in @("server", "bridge")) {
        $pidFile = Join-Path $runDir "$name.pid"
        if (Test-Path $pidFile) {
            $procId = [int](Get-Content $pidFile -Raw).Trim()
            if ($procId -gt 0) {
                try {
                    & taskkill /PID $procId /F /T 2>$null | Out-Null
                    Write-Host "Stopped $name (PID $procId)"
                } catch {
                    Write-Warning "Could not stop $name PID $procId"
                }
            }
            Remove-Item $pidFile -Force -ErrorAction SilentlyContinue
        }
    }

    Stop-PortListeners 8080
    Stop-PortListeners 8090
}
