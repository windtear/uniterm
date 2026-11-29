//go:build !ssh_only
// +build !ssh_only

package main

import (
	"encoding/base64"
	"fmt"
	"os"

	"github.com/ys-ll/uniterm/backend/importer"
	"github.com/ys-ll/uniterm/backend/session"
)

// ExportConnections writes the full store to destPath as a .utm file. Every
// identity-referencing connection is materialized first — the identity store
// itself is not exported, so the credentials travel inside the connections
// and the file never depends on this machine's identity store — and all
// manifest-declared secret fields are encrypted with password.
func (a *App) ExportConnections(destPath, password string) error {
	if a.connectionStore == nil {
		return fmt.Errorf("connection store not initialized")
	}
	data, err := a.connectionStore.Load()
	if err != nil {
		return err
	}
	resolve, err := a.identityResolver()
	if err != nil {
		return err
	}
	data, err = importer.MaterializeForExport(data, resolve)
	if err != nil {
		return err
	}
	out, err := importer.ExportUniterm(data, password)
	if err != nil {
		return err
	}
	return os.WriteFile(destPath, out, 0600)
}

// ExportConnectionsData renders the .utm archive in memory and returns it
// base64-encoded — the web-server-mode replacement for ExportConnections,
// which writes through a native save dialog the headless server build does
// not have (issue #1423). The browser turns the bytes into a download via
// saveBase64FileInBrowser.
func (a *App) ExportConnectionsData(password string) (string, error) {
	if a.connectionStore == nil {
		return "", fmt.Errorf("connection store not initialized")
	}
	data, err := a.connectionStore.Load()
	if err != nil {
		return "", err
	}
	resolve, err := a.identityResolver()
	if err != nil {
		return "", err
	}
	data, err = importer.MaterializeForExport(data, resolve)
	if err != nil {
		return "", err
	}
	out, err := importer.ExportUniterm(data, password)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(out), nil
}

// ParseImportFile parses a third-party or own-format file into an ImportResult
// with regenerated ids. It does not write to the store.
func (a *App) ParseImportFile(format, srcPath, password string) (*importer.ImportResult, error) {
	return importer.Parse(format, srcPath, importer.ParseOptions{Password: password})
}

// ApplyImport merges parsed connections into the existing store and saves,
// reusing existing groups by path. The saved result is broadcast via the
// existing store:connections:changed event.
func (a *App) ApplyImport(data session.ConnectionStoreData) error {
	if a.connectionStore == nil {
		return fmt.Errorf("connection store not initialized")
	}
	existing, err := a.connectionStore.Load()
	if err != nil {
		return err
	}
	merged := importer.MergeImported(existing, data)
	return a.SaveConnections(merged)
}
