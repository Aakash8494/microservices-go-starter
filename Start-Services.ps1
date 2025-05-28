# Exit script if any command fails (equivalent to set -e)
$ErrorActionPreference = 'Stop'

Write-Host "Starting ride-sharing microservices locally..."

# Create an array to track background processes
$processes = @()

try {
    # Start each service in the background (-NoNewWindow keeps output in the same console)
    # -PassThru returns the process object so we can kill it later (equivalent to $!)
    $processes += Start-Process -FilePath "go" -ArgumentList "run ./services/api-gateway" -PassThru -NoNewWindow
    $processes += Start-Process -FilePath "go" -ArgumentList "run ./services/trip-service/cmd" -PassThru -NoNewWindow

    # Add other services as needed...

    Write-Host "All services started! Press Ctrl+C to stop them." -ForegroundColor Green

    # Keep script running to listen for Ctrl+C (equivalent to wait)
    while ($true) {
        Start-Sleep -Seconds 1
    }
}
finally {
    # This finally block acts as the trap for SIGINT/Ctrl+C
    Write-Host "`nShutting down services..." -ForegroundColor Yellow
    
    # Kill all tracked background processes
    foreach ($proc in $processes) {
        if ($proc -and !$proc.HasExited) {
            Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
        }
    }
    
    Write-Host "All services stopped." -ForegroundColor Green
}