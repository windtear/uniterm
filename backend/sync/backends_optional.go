//go:build !ssh_only
// +build !ssh_only

package sync

import "github.com/ys-ll/uniterm/backend/session"

func newOptionalWebDAVBackend(remote RemoteConfig, secret string, files []string) (SnapshotBackend, error) {
	return newWebDAVSessionBackend(remote, secret, files, func() sessionFS { return session.NewWebDAVSession("sync-webdav") })
}

func newOptionalS3Backend(remote RemoteConfig, secret string, files []string) (SnapshotBackend, error) {
	return newS3Backend(remote, secret, files, func() sessionFS { return session.NewS3Session("sync-s3") })
}

func newOptionalSMBBackend(remote RemoteConfig, secret string, files []string) (SnapshotBackend, error) {
	return newSMBBackend(remote, secret, files, func() sessionFS { return session.NewSMBSession("sync-smb") })
}
