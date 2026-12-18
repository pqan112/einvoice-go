# Check the tools this project needs before you start claude. Usage: make doctor
# Prints OK or MISSING for each; exits 1 when a required tool is missing.
$missing = 0

function Test-Tool($name, $hint) {
    if (Get-Command $name -ErrorAction SilentlyContinue) {
        Write-Host "OK       $name"
    } else {
        Write-Host "MISSING  $name  -> $hint"
        $script:missing++
    }
}

Test-Tool go            'winget install GoLang.Go'
Test-Tool make          'winget install ezwinports.make'
Test-Tool golangci-lint 'winget install GolangCI.golangci-lint'
Test-Tool podman        'install Podman (winget install RedHat.Podman) and run podman machine start'
Test-Tool uv            'winget install astral-sh.uv'
Test-Tool memorygraph   'install memorygraph and make sure it is on PATH (open a new terminal after installing)'
Test-Tool claude        'see Claude Code install docs'

if (Test-Path '.venv/Scripts/graphify.exe') {
    Write-Host 'OK       .venv graphify'
} else {
    Write-Host 'MISSING  .venv graphify  -> uv venv .venv --python 3.13; uv pip install --python .venv/Scripts/python.exe -r requirements.txt'
    $missing++
}

$hooks = git config --get core.hooksPath
if ($hooks -eq '.githooks') {
    Write-Host 'OK       git hooks'
} else {
    Write-Host 'MISSING  git hooks  -> make hooks'
    $missing++
}

if ($missing -gt 0) { exit 1 }
