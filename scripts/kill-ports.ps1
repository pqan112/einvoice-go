# Stop every process listening on the given TCP ports (and its child processes).
# Usage: powershell -File scripts/kill-ports.ps1 8080 8081
param([Parameter(ValueFromRemainingArguments = $true)][int[]]$Ports)

foreach ($port in $Ports) {
    $pids = Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue |
        Select-Object -ExpandProperty OwningProcess -Unique
    if (-not $pids) {
        Write-Host "port ${port}: nothing listening"
        continue
    }
    foreach ($p in $pids) {
        Write-Host "port ${port}: killing pid $p"
        taskkill /F /T /PID $p | Out-Null
    }
}
