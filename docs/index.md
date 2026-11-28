---
title: sberdisk-bridge — SberDisk as a folder on your Mac
description: Unofficial open-source tools for SberDisk — a macOS menu bar app, an rclone backend with encryption, an MCP server for AI agents and a Go library.
hero: true
---

<section class="hero">
  <div>
    <h1>Your SberDisk as a plain folder</h1>
    <p class="lead">Unofficial open-source tools: a macOS menu bar app, an rclone backend with encryption, an MCP server for AI agents and a Go library.</p>
    <div class="actions">
      <a class="btn primary" href="https://github.com/sergio-zerg/sberdisk-bridge/releases/latest/download/SberDisk-Bridge-macos.zip">Download for macOS</a>
      <a class="btn" href="#install">Install</a>
      <a class="btn" href="https://github.com/sergio-zerg/sberdisk-bridge">Source on GitHub</a>
    </div>
    <span class="badge">alpha · not affiliated with Sberbank</span>
  </div>
  <img src="{{ '/cover.png' | relative_url }}" alt="sberdisk-bridge" width="1280" height="640">
</section>

## What's inside

<div class="cards">
  <div class="card">
    <div class="tag">macOS</div>
    <h3>Menu bar app</h3>
    <p>Sign in on the SberDisk site in the app's window and click "Открыть СберДиск" (Open SberDisk): the disk shows up in Finder as the folder <code>~/SberDisk</code>. Drop files in — the menu says they are uploading, then that all files are on SberDisk ✓.</p>
    <a href="{{ '/desktop.html' | relative_url }}">More →</a>
  </div>
  <div class="card">
    <div class="tag">rclone</div>
    <h3>Sync and encryption</h3>
    <p>An rclone backend: <code>sync</code>, <code>copy</code>, <code>mount</code> and <code>crypt</code> encryption. Passes rclone's standard backend tests against the live service.</p>
    <a href="{{ '/rclone.html' | relative_url }}">More →</a>
  </div>
  <div class="card">
    <div class="tag">AI agents</div>
    <h3>MCP server</h3>
    <p>Claude, Cursor and other MCP clients read files, upload and create folders on your SberDisk. Deleting and renaming only when you turn them on with a flag.</p>
    <a href="{{ '/mcp.html' | relative_url }}">More →</a>
  </div>
  <div class="card">
    <div class="tag">Go</div>
    <h3>CLI and library</h3>
    <p><code>sberdisk ls / get / put / mkdir / trash</code> in the terminal and the <code>pkg/sberdisk</code> package for your own programs.</p>
    <a href="{{ '/api.html' | relative_url }}">API notes →</a>
  </div>
</div>

## Principles

<div class="principles">
  <div><strong>Local only</strong>Your session and files go nowhere but SberDisk itself. The project has no cloud of its own.</div>
  <div><strong>No passwords</strong>You sign in on the SberDisk site yourself. The app keeps only the session, in the Keychain.</div>
  <div><strong>Gentle on the service</strong>At most 4 requests a second; the quota is checked every 10 minutes.</div>
  <div><strong>Safe defaults</strong>Deleting moves to SberDisk's trash, which keeps files for 30 days.</div>
</div>

## Install {#install}

**Menu bar app (macOS):** [download SberDisk-Bridge-macos.zip](https://github.com/sergio-zerg/sberdisk-bridge/releases/latest/download/SberDisk-Bridge-macos.zip) (Apple Silicon and Intel, macOS 12+), unzip it and move it to Applications. The app is not signed by Apple: on the first start macOS stops it — open **System Settings → Privacy & Security** and click **Open Anyway**. This is needed once.

Or build it yourself — you need [Go 1.26+](https://go.dev/dl/) and the Xcode Command Line Tools (`xcode-select --install`):

```sh
git clone https://github.com/sergio-zerg/sberdisk-bridge
cd sberdisk-bridge/desktop
scripts/bundle-macos.sh                       # → dist/SberDisk Bridge.app
cp -R "dist/SberDisk Bridge.app" ~/Applications/
open ~/Applications/"SberDisk Bridge.app"
```

<ol class="steps">
  <li>A folder-with-a-cloud icon appears in the menu bar. Click it → "Войти в СберДиск…" (Sign in) and sign in on the site.</li>
  <li>"Открыть СберДиск" (Open SberDisk) — the disk opens in Finder as a folder, and the icon turns bright.</li>
  <li>Work with files as usual. "Отключить СберДиск" (Eject) waits until everything is uploaded.</li>
</ol>

The app's menu is in Russian, like SberDisk itself. Built on your own Mac, it starts right away.

**MCP server and CLI:**

```sh
brew install --cask sergio-zerg/tap/sberdisk            # macOS: sberdisk and sberdisk-mcp
brew install --cask sergio-zerg/tap/rclone-sberdisk     # macOS: rclone with the SberDisk backend
```

Linux and Windows: archives in the [latest release](https://github.com/sergio-zerg/sberdisk-bridge/releases/latest). Or build with Go:

```sh
go install github.com/sergio-zerg/sberdisk-bridge/cmd/sberdisk-mcp@latest
go install github.com/sergio-zerg/sberdisk-bridge/cmd/sberdisk@latest
```

Connecting it to Claude Desktop, Cursor and others: see the [MCP guide](mcp.md). The rclone backend: see the [rclone guide](rclone.md).

## Limitations

- Alpha. The service does not publish its API, and it may change without notice.
- Signing in from the app works on macOS only so far; on Windows and Linux use rclone, the MCP server and the CLI.
- A file is uploaded whole in one request: the service has no resumable uploads.

Found a bug or have an idea — [open an issue](https://github.com/sergio-zerg/sberdisk-bridge/issues/new/choose). [Roadmap](https://github.com/sergio-zerg/sberdisk-bridge/blob/main/ROADMAP.md).
