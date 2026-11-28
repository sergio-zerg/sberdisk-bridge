//go:build !unix

package drive

// isMounted cannot tell here, so an unmount error is taken at its word.
func isMounted(string) bool { return true }
