//go:build darwin

package tempest

import "syscall"

// On macOS (as on the other BSDs) SO_REUSEADDR alone does not let two UDP
// sockets bind the same unicast address and port; that needs SO_REUSEPORT on
// every socket sharing it. Linux allows it with SO_REUSEADDR, so this is a
// no-op there (see reuse_other.go).
func setReusePort(fd int) error {
	return syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_REUSEPORT, 1)
}
