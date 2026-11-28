//go:build !darwin

package drive

// osUnmount is used on macOS only; elsewhere rclone's own unmount runs.
func osUnmount(string, bool) error { return errNoOwnUnmount }

func forceUnmount(string) error { return errNoOwnUnmount }
