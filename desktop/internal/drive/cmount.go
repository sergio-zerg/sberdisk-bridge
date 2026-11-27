//go:build cmount

package drive

import _ "github.com/rclone/rclone/cmd/cmount" // registers the cgofuse mount

// Supported is true: this build mounts with cgofuse.
const Supported = true

const mountMethod = "cmount"
