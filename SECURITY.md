**English** | [Русский](SECURITY.ru.md)

# Security

## Reporting a vulnerability

Report privately: **Security → [Report a vulnerability](https://github.com/sergio-zerg/sberdisk-bridge/security/advisories/new)**. Do not open a public issue, and never include a working cookie or password — a description and steps are enough.

This is a one-maintainer hobby project. We aim to acknowledge a report within 7 days and to agree a fix and disclosure date with you; there is no bug bounty.

**In scope:** this repository's code — the library, CLI, MCP server, rclone backend, tray app, their releases and the build scripts.
**Not in scope:** the SberDisk service itself (`*.sberdisk.ru`) and Sber ID. Report those to the service operator, not here; please do not test the service beyond your own account.

## Supported versions

Only the latest release gets fixes. The project is in alpha (0.x).

## How the tools handle your session

- The session is a browser **cookie** that gives full access to your disk until it expires. Log out in the browser to revoke it.
- Where it is kept: the tray app saves it in the system secret store (Keychain on macOS, item `sberdisk-bridge`); the CLI and the MCP server read it from `SBERDISK_COOKIE`, a file passed with `-cookie-file` (keep it `chmod 600`), or that Keychain item with `-cookie-keyring`. The app never sees your password: you sign in on the service's own page.
- Requests go only to `apigw.sberdisk.ru`, `upload.sberdisk.ru` and the service's web origin — no telemetry, no other hosts.
- The tray app's log (`~/Library/Logs/sberdisk-bridge/tray.log` on macOS) does not contain the cookie. Still look through a log before sharing it.
- **MCP server:** an AI agent can act on your disk. Limit it with `-root` (one folder), `-read-only`, and size limits; deleting (`trash`) and renaming are off unless you pass `-allow-destructive`.
- **Releases:** the macOS app is not signed by Apple (ad-hoc signature). Check the archive against the `.sha256` file published with each release.
