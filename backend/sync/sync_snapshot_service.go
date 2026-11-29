//go:build !ssh_only
// +build !ssh_only

package sync

import (
	"fmt"
	"io"

	"github.com/ys-ll/uniterm/backend/session"
)

// newRemoteBackend builds the backend for a snapshot sync: one dedicated
// session per call (never the user's interactive one, never via the
// SessionManager), wrapped in the shared snapshot engine. The sessionFS
// provider parameters exist for tests; production passes the real
// constructors.
func (s *SyncService) newRemoteBackend(backend string, remote RemoteConfig, secret string, files []string) (SnapshotBackend, error) {
	switch backend {
	case "webdav", "":
		return newOptionalWebDAVBackend(remote, secret, files)
	case "sftp":
		return newSFTPBackend(remote, secret, files, func() sessionFS { return session.NewSFTPSession("sync-sftp") })
	case "s3":
		return newOptionalS3Backend(remote, secret, files)
	case "smb":
		return newOptionalSMBBackend(remote, secret, files)
	default:
		return nil, fmt.Errorf("sync: unsupported backend %q", backend)
	}
}

// snapshotConfigured reports whether config carries a usable snapshot
// remote for its backend: webdav/sftp/smb need Server, s3 needs both
// Server (endpoint) and Bucket.
func snapshotConfigured(config SyncConfig) bool {
	switch config.Backend {
	case "webdav", "sftp", "smb":
		return config.Remote.Server != ""
	case "s3":
		return config.Remote.Server != "" && config.Remote.Bucket != ""
	default:
		return false
	}
}

// closeBackend disconnects a session-built remote backend. The session
// constructors dial eagerly and hold an open connection (SSH/SMB), so
// every call site that builds one through newRemoteBackend must defer
// this.
func closeBackend(b SnapshotBackend) {
	if c, ok := b.(io.Closer); ok {
		_ = c.Close()
	}
}
