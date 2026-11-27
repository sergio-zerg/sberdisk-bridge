//go:build unix && !cmount

package drive

import _ "github.com/rclone/rclone/cmd/nfsmount" // registers the NFS mount

// Supported is true: rclone serves the disk over NFS on localhost and the
// system mounts it. No FUSE or kernel extension is needed.
const Supported = true

const mountMethod = "nfsmount"
