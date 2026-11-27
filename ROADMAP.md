**English** | [Русский](ROADMAP.ru.md)

# Roadmap

Status: ✅ done · 🚧 in progress · 🗓 planned · ❌ not planned

## Now

- ✅ **Core library** `pkg/sberdisk` — list, stat, download, upload, create folder, rename, move to trash, quota; rate limiting; typed errors
- ✅ **CLI** `cmd/sberdisk`
- ✅ CI on Linux, macOS and Windows; linting, vulnerability and secret scanning
- ✅ **MCP server** `cmd/sberdisk-mcp` — lets AI agents (Claude, Cursor, …) work with your disk: list, stat, read text files, upload, create folders; trash and rename off by default, access limited to a root folder
- 🚧 Verify against the live service: large files, session lifetime, request limits

## Next

- 🗓 Move and copy
- 🚧 **rclone backend** on the same core — sync, encryption (`crypt`), mounting as a folder: passes rclone's test suite on a fake service; a live check is pending
- 🗓 Search and share links in the library and the MCP server

## Later

- 🗓 **Tray app** — sync status, mount, folder selection, encryption toggle, notifications; builds for macOS (Apple Silicon, Intel), Windows (x64, ARM) and Linux (x64, ARM)
- 🗓 Signed and notarized macOS builds

## Not planned

- ❌ Hosted service that stores users' sessions — the tools stay local only
- ❌ Bulk public sharing features — the service terms forbid mass file distribution
- ❌ Password-based login — authentication is your own browser session

## Known limits

- The API is unofficial and can change without notice.
- Uploads are a single request with no resume.
