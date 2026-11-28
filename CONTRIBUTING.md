**English** | [Русский](CONTRIBUTING.ru.md)

# Contributing

Thanks for taking the time. This is a small, unofficial project; issues, ideas and pull requests are welcome.

- **Bugs and feature requests** — [Issues](https://github.com/sergio-zerg/sberdisk-bridge/issues/new/choose) (the forms ask for what we need).
- **Questions, ideas, how you use it** — [Discussions](https://github.com/sergio-zerg/sberdisk-bridge/discussions).
- **Vulnerabilities** — never in public, see [SECURITY.md](SECURITY.md).

## Never share your session

`SBERDISK_COOKIE` and the Keychain item `sberdisk-bridge` give full access to a SberDisk account. Do not paste them into
issues, pull requests, logs, test fixtures or commits. Tests run against the in-memory fake (`internal/fakedisk`) by
default; anything live is opt-in (see below).

## Layout

The repository has three Go modules:

| Module | What | Path |
| --- | --- | --- |
| `github.com/sergio-zerg/sberdisk-bridge` | library `pkg/sberdisk`, CLI `cmd/sberdisk`, MCP server `cmd/sberdisk-mcp`, fake service `internal/fakedisk` | `/` |
| `…/rclone` | rclone backend and `rclone-sberdisk` | `rclone/` |
| `…/desktop` | tray app `sberdisk-tray` (Wails v3) | `desktop/` |

Go 1.26 or newer. The tray app on macOS needs the Xcode command line tools (cgo, WebKit); Windows builds without cgo.

## Build and test

```sh
make test lint                    # root module: tests with -race, golangci-lint
(cd rclone && go test -race ./...)  # rclone fstests on the fake service, plain and crypt
(cd desktop && go test -race ./...) # tray app
./scripts/check-docs-i18n.sh      # every doc has an English and a Russian version
```

CI runs the same on Linux, macOS and Windows, plus golangci-lint, govulncheck and the docs check.

### Live tests (opt-in)

Only against your own account, in a test folder, with gentle load:

- rclone: `RCLONE_TEST_REAL=1` and a configured `TestSberDisk:` remote (and `TestSberDiskCrypt:` for crypt) — see [docs/rclone.md](docs/rclone.md).
- tray mount: `SBERDISK_LIVE_MOUNT=1` with `SBERDISK_COOKIE` in the environment.

Write down in the pull request what you checked live and when: the service's API is undocumented and changes without notice.

## Pull requests

- One topic per pull request; tests for new behaviour; `make lint` clean.
- Commit titles in the [Conventional Commits](https://www.conventionalcommits.org) style: `feat:`, `fix:`, `docs:`, `ci:`, `build(deps):` — they become the release notes.
- **Docs in two languages.** Every `*.md` has a `*.ru.md` pair (and vice versa); `scripts/check-docs-i18n.sh` checks it. Update [CHANGELOG.md](CHANGELOG.md) under *Unreleased* for user-visible changes.
- Requests go only to `*.sberdisk.ru`; no telemetry, no other hosts.
- Changes are merged by the maintainer after CI is green.

## License

By contributing you agree that your contribution is licensed under the [MIT License](LICENSE).
