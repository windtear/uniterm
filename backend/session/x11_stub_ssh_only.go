//go:build ssh_only
// +build ssh_only

package session

import (
	"errors"

	"golang.org/x/crypto/ssh"
)

type x11Forwarder struct {
	onError func(string)
}

func ResolveSSHX11Display() string { return "" }

func startX11Forward(_ *ssh.Client, _ *ssh.Session, _, _ string) (*x11Forwarder, error) {
	return nil, nil
}

var errX11TrustedFallback = errors.New("x11: trusted mode (no MIT-MAGIC-COOKIE-1 in xauth)")


func CleanupSSHX11Server() {}

func (f *x11Forwarder) stop() {
	if f != nil {
		f.onError = nil
	}
}
