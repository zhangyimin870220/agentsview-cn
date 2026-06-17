# Build agentsview with Reasonix parser support
# Requires: Go 1.24+, MSYS2 GCC (C:\msys64\ucrt64\bin\gcc.exe)
# Usage: .\build_reasonix.ps1

$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

# ---- Step 1: Stub DuckDB to avoid MSVC/MinGW C++ ABI issues ----
$duckdbBackup = @(
    "cmd\agentsview\duckdb.go",
    "cmd\agentsview\duckdb_test.go",
    "cmd\agentsview\duckdb_quack_duckdbtest_test.go",
    "internal\duckdb\driver.go"
)

foreach ($f in $duckdbBackup) {
    if (Test-Path "$f.bak") { Remove-Item "$f.bak" }
    if (Test-Path $f) { Move-Item $f "$f.bak" }
}

# Remove DuckDB subcommand and env var from cli.go
$cli = Get-Content cmd\agentsview\cli.go -Raw
# Remove root.AddCommand(newDuckDBCommand())
$cli = $cli -replace '\troot\.AddCommand\(newDuckDBCommand\(\)\)\r?\n', ''
# Remove DuckDB env var help lines
$cli = $cli -replace '\tfmt\.Fprintln\(w, "  AGENTSVIEW_DUCKDB.*\r?\n', ''
$cli = $cli -replace '\tfmt\.Fprintln\(w, "                          Machine name for DuckDB sync"\)\r?\n', ''
# Remove DuckDB subcommand functions
$cli = $cli -replace '(?s)func newDuckDBCommand\(\).*?\nfunc newVersionCommand', 'func newVersionCommand'
Set-Content cmd\agentsview\cli.go -Value $cli

Write-Host "[1/3] DuckDB stubbed"

# ---- Step 2: Build ----
$env:Path = "C:\Program Files\Go\bin;C:\msys64\ucrt64\bin;$env:Path"
$env:CC = "gcc"
$env:CGO_ENABLED = "1"
$env:GOPROXY = "https://goproxy.cn,direct"

Write-Host "[2/3] Building..."
go build -tags fts5 -o agentsview.exe ./cmd/agentsview

$size = [math]::Round((Get-Item agentsview.exe).Length / 1MB, 1)
Write-Host "[3/3] Done: agentsview.exe ($size MB)"

# ---- Step 3: Restore DuckDB files ----
foreach ($f in $duckdbBackup) {
    if (Test-Path "$f.bak") { Move-Item "$f.bak" $f -Force }
}
git checkout cmd\agentsview\cli.go 2>$null

Write-Host ""
Write-Host "=== Deploy ==="
Write-Host "  Stop-Service agentsview  (or kill the process)"
Write-Host "  Copy-Item agentsview.exe D:\AgentsView\agentsview.exe -Force"
Write-Host "  Start agentsview serve"
