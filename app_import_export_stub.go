//go:build ssh_only
// +build ssh_only

package main

import (
	"github.com/ys-ll/uniterm/backend/importer"
	"github.com/ys-ll/uniterm/backend/session"
)

func (a *App) ExportConnections(destPath, password string) error {
	return errOptionalFeature
}

func (a *App) ExportConnectionsData(password string) (string, error) {
	return "", errOptionalFeature
}

func (a *App) ParseImportFile(format, srcPath, password string) (*importer.ImportResult, error) {
	return nil, errOptionalFeature
}

func (a *App) ApplyImport(data session.ConnectionStoreData) error {
	return errOptionalFeature
}
