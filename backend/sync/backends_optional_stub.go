//go:build ssh_only
// +build ssh_only

package sync

import "errors"

var errOptionalSyncBackend = errors.New("optional sync backend disabled in ssh-only build")

func newOptionalWebDAVBackend(remote RemoteConfig, secret string, files []string) (SnapshotBackend, error) {
	return nil, errOptionalSyncBackend
}

func newOptionalS3Backend(remote RemoteConfig, secret string, files []string) (SnapshotBackend, error) {
	return nil, errOptionalSyncBackend
}

func newOptionalSMBBackend(remote RemoteConfig, secret string, files []string) (SnapshotBackend, error) {
	return nil, errOptionalSyncBackend
}
