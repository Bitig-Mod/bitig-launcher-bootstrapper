$ErrorActionPreference = "Stop"
$env:CGO_ENABLED = "1"
if (Test-Path "C:\msys64\mingw64\bin") {
	$env:PATH = "C:\msys64\mingw64\bin;$env:PATH"
}
Set-Location $PSScriptRoot

$ico = Join-Path $PSScriptRoot "app_icon.ico"
if (-not (Test-Path $ico)) {
	$fallback = Join-Path $PSScriptRoot "..\mc_ui\windows\runner\resources\app_icon.ico"
	if (Test-Path $fallback) {
		Copy-Item $fallback $ico -Force
	} else {
		Write-Error "Missing app_icon.ico. Add one next to build.ps1, or run Flutter once so mc_ui\windows\runner\resources\app_icon.ico exists."
	}
}

$syso = Join-Path $PSScriptRoot "cmd\bootstrapper\rsrc.syso"
go run github.com/akavel/rsrc@v0.10.2 -ico $ico -arch amd64 -o $syso
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

go build -ldflags="-H windowsgui" -o bitig-launcher.exe ./cmd/bootstrapper
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Start-Process -FilePath "$PSScriptRoot\bitig-launcher.exe" -WorkingDirectory $PSScriptRoot
