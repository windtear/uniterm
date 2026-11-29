//go:build ssh_only
// +build ssh_only

package main

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/ys-ll/uniterm/backend/session"
)

var errOptionalFeature = errors.New("optional feature disabled in ssh-only build")

type ClipboardFileInfo struct {
	ID           string `json:"id,omitempty"`
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	LastModified int64  `json:"lastModified"`
}

type mcpApprovalVerdict struct{}
type sessionCapture struct{}
type mcpRegistryStub struct{}
type mcpTransferOutcome struct{}

func (a *App) mcpDispatchTransferEvent(payload map[string]any) {}
func (a *App) StartMCP() error                                 { return nil }
func (a *App) StartMCPClient()                                 {}
func (a *App) closeRDPKeyboard()                               {}
func (a *App) reloadMCPClientsAfterSync()                      {}
func (a *App) createContainerFileSession(config session.ConnectionConfig) (*session.SessionInfo, error) {
	return nil, errOptionalFeature
}
func (a *App) sessionCaptureFor(s session.Session) *sessionCapture { return nil }
func (a *App) removeCapture(sessionID string)                      {}
func (a *App) jobRegistry() *mcpRegistryStub                       { return nil }
func llmProxy(req *http.Request) (*url.URL, error)                 { return nil, nil }

func init() {
	// Reserved for ssh-only stubs; clink/local terminal profile setup remains
	// available as a harmless setter when the local session files are excluded.
	_ = session.SetClinkProfileDir
}

func (a *App) autotestUpdate() {}
