//go:build ssh_only
// +build ssh_only

package main

import "github.com/ys-ll/uniterm/backend/sync"

func (a *App) initSyncService(dataDir string) {}

func (a *App) syncableStores() []sync.SyncableStore { return nil }

func (a *App) reloadStoresAfterSync() {}

func (a *App) triggerAutoSync() {}

func (a *App) SyncGetConfig() (sync.SyncConfig, error) {
	return sync.SyncConfig{}, errOptionalFeature
}

func (a *App) SyncSaveConfig(config sync.SyncConfig, token string) error {
	return errOptionalFeature
}

func (a *App) SyncNow() (*sync.SyncResult, error) {
	return nil, errOptionalFeature
}

func (a *App) SyncResolveConflict(useLocal bool) (*sync.SyncResult, error) {
	return nil, errOptionalFeature
}

func (a *App) SyncTestConnection() error { return errOptionalFeature }

func (a *App) SyncConfigureRepo(repoURL, username, token, masterPassword string) (*sync.SyncResult, error) {
	return nil, errOptionalFeature
}

func (a *App) SyncTestRemote(backend string, remote sync.RemoteConfig, secret string) error {
	return errOptionalFeature
}

func (a *App) SyncConfigureRemote(backend string, remote sync.RemoteConfig, secret, masterPassword string) (*sync.SyncResult, error) {
	return nil, errOptionalFeature
}

func (a *App) SyncChangePassword(oldPassword, newPassword string) error {
	return errOptionalFeature
}

func (a *App) SyncVerifyPassword(password, username, token string) error {
	return errOptionalFeature
}

func (a *App) SyncUpdateRemotePassword(secret, masterPassword string) error {
	return errOptionalFeature
}

func (a *App) SyncDeleteRepo() error { return errOptionalFeature }
