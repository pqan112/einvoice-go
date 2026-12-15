# Runs invoice, bff and product together and colors the output.
# The pipe lives here, not in the Makefile recipe: make runs recipes with cmd.exe or sh, which broke the pipe (Error 255).
& make -j3 run-invoice run-bff run-product 2>&1 | & "$PSScriptRoot\color-go.ps1"
exit $LASTEXITCODE
