**English** | [Русский](desktop.ru.md)

# Tray app (v0.4)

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
| Load | one quota request at start, then every 10 minutes or on "Обновить" (refresh) |
| **Copy a folder to SberDisk** — choose a local folder: the first copy starts at once; "Copy now" or every 30 minutes uploads new and changed files to `/sberdisk-tray/<folder name>` | ✅ one way: nothing is deleted on either side, local files are only read; a file of the same size counts as unchanged (the service keeps no hashes or modification times); one file at a time |
| **The disk as a folder** — "Подключить диск как папку" mounts the whole disk at `~/SberDisk` and opens it in Finder | ✅ macOS and Linux through rclone's NFS mount on localhost: no macFUSE or kernel extension needed. Written files go to a local cache and are uploaded a few seconds after they are closed; unmounting waits for them (up to 2 minutes), and anything left is uploaded at the next mount. Reads stream from the service; seeking in a large file re-reads it from the start (the service serves no ranges). Folder listings are cached for a minute |
| Own icon — a folder with a cloud — for light and dark menu bars and taskbars; **grey while the disk is not mounted** | ✅ `desktop/icons/`, drawn by `gen.py` (`uv run --with pillow gen.py`); not SberBank's logo or colors |
| Start at login — menu checkbox | ✅ macOS (a LaunchAgent in `~/Library/LaunchAgents`), Linux (`~/.config/autostart`); Windows not done yet |
| Log | `~/Library/Logs/sberdisk-bridge/tray.log` on macOS, the user cache folder elsewhere; no session values |
| Two-way sync, encryption | ❌ not done yet; two-way sync is not planned while the service keeps no hashes or modification times — changes of the same size could not be told apart |

The app never types or stores your password: you sign in on the SberDisk site yourself.

Settings (the chosen folder, automatic copy) are in `tray.json` in the user config folder (macOS:
`~/Library/Application Support/sberdisk-bridge/`), readable only by you; no secrets go there.

## Build

```sh
cd desktop
go build -o sberdisk-tray .   # macOS needs Xcode command line tools (cgo, WebKit)
```

### macOS app

```sh
cd desktop
scripts/bundle-macos.sh 0.4.0          # → dist/SberDisk Bridge.app (Apple Silicon + Intel)
cp -R "dist/SberDisk Bridge.app" ~/Applications/
```

The app is **not signed or notarized** (ad-hoc signature only). Built on your own Mac it starts as is; a
downloaded copy is stopped by macOS on the first start — right-click it in Finder and choose "Open". It has no
Dock icon: it lives in the menu bar. A new build may ask once for access to the `sberdisk-bridge` Keychain item.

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
