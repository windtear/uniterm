//go:build ssh_only
// +build ssh_only

package session

import "fmt"

func optionalCreate(sessionType string, config ConnectionConfig) (Session, error) {
	return nil, fmt.Errorf("unsupported session type: %s", sessionType)
}
