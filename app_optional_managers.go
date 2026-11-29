//go:build !ssh_only
// +build !ssh_only

package main

import (
	"github.com/ys-ll/uniterm/backend/container"
	"github.com/ys-ll/uniterm/backend/firewall"
	"github.com/ys-ll/uniterm/backend/k8s"
	"github.com/ys-ll/uniterm/backend/localsrv"
	"github.com/ys-ll/uniterm/backend/netscan"
	"github.com/ys-ll/uniterm/backend/packetcap"
)

type optionalManagers struct {
	k8sManager       *k8s.Manager
	netscanManager   *netscan.Manager
	packetcapManager *packetcap.Manager
	firewallManager  *firewall.Manager
	localsrvManager  *localsrv.Manager
	containerManager *container.Manager
}

func newOptionalManagers() *optionalManagers {
	return &optionalManagers{
		k8sManager:       k8s.NewManager(),
		netscanManager:   netscan.NewManager(),
		packetcapManager: packetcap.NewManager(),
		firewallManager:  firewall.NewManager(),
		localsrvManager:  localsrv.NewManager(),
		containerManager: container.NewManager(),
	}
}
