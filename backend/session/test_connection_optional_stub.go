//go:build ssh_only
// +build ssh_only

package session

import "fmt"

func optionalProbeConnection(config ConnectionConfig) (string, error) {
	return "", fmt.Errorf("connection type %q does not support connection testing", config.Type)
}
