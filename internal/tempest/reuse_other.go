//go:build !darwin

package tempest

// setReusePort is a no-op: on Linux SO_REUSEADDR is enough for several UDP
// sockets to share a port. See reuse_darwin.go.
func setReusePort(int) error { return nil }
