//go:build !darwin

package main

// Reading the login web view's cookies is done only on macOS so far:
// on Windows (WebView2) and Linux (WebKitGTK) it is not written or checked
// yet. Sign-in then says so instead of pretending to work.
const webviewSupported = false

func webviewCookies(string) string { return "" }

func clearWebviewCookies(string) {}
