//go:build ssh_only
// +build ssh_only

package main

import (
	"errors"

	"github.com/ys-ll/uniterm/backend/session"
)

var errOptionalFeature = errors.New("optional feature disabled in ssh-only build")

type ClipboardFileInfo struct {
	ID           string `json:"id,omitempty"`
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	LastModified int64  `json:"lastModified"`
}

func (a *App) closeRDPKeyboard() {}
func (a *App) createContainerFileSession(config session.ConnectionConfig) (*session.SessionInfo, error) {
	return nil, errOptionalFeature
}

func init() {
	// Reserved for ssh-only stubs; clink/local terminal profile setup remains
	// available as a harmless setter when the local session files are excluded.
	_ = session.SetClinkProfileDir
}

func (a *App) autotestUpdate() {}
