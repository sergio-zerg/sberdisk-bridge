//go:build !unix && !cmount

package drive

// Supported is false: on Windows build with -tags cmount (WinFsp) to mount.
const Supported = false

const mountMethod = ""
