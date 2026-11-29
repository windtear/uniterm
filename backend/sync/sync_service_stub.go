//go:build ssh_only
// +build ssh_only

package sync

func snapshotConfigured(config SyncConfig) bool { return false }

func (s *SyncService) newRemoteBackend(backend string, remote RemoteConfig, secret string, files []string) (SnapshotBackend, error) {
	return nil, errOptionalSyncBackend
}

func closeBackend(b SnapshotBackend) {}

func (s *SyncService) syncSnapshot(b SnapshotBackend) (*SyncResult, error) {
	return nil, errOptionalSyncBackend
}

func (s *SyncService) resolveConflictSnapshot(b SnapshotBackend, useLocal bool) (*SyncResult, error) {
	return nil, errOptionalSyncBackend
}

func (s *SyncService) changePasswordSnapshot(oldPassword, newPassword string) error {
	return errOptionalSyncBackend
}
