# Runs invoice, bff, product and user together and colors the output.
# The pipe lives here, not in the Makefile recipe: make runs recipes with cmd.exe or sh, which broke the pipe (Error 255).
& make -j4 run-invoice run-bff run-product run-user 2>&1 | & "$PSScriptRoot\color-go.ps1"
exit $LASTEXITCODE
