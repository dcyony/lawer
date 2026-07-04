# Forward Windows ports to WSL when mirrored networking is unavailable.
# Run in PowerShell as Administrator:
#   Set-ExecutionPolicy -Scope Process Bypass
#   .\scripts\fix-wsl-docker-ports.ps1

$ErrorActionPreference = "Stop"

$ports = @(8080, 5432)

function Get-WslIp {
    $ip = (wsl.exe hostname -I).Trim().Split(" ", [System.StringSplitOptions]::RemoveEmptyEntries)[0]
    if (-not $ip) {
        throw "Unable to detect WSL IP address. Is WSL running?"
    }
    return $ip
}

function Ensure-PortProxy {
    param(
        [int]$Port,
        [string]$WslIp
    )

    netsh interface portproxy delete v4tov4 listenaddress=0.0.0.0 listenport=$Port | Out-Null
    netsh interface portproxy add v4tov4 listenaddress=0.0.0.0 listenport=$Port connectaddress=$WslIp connectport=$Port | Out-Null
}

function Ensure-FirewallRule {
    param([int]$Port)

    $ruleName = "WSL Docker $Port"
    $existing = Get-NetFirewallRule -DisplayName $ruleName -ErrorAction SilentlyContinue
    if ($existing) {
        return
    }

    New-NetFirewallRule `
        -DisplayName $ruleName `
        -Direction Inbound `
        -Action Allow `
        -Protocol TCP `
        -LocalPort $Port | Out-Null
}

$wslIp = Get-WslIp
Write-Host "Using WSL IP: $wslIp"

foreach ($port in $ports) {
    Ensure-PortProxy -Port $port -WslIp $wslIp
    Ensure-FirewallRule -Port $port
    Write-Host "Forwarded 0.0.0.0:$port -> ${wslIp}:$port"
}

Write-Host ""
Write-Host "Current portproxy rules:"
netsh interface portproxy show all
Write-Host ""
Write-Host "Try:"
Write-Host "  http://127.0.0.1:8080/healthz"
Write-Host "  http://localhost:8080/healthz"
