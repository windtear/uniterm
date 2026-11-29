//go:build !ssh_only
// +build !ssh_only

package main

import (
	"fmt"

	"github.com/ys-ll/uniterm/backend/log"
	"time"

	"github.com/ys-ll/uniterm/backend/sync"
)

// syncableStores assembles the config-exchange registry handed to the sync
// service. It lives in app.go because this is the only package that imports
// both backend/sync and backend/store — the concrete stores satisfy
// sync.SyncableStore structurally, so neither package needs to import the
// other (sync → store would cycle through credentials). A store that failed
// to init is skipped: sync then never exchanges that blob, instead of
// panicking on a nil receiver.
func (a *App) syncableStores() []sync.SyncableStore {
	stores := make([]sync.SyncableStore, 0, 8)
	if a.connectionStore != nil {
		stores = append(stores, a.connectionStore)
	}
	if a.identityStore != nil {
		stores = append(stores, a.identityStore)
	}
	if a.proxyStore != nil {
		stores = append(stores, a.proxyStore)
	}
	if a.aiConfigStore != nil {
		stores = append(stores, a.aiConfigStore)
	}
	if a.favoriteStore != nil {
		stores = append(stores, a.favoriteStore)
	}
	if a.quickCommandsStore != nil {
		stores = append(stores, a.quickCommandsStore)
	}
	if a.notesStore != nil {
		stores = append(stores, a.notesStore)
	}
	if a.tunnelStore != nil {
		stores = append(stores, a.tunnelStore)
	}
	if a.settingsStore != nil {
		stores = append(stores, a.settingsStore)
	}
	if a.skillsStore != nil {
		stores = append(stores, a.skillsStore)
	}
	if a.commandsStore != nil {
		stores = append(stores, a.commandsStore)
	}
	if a.mcpClientStore != nil {
		stores = append(stores, a.mcpClientStore)
	}
	return stores
}

// reloadStoresAfterSync reloads every store a sync pull may have rewritten
// and emits events so the frontend refreshes without a restart.
func (a *App) reloadStoresAfterSync() {
	if a.connectionStore != nil {
		if data, err := a.connectionStore.Load(); err == nil {
			a.emit("store:connections:changed", data)
		}
	}
	if a.settingsStore != nil {
		if settings, err := a.settingsStore.Load(); err == nil {
			a.emit("store:settings:changed", settings)
		}
	}
	if a.aiConfigStore != nil {
		if cfg, err := a.aiConfigStore.Load(); err == nil {
			a.emit("store:ai:changed", cfg)
		}
	}
	if a.quickCommandsStore != nil {
		if data, err := a.quickCommandsStore.Load(); err == nil {
			a.emit("store:quickCommands:changed", data)
		}
	}
	if a.notesStore != nil {
		if data, err := a.notesStore.Load(); err == nil {
			a.emit("store:notes:changed", data)
		}
	}
	if a.identityStore != nil {
		if data, err := a.identityStore.Load(); err == nil {
			a.emit("store:identities:changed", data)
		}
	}
	if a.proxyStore != nil {
		if data, err := a.proxyStore.Load(); err == nil {
			a.emit("store:proxies:changed", data)
		}
	}
	if a.favoriteStore != nil {
		if data, err := a.favoriteStore.Load(); err == nil {
			a.emit("store:favorites:changed", data)
		}
	}
	if a.tunnelStore != nil {
		if data, err := a.tunnelStore.Load(); err == nil {
			a.emit("store:tunnels:changed", data)
		}
	}
	if a.skillsStore != nil {
		a.emit("store:skills:changed", nil)
	}
	if a.commandsStore != nil {
		a.emit("store:commands:changed", nil)
	}
	a.reloadMCPClientsAfterSync()
}

func (a *App) triggerAutoSync() {
	if a.syncService == nil || !a.syncService.IsAutoSyncEnabled() {
		return
	}
	go func() {
		result, err := a.syncService.Sync()
		if err != nil {
			log.Writef("Auto-sync failed: %v", err)
		} else if result.Direction == sync.SyncConflict {
			a.emit("sync:conflict", map[string]interface{}{
				"localTime":  result.Conflict.LocalTime.Format(time.RFC3339),
				"remoteTime": result.Conflict.RemoteTime.Format(time.RFC3339),
			})
		}
		if err == nil && result.Direction == sync.SyncPull {
			a.reloadStoresAfterSync()
		}
		a.emit("sync:completed")
	}()
}

// waitSyncReady briefly blocks on the async NewSyncService's Ready()
// channel so callers that arrive during the ~ms-scale startup window
// don't fail with "sync service not initialized" (F-407). Returns
// true once ready, false on timeout.
func (a *App) waitSyncReady(timeout time.Duration) bool {
	if a.syncService == nil {
		return false
	}
	select {
	case <-a.syncService.Ready():
		return true
	case <-time.After(timeout):
		return false
	}
}

func (a *App) SyncGetConfig() (sync.SyncConfig, error) {
	if a.syncService == nil {
		return sync.SyncConfig{}, fmt.Errorf("sync service not initialized")
	}
	if !a.waitSyncReady(time.Second) {
		return sync.SyncConfig{}, fmt.Errorf("sync service still initializing")
	}
	return a.syncService.GetConfig()
}

// SyncSaveConfig saves the sync configuration.
func (a *App) SyncSaveConfig(config sync.SyncConfig, token string) error {
	if a.syncService == nil {
		return fmt.Errorf("sync service not initialized")
	}
	if !a.waitSyncReady(time.Second) {
		return fmt.Errorf("sync service still initializing")
	}
	return a.syncService.SaveConfig(config, token)
}

// SyncNow runs an immediate sync.
func (a *App) SyncNow() (*sync.SyncResult, error) {
	if a.syncService == nil {
		return nil, fmt.Errorf("sync service not initialized")
	}
	if !a.waitSyncReady(time.Second) {
		return nil, fmt.Errorf("sync service still initializing")
	}
	result, err := a.syncService.Sync()
	if err != nil {
		return nil, err
	}
	if result.Direction == sync.SyncConflict {
		a.emit("sync:conflict", map[string]interface{}{
			"localTime":  result.Conflict.LocalTime.Format(time.RFC3339),
			"remoteTime": result.Conflict.RemoteTime.Format(time.RFC3339),
		})
	}
	if result.Direction == sync.SyncPull {
		a.reloadStoresAfterSync()
	}
	a.emit("sync:completed")
	return result, nil
}

// SyncResolveConflict resolves a sync conflict.
func (a *App) SyncResolveConflict(useLocal bool) (*sync.SyncResult, error) {
	if a.syncService == nil {
		return nil, fmt.Errorf("sync service not initialized")
	}
	if !a.waitSyncReady(time.Second) {
		return nil, fmt.Errorf("sync service still initializing")
	}
	result, err := a.syncService.ResolveConflict(useLocal)
	if err != nil {
		return nil, err
	}
	if result.Direction == sync.SyncPull {
		a.reloadStoresAfterSync()
	}
	return result, nil
}

// SyncTestConnection tests the repository connection.
func (a *App) SyncTestConnection() error {
	if a.syncService == nil {
		return fmt.Errorf("sync service not initialized")
	}
	if !a.waitSyncReady(time.Second) {
		return fmt.Errorf("sync service still initializing")
	}
	return a.syncService.TestConnection()
}

// SyncConfigureRepo sets up a new or existing sync repository.
func (a *App) SyncConfigureRepo(repoURL, username, token, masterPassword string) (*sync.SyncResult, error) {
	if a.syncService == nil {
		return nil, fmt.Errorf("sync service not initialized")
	}
	if !a.waitSyncReady(time.Second) {
		return nil, fmt.Errorf("sync service still initializing")
	}
	result, err := a.syncService.ConfigureRepo(repoURL, username, token, masterPassword)
	if err == nil {
		a.reloadStoresAfterSync()
		a.emit("sync:completed")
	}
	return result, err
}

// SyncTestRemote probes a snapshot remote with form-provided values
// (the add-repo dialog's test-connection button), without saving anything.
func (a *App) SyncTestRemote(backend string, remote sync.RemoteConfig, secret string) error {
	if a.syncService == nil {
		return fmt.Errorf("sync service not initialized")
	}
	if !a.waitSyncReady(time.Second) {
		return fmt.Errorf("sync service still initializing")
	}
	return a.syncService.TestRemote(backend, remote, secret)
}

// SyncConfigureRemote configures a snapshot remote (webdav/sftp/s3/smb)
// as the sync backend.
func (a *App) SyncConfigureRemote(backend string, remote sync.RemoteConfig, secret, masterPassword string) (*sync.SyncResult, error) {
	if a.syncService == nil {
		return nil, fmt.Errorf("sync service not initialized")
	}
	if !a.waitSyncReady(time.Second) {
		return nil, fmt.Errorf("sync service still initializing")
	}
	result, err := a.syncService.ConfigureRepoRemote(backend, remote, secret, masterPassword)
	if err == nil {
		a.reloadStoresAfterSync()
		a.emit("sync:completed")
	}
	return result, err
}

// SyncChangePassword re-encrypts synced files with a new master password.
func (a *App) SyncChangePassword(oldPassword, newPassword string) error {
	if a.syncService == nil {
		return fmt.Errorf("sync service not initialized")
	}
	if !a.waitSyncReady(time.Second) {
		return fmt.Errorf("sync service still initializing")
	}
	return a.syncService.ChangePassword(oldPassword, newPassword)
}

// SyncVerifyPassword verifies the given password can decrypt the repo config.
func (a *App) SyncVerifyPassword(password, username, token string) error {
	if a.syncService == nil {
		return fmt.Errorf("sync service not initialized")
	}
	if !a.waitSyncReady(time.Second) {
		return fmt.Errorf("sync service still initializing")
	}
	return a.syncService.VerifySyncPassword(password, username, token)
}

// SyncUpdateRemotePassword swaps the snapshot remote credential only. The
// server,
// remote folder and username are display-only in the edit dialog —
// changing the sync target must go through delete + re-configure.
func (a *App) SyncUpdateRemotePassword(secret, masterPassword string) error {
	if a.syncService == nil {
		return fmt.Errorf("sync service not initialized")
	}
	if !a.waitSyncReady(time.Second) {
		return fmt.Errorf("sync service still initializing")
	}
	return a.syncService.UpdateRemotePassword(secret, masterPassword)
}

// SyncDeleteRepo removes the sync repository configuration.
func (a *App) SyncDeleteRepo() error {
	if a.syncService == nil {
		return fmt.Errorf("sync service not initialized")
	}
	if !a.waitSyncReady(time.Second) {
		return fmt.Errorf("sync service still initializing")
	}
	return a.syncService.DeleteRepo()
}

func (a *App) initSyncService(dataDir string) {
	syncSvc, err := sync.NewSyncService(dataDir)
	if err != nil {
		log.Writef("Failed to create sync service: %v", err)
		a.sendStartupErr(fmt.Errorf("sync service: %w", err))
		return
	}
	a.syncService = syncSvc
	syncSvc.SetPasswordStore(a.credentialStore)
	if serverMode && a.credentialStore != nil {
		a.syncSecrets = newFileSecretStore(dataDir, a.credentialStore)
		syncSvc.SetSecretBackend(a.syncSecrets)
	}
	syncSvc.SetStores(a.syncableStores())
	if syncSvc.IsAutoSyncEnabled() {
		go func() {
			result, err := syncSvc.Sync()
			if err != nil {
				log.Writef("Auto-sync on startup failed: %v", err)
			} else if result.Direction == sync.SyncConflict {
				a.emit("sync:conflict", map[string]interface{}{
					"localTime":  result.Conflict.LocalTime.Format(time.RFC3339),
					"remoteTime": result.Conflict.RemoteTime.Format(time.RFC3339),
				})
			}
			if err == nil && result.Direction == sync.SyncPull {
				a.reloadStoresAfterSync()
			}
			a.emit("sync:completed")
		}()
	}
}
