# AGENTS.md

Guidance for AI coding agents working in this repository. Humans: see [CONTRIBUTING.md](CONTRIBUTING.md).

## Project

Unofficial Go toolkit for SberDisk over its undocumented web API. Three Go modules: root (`pkg/sberdisk`, `cmd/sberdisk`, `cmd/sberdisk-mcp`, `internal/fakedisk`), `rclone/` (backend + `rclone-sberdisk`), `desktop/` (tray app on Wails v3). `pkg/sberdisk` is the only place that knows the HTTP API; everything else goes through it.

## Commands

```sh
make test lint                                  # root module
(cd rclone && go test -race ./... && golangci-lint run ./...)
(cd desktop && go test -race ./internal/... && GOOS=windows golangci-lint run ./...)
./scripts/check-docs-i18n.sh                    # EN/RU doc pairs
```

The desktop module needs cgo and WebKit on macOS and GTK on Linux; on Linux lint it with `GOOS=windows`, as CI does. Some `gosec` findings differ between Windows and Unix builds — a `//nolint:gosec` that is needed only on Unix must also list `nolintlint`.

## Rules

- **Never touch the live service by default.** Tests use `internal/fakedisk`. Live runs are opt-in (`RCLONE_TEST_REAL=1`, `SBERDISK_LIVE_MOUNT=1`) and only when the maintainer asks.
- **Secrets:** never print, log, commit or put in fixtures a cookie (`SBERDISK_COOKIE`, the Keychain item `sberdisk-bridge`) or a password.
- **Hosts:** requests go only to `*.sberdisk.ru`. No telemetry, no new network destinations.
- **API facts:** a request format, error code or limit goes into code or docs only after it was observed on the live service; record the date (see `docs/api.md`). Do not guess the API.
- **Docs in two languages:** every `*.md` has a `*.ru.md` pair; user-visible changes go to `CHANGELOG.md` and `CHANGELOG.ru.md` under *Unreleased*.
- **Changes** go through a pull request with a Conventional Commits title; the maintainer merges after green CI. Do not push to `main`, tag releases or publish anything without the maintainer's explicit go-ahead.
