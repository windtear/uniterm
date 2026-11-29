//go:build !ssh_only
// +build !ssh_only

package session

import "fmt"

func optionalCreate(sessionType string, config ConnectionConfig) (Session, error) {
	var s Session
	switch sessionType {

	case "rdp":
		s = NewRDPSession(config.ID)

	case "vnc":
		s = NewVNCSession(config.ID)

	case "wsl-file":
		s = NewWSLFileSession(config.ID)

	case "local-file":
		s = NewLocalFileSession(config.ID)

	case "database":
		s = NewDatabaseSession(config.ID)

	case "monitor":
		s = NewMonitorSession(config.ID)

	case "telnet":
		s = NewTelnetSession(config.ID)

	case "mosh":
		s = NewMoshSession(config.ID)

	case "spice":
		s = NewSPICESession(config.ID)

	case "ftp":
		s = NewFTPSession(config.ID)

	case "smb":
		s = NewSMBSession(config.ID)

	case "webdav":
		s = NewWebDAVSession(config.ID)

	case "s3":
		s = NewS3Session(config.ID)

	case "serial":
		s = NewSerialSession(config.ID)

	case "tcp":
		s = NewTCPSession(config.ID)

	case "redis":
		s = NewRedisSession(config.ID)

	case "mongodb":
		s = NewMongoSession(config.ID)

	case "elasticsearch":
		s = NewElasticsearchSession(config.ID)

	// OpenSearch shares the Elasticsearch REST surface; the same session
	// implementation serves both.
	case "opensearch":
		s = NewElasticsearchSession(config.ID)

	case "x11-desktop":
		s = NewX11DesktopSession(config.ID)

	default:
		return nil, fmt.Errorf("unsupported session type: %s", sessionType)
	}
	return s, nil
}
