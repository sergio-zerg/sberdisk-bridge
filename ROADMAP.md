**English** | [Русский](ROADMAP.ru.md)

# Roadmap

Status: ✅ done · 🚧 in progress · 🗓 planned · ❌ not planned

## Now

- ✅ **Core library** `pkg/sberdisk` — list, stat, download, upload, create folder, rename, move to trash, quota; rate limiting; typed errors
- ✅ **CLI** `cmd/sberdisk`
- ✅ CI on Linux, macOS and Windows; linting, vulnerability and secret scanning
- ✅ **MCP server** `cmd/sberdisk-mcp` — lets AI agents (Claude, Cursor, …) work with your disk: list, stat, read text files, upload, create folders; trash and rename off by default, access limited to a root folder
- 🚧 Verify against the live service: large files ✅, rclone test suite ✅ (27.11.2026), session lifetime and request limits — not measured yet

## Next

- ✅ **Move and copy** on the service (28.11.2026): library, rclone backend (`Move`, `DirMove`, `Copy`), so moving files and folders inside the disk-as-a-folder no longer re-uploads them
- 🗓 Move and copy in the CLI and the MCP server
- 🗓 Code documentation: godoc comments and examples for pkg.go.dev
- ✅ **rclone backend** on the same core — sync, encryption (`crypt`), mounting as a folder: passes rclone's test suite on a fake service and on the live service
- 🗓 Search and share links in the library and the MCP server

## Later

- 🚧 **Tray app** `desktop/` — v0.3 done: status, sign-in in the app window (macOS), session in the system secret store, sign-out, one-way copy of a folder, the disk as a folder (NFS mount, no macFUSE), own icons; v0.4: unsigned macOS app (universal), start at login, log file; v0.5: a short menu with upload status, the one-way folder copy removed (the disk as a folder covers it). Next: sign-in on Windows and Linux, encryption toggle, notifications; builds for macOS (Apple Silicon, Intel), Windows (x64, ARM) and Linux (x64, ARM)
- ✅ **macOS download** (v0.5.1, unsigned) and the [project site](https://sergio-zerg.github.io/sberdisk-bridge/)
- 🗓 Signed and notarized macOS builds

## Not planned

- ❌ Hosted service that stores users' sessions — the tools stay local only
- ❌ Bulk public sharing features — the service terms forbid mass file distribution
- ❌ Password-based login — authentication is your own browser session
- ❌ Mobile apps (Android, Huawei, iOS) — SberDisk has official ones; this project is for desktops

## Known limits

- The API is unofficial and can change without notice.
- Uploads are a single request with no resume.

## Ideas and requests

Suggest a feature or report a bug in [Issues](https://github.com/sergio-zerg/sberdisk-bridge/issues/new/choose); questions and ideas go to [Discussions](https://github.com/sergio-zerg/sberdisk-bridge/discussions). Requests with the most 👍 move up.
