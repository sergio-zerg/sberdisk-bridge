**English** | [Русский](README.ru.md)

<p align="center"><img src="docs/cover.png" alt="sberdisk-bridge" width="100%"></p>

[![CI](https://github.com/sergio-zerg/sberdisk-bridge/actions/workflows/ci.yml/badge.svg)](https://github.com/sergio-zerg/sberdisk-bridge/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/sergio-zerg/sberdisk-bridge.svg)](https://pkg.go.dev/github.com/sergio-zerg/sberdisk-bridge)
[![Go Report Card](https://goreportcard.com/badge/github.com/sergio-zerg/sberdisk-bridge)](https://goreportcard.com/report/github.com/sergio-zerg/sberdisk-bridge)
![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
![Status](https://img.shields.io/badge/status-alpha-orange)

# sberdisk-bridge

**Site:** [sergio-zerg.github.io/sberdisk-bridge](https://sergio-zerg.github.io/sberdisk-bridge/) · **Mac app:** [download](https://github.com/sergio-zerg/sberdisk-bridge/releases/latest/download/SberDisk-Bridge-macos.zip) ([how to open it](docs/desktop.md#download-macos))

**Unofficial** Go toolkit for [SberDisk](https://sberdisk.ru): a client library, a command-line tool, an MCP server for AI agents, an rclone backend and an early tray app.

> **Not affiliated with SberBank or the operator of the SberDisk service.** This project uses the same undocumented web API as the official web app. The API can change at any time without notice. Use at your own risk.

## Status

| Part | Status |
| --- | --- |
| `pkg/sberdisk` — Go client library | ✅ list, stat, download, upload, mkdir, rename, move, copy, trash, quota |
| `cmd/sberdisk` — CLI | ✅ about, ls, get, put, mkdir, trash |
| `cmd/sberdisk-mcp` — MCP server for AI agents | ✅ about, list, stat, read, upload, mkdir; trash and rename behind a flag — [guide](docs/mcp.md) |
| `rclone/` — rclone backend + `rclone-sberdisk` | ✅ passes rclone `fstests` (plain and `crypt`) on a fake service and on the live service — [guide](docs/rclone.md) |
| `desktop/` — tray app `sberdisk-tray` | 🚧 v0.5: sign-in in the app window (macOS), the disk as a folder (`~/SberDisk`) with upload status, unsigned macOS app, start at login — [guide](docs/desktop.md) |

Details — [roadmap](ROADMAP.md).

## Architecture

```
                 ┌──────────────────────┐
                 │  pkg/sberdisk (core) │  HTTP client, rate limit, errors
                 └──────────┬───────────┘
        ┌──────────────┬────┴─────────┬──────────────────┐
   cmd/sberdisk   cmd/sberdisk-mcp   rclone backend     tray app
      (CLI)        (AI agents)      (sync, crypt,      (status, mount,
                                      mount)            settings)
```

## Quick start

```sh
brew install --cask sergio-zerg/tap/sberdisk   # macOS: sberdisk and sberdisk-mcp
# or download an archive for Linux, macOS or Windows: https://github.com/sergio-zerg/sberdisk-bridge/releases/latest
# or build: go install github.com/sergio-zerg/sberdisk-bridge/cmd/sberdisk@latest

# Copy the "Cookie" request header from a logged-in browser session:
# DevTools → Network → any request to apigw.sberdisk.ru → Request Headers → Cookie
export SBERDISK_COOKIE='...'

sberdisk about
sberdisk ls /
sberdisk put ./notes.txt /backup/notes.txt
sberdisk get /backup/notes.txt ./notes-copy.txt
```

### MCP server for AI agents

```sh
go install github.com/sergio-zerg/sberdisk-bridge/cmd/sberdisk-mcp@latest
claude mcp add sberdisk -- sberdisk-mcp -cookie-file ~/.config/sberdisk/cookie -root /AI
```

Setup for Claude Desktop, Cursor and others, tools and flags — [docs/mcp.md](docs/mcp.md).

### Library

```go
c, err := sberdisk.New(os.Getenv("SBERDISK_COOKIE"))
if err != nil {
	return err
}

items, err := c.List(ctx, "/photos")
```

## Principles

- **Local only.** Your session cookie and files never leave your machine. There is no hosted service.
- **No passwords.** Authentication is a browser session cookie you provide.
- **Gentle on the service.** Requests are rate-limited (4 req/s by default); no bulk sharing features.
- **Safe defaults.** Deletion moves items to the trash (kept for 30 days by the service).

## Known limits

- Uploads are sent in a single request; the service has no resumable upload, so an interrupted upload starts over.
- Session lifetime is not documented; when the cookie expires you get `ErrUnauthorized`.

## Development

```sh
make test    # tests with the race detector
make lint    # golangci-lint
make build   # binaries in bin/
```

API notes: [docs/api.md](docs/api.md). MCP server: [docs/mcp.md](docs/mcp.md). rclone backend: [docs/rclone.md](docs/rclone.md). Tray app: [docs/desktop.md](docs/desktop.md).

## Ideas and bugs

[Suggest a feature or report a bug](https://github.com/sergio-zerg/sberdisk-bridge/issues/new/choose) · [Questions and ideas](https://github.com/sergio-zerg/sberdisk-bridge/discussions) · [Roadmap](ROADMAP.md)

## Support the project

sberdisk-bridge is developed in spare time. If it saves you time, you can support it with a donation — any amount, by bank card or SBP (Russian cards):

[![Donate via CloudTips](https://img.shields.io/badge/Donate-CloudTips-2D8CFF)](https://pay.cloudtips.ru/p/83b10dca)

A ⭐ on GitHub helps too.

## License

[MIT](LICENSE)
