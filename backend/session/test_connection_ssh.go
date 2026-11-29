package session

import (
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// ProbeConnection dispatches SSH-family connectivity probes. Optional protocol
// probes live in test_connection_optional.go under the !ssh_only build tag.
func ProbeConnection(config ConnectionConfig) (string, error) {
	switch config.Type {
	case "ssh":
		return probeSSH(config)
	case "sftp":
		return probeSFTP(config)
	case "scp":
		return probeSCP(config)
	case "local", "wsl":
		return probeLocalTerminal(config)
	default:
		return optionalProbeConnection(config)
	}
}

func probeSSH(config ConnectionConfig) (string, error) {
	// Non-interactive: keyboard-interactive challenges are rejected so a test
	// can never block waiting for typed input in a modal dialog.
	kb := func(user, instruction string, questions []string, echos []bool) ([]string, error) {
		return nil, fmt.Errorf("interactive auth not allowed during connection test")
	}
	addr := net.JoinHostPort(config.Host, strconv.Itoa(config.Port))
	newConfig := func(challenge ssh.KeyboardInteractiveChallenge) sshClientConfigFactory {
		return func() (*ssh.ClientConfig, func(), error) {
			authMethods, cleanup, err := makeSSHAuthMethodsForAttempt(config, challenge)
			if err != nil {
				return nil, nil, err
			}
			return &ssh.ClientConfig{User: config.User, Auth: authMethods, Timeout: 15 * time.Second, HostKeyCallback: ssh.InsecureIgnoreHostKey()}, cleanup, nil
		}
	}
	// Honor a materialized proxy (set by App.materializeProxy) on the first hop,
	// mirroring the terminal session's dial path.
	var keyboardConfig sshClientConfigFactory
	if config.AuthType != "kerberos" {
		keyboardConfig = newConfig(kb)
	}
	sets, err := resolveSSHDialAlgorithms(config.SSHAlgorithms)
	if err != nil {
		return "", err
	}
	client, err := dialSSHWithAuthRetry(addr, sets, newConfig(nil), keyboardConfig, func() (net.Conn, error) {
		return dialFirstHop(addr, config.Proxy)
	})
	if err != nil {
		return "", fmt.Errorf("ssh: %w", err)
	}
	defer client.Close()
	return fmt.Sprintf("ssh: connected as %s@%s:%d", config.User, config.Host, config.Port), nil
}

func probeSFTP(config ConnectionConfig) (string, error) {
	kb := func(user, instruction string, questions []string, echos []bool) ([]string, error) {
		return nil, fmt.Errorf("interactive auth not allowed during connection test")
	}
	addr := net.JoinHostPort(config.Host, strconv.Itoa(config.Port))
	newConfig := func(challenge ssh.KeyboardInteractiveChallenge) sshClientConfigFactory {
		return func() (*ssh.ClientConfig, func(), error) {
			authMethods, cleanup, err := makeSSHAuthMethodsForAttempt(config, challenge)
			if err != nil {
				return nil, nil, err
			}
			return &ssh.ClientConfig{User: config.User, Auth: authMethods, Timeout: 15 * time.Second, HostKeyCallback: ssh.InsecureIgnoreHostKey()}, cleanup, nil
		}
	}
	var keyboardConfig sshClientConfigFactory
	if config.AuthType != "kerberos" {
		keyboardConfig = newConfig(kb)
	}
	sets, err := resolveSSHDialAlgorithms(config.SSHAlgorithms)
	if err != nil {
		return "", err
	}
	client, err := dialSSHWithAuthRetry(addr, sets, newConfig(nil), keyboardConfig, func() (net.Conn, error) {
		return dialFirstHop(addr, config.Proxy)
	})
	if err != nil {
		return "", fmt.Errorf("sftp: %w", err)
	}
	defer client.Close()
	sc, err := sftp.NewClient(client)
	if err != nil {
		return "", fmt.Errorf("sftp: %w", err)
	}
	_ = sc.Close()
	return fmt.Sprintf("sftp: connected as %s@%s:%d", config.User, config.Host, config.Port), nil
}

func probeSCP(config ConnectionConfig) (string, error) {
	kb := func(user, instruction string, questions []string, echos []bool) ([]string, error) {
		return nil, fmt.Errorf("interactive auth not allowed during connection test")
	}
	addr := net.JoinHostPort(config.Host, strconv.Itoa(config.Port))
	newConfig := func(challenge ssh.KeyboardInteractiveChallenge) sshClientConfigFactory {
		return func() (*ssh.ClientConfig, func(), error) {
			authMethods, cleanup, err := makeSSHAuthMethodsForAttempt(config, challenge)
			if err != nil {
				return nil, nil, err
			}
			return &ssh.ClientConfig{User: config.User, Auth: authMethods, Timeout: 15 * time.Second, HostKeyCallback: ssh.InsecureIgnoreHostKey()}, cleanup, nil
		}
	}
	var keyboardConfig sshClientConfigFactory
	if config.AuthType != "kerberos" {
		keyboardConfig = newConfig(kb)
	}
	sets, err := resolveSSHDialAlgorithms(config.SSHAlgorithms)
	if err != nil {
		return "", err
	}
	client, err := dialSSHWithAuthRetry(addr, sets, newConfig(nil), keyboardConfig, func() (net.Conn, error) {
		return dialFirstHop(addr, config.Proxy)
	})
	if err != nil {
		return "", fmt.Errorf("scp: %w", err)
	}
	defer client.Close()
	sess, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("scp: exec channel: %w", err)
	}
	defer sess.Close()
	if _, err := sess.Output("pwd"); err != nil {
		return "", fmt.Errorf("scp: exec channel: %w", err)
	}
	return fmt.Sprintf("scp: connected as %s@%s:%d", config.User, config.Host, config.Port), nil
}

func probeLocalTerminal(config ConnectionConfig) (string, error) {
	return fmt.Sprintf("%s: local terminal ready", config.Type), nil
}
