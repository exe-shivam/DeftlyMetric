# Baseline Test Record - `taleshape-com/shaper`

Recorded on **2026-12-22** against upstream commit `022ddfc0f7a2a418ff80a1c90203a5b7bb2c52c5` (`v0.9.8`).

## Local Toolchain
- Go: `go1.27.5 darwin/arm64`
- Node: `v26.13.1`
- Docker: CLI installed, daemon availability checked separately

## Results
| Check | Status | Notes |
|---|---|---|
| `go vet ./server/deftly/...` | **PASS** | Exit code 0 |
| `go test -v ./server/deftly/...` | **PASS** | 25/25 tests passed in `0.920s` |
| `go vet ./... && go test -short ...` | **DOWNLOADING / LONG-RUNNING** | Downloading upstream DuckDB/NATS/Chromedp Go modules |
| `npm ci` | **DOWNLOADING / LONG-RUNNING** | Downloading frontend packages (Monaco/ECharts/Vite) |
| Docker Compose clean boot | **NOT RUN locally** | Docker daemon not started in this environment |
