//go:build ssh_only
// +build ssh_only

package main

type optionalManagers struct{}

func newOptionalManagers() *optionalManagers { return nil }
