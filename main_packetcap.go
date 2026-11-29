//go:build !ssh_only
// +build !ssh_only

package main

import "github.com/ys-ll/uniterm/backend/packetcap"

func servePacketcapWorker(args []string) bool {
	return packetcap.ServeWorker(args)
}
