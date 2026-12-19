# Colors the output of `make -j2 run-invoice run-bff` (reads stdin). Same rules as the Color-Go function in the PowerShell profile.
# A file, not the profile function, because make does not load the profile.
begin {
    [Console]::InputEncoding = [System.Text.Encoding]::UTF8
}

process {
    $line = "$_"

    # Errors: slog ERROR, panic, Gin ERROR, HTTP 5xx
    if ($line -match "level=ERROR|\[ERROR\]|panic:|fatal error:|exit status|\|\s*5\d{2}\s*\|") {
        Write-Host $line -ForegroundColor Red
    }
    # Warnings: slog WARN, Gin WARNING, HTTP 4xx
    elseif ($line -match "level=WARN|\[WARNING\]|\|\s*4\d{2}\s*\|") {
        Write-Host $line -ForegroundColor Yellow
    }
    # DEBUG: its own color, so the invoice.service / invoice.repo trace lines stand out from INFO
    elseif ($line -match "level=DEBUG") {
        Write-Host $line -ForegroundColor DarkMagenta
    }
    # INFO: one color per service so the two streams are easy to tell apart
    elseif ($line -match "level=INFO") {
        if ($line -match "service=bff-mobile") {
            Write-Host $line -ForegroundColor Blue
        }
        # service=bff also matches service=bff-mobile, so the bff-mobile branch must come first
        elseif ($line -match "service=bff") {
            Write-Host $line -ForegroundColor Cyan
        }
        elseif ($line -match "service=invoice") {
            Write-Host $line -ForegroundColor Green
        }
        elseif ($line -match "service=user") {
            Write-Host $line -ForegroundColor Yellow
        }
        else {
            Write-Host $line -ForegroundColor White
        }
    }
    # Gin route table: dim
    elseif ($line -match "^\[GIN-debug\]") {
        Write-Host $line -ForegroundColor DarkGray
    }
    elseif ($line -match "^\[GIN\]") {
        Write-Host $line -ForegroundColor Magenta
    }
    else {
        Write-Host $line -ForegroundColor Gray
    }
}
