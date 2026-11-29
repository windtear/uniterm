//go:build !ssh_only && !windows && !linux && !darwin
// +build !ssh_only,!windows,!linux,!darwin

package update

import "fmt"

// applyPlatform fallback for unsupported platforms (never shipped).
func (m *Manager) applyPlatform(pend *PendingUpdate, onProgress func(Progress)) error {
	return fmt.Errorf("unsupported platform")
}
