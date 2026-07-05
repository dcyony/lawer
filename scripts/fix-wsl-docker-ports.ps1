# Forward Windows ports to WSL when mirrored networking is unavailable.
# Run in PowerShell as Administrator:
#   Set-ExecutionPolicy -Scope Process Bypass
#   .\scripts\fix-wsl-docker-ports.ps1

$ErrorActionPreference = "Stop"

$ports = @(3000, 8080, 5432)

function Get-WslIp {
    $ip = (wsl.exe -e sh -c "ip -4 -o addr show eth0 2>/dev/null | sed -n 's/.*inet \([0-9.]*\).*/\1/p'").Trim()
    if (-not $ip) {
        $ip = (wsl.exe -e sh -c "ip route get 1.1.1.1 2>/dev/null | sed -n 's/.*src \([0-9.]*\).*/\1/p'").Trim()
    }
    if (-not $ip) {
        $candidates = (wsl.exe hostname -I).Trim().Split(" ", [System.StringSplitOptions]::RemoveEmptyEntries)
        foreach ($candidate in $candidates) {
            if ($candidate -notmatch '^172\.(1[67]|18|19|2[0-9]|3[01])\.' ) {
                $ip = $candidate
                break
            }
        }
    }
    if (-not $ip) {
        throw "Unable to detect WSL IP address. Run 'wsl --shutdown' and reopen WSL, then retry."
    }
    return $ip
}

function Ensure-PortProxy {
    param(
        [int]$Port,
        [string]$WslIp
    )

    netsh interface portproxy delete v4tov4 listenaddress=0.0.0.0 listenport=$Port 2>$null | Out-Null
    netsh interface portproxy add v4tov4 listenaddress=0.0.0.0 listenport=$Port connectaddress=$WslIp connectport=$Port | Out-Null
}

function Ensure-FirewallRule {
    param([int]$Port)

    $ruleName = "WSL Forward TCP $Port"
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
Write-Host "Forwarding ports: $($ports -join ', ')"
Write-Host ""

foreach ($port in $ports) {
    Ensure-PortProxy -Port $port -WslIp $wslIp
    Ensure-FirewallRule -Port $port
    Write-Host "OK  0.0.0.0:$port -> ${wslIp}:$port"
}

Write-Host ""
Write-Host "Current portproxy rules:"
netsh interface portproxy show all
Write-Host ""
Write-Host "Verify from Windows:"
Write-Host "  http://127.0.0.1:3000          (frontend)"
Write-Host "  http://127.0.0.1:8080/healthz  (backend)"
