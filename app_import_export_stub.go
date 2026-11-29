//go:build ssh_only
// +build ssh_only

package main

import "github.com/ys-ll/uniterm/backend/session"

func (a *App) ExportConnections(destPath, password string) error {
	return errOptionalFeature
}

func (a *App) ExportConnectionsData(password string) (string, error) {
	return "", errOptionalFeature
}

type importResult struct {
	Groups      []session.ConnectionGroup  `json:"groups"`
	Connections []session.ConnectionConfig `json:"connections"`
	Warnings    []string                   `json:"warnings"`
}

func (a *App) ParseImportFile(format, srcPath, password string) (*importResult, error) {
	return nil, errOptionalFeature
}

func (a *App) ApplyImport(data session.ConnectionStoreData) error {
	return errOptionalFeature
}
