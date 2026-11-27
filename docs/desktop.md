**English** | [Русский](desktop.ru.md)

# Tray app (v0.2)

`desktop/` holds `sberdisk-tray`, an unofficial tray app built with [Wails v3](https://v3.wails.io) on the same
core client. It is a separate Go module, like `rclone/`.

> Unofficial. Not affiliated with SberBank or the SberDisk operator. The web API is undocumented and can change without notice.

## What it does

| | |
|---|---|
| Status in the tray menu and tooltip: used and total space, or "signed out", "session expired", "offline" | ✅ |
| Sign in inside the app's own window: you log in on the SberDisk site, the app takes the session from the window | ✅ macOS; ❌ Windows and Linux not written yet — the menu says so |
| Session kept in the system secret store (Keychain on macOS), never in a file | ✅ |
| Sign out: forgets the saved session and the window's SberDisk cookies | ✅ the session is not ended on the service |
| Load | one quota request at start, then every 10 minutes or on "Check now" |
| **Copy a folder to SberDisk** — choose a local folder; "Copy now" or every 30 minutes uploads new and changed files to `/sberdisk-tray/<folder name>` | ✅ one way: nothing is deleted on either side, local files are only read; a file of the same size counts as unchanged (the service keeps no hashes or modification times); one file at a time |
| Two-way sync, mounting the disk as a folder, encryption | ❌ not done yet |

The app never types or stores your password: you sign in on the SberDisk site yourself.

Settings (the chosen folder, automatic copy) are in `tray.json` in the user config folder (macOS:
`~/Library/Application Support/sberdisk-bridge/`), readable only by you; no secrets go there.

## Build

```sh
cd desktop
go build -o sberdisk-tray .   # macOS needs Xcode command line tools (cgo, WebKit)
```

Windows builds without cgo (`GOOS=windows go build .`), but sign-in there is not done yet. Linux needs GTK 3 and
WebKitGTK development packages. App bundles, signing and notarization are not set up.

## Tests

```sh
cd desktop
go test ./...
```

The status texts, settings, the secret store wrapper (on an in-memory mock) and the copy (against the fake
service: one way, skips unchanged files, encodes names the service rejects) are tested. With
`SBERDISK_LIVE_COPY=1` and `SBERDISK_COOKIE`, `TestCopyLive` copies a small folder to `/rclone-test/tray-copy-*`
on the live service.
