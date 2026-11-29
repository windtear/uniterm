//go:build !ssh_only
// +build !ssh_only

package main

func (a *App) wireOptionalManagers() {
	if a.optionalMgrs == nil {
		return
	}
	a.optionalMgrs.k8sManager.SetEventEmitter(func(name string, payload any) { a.emit(name, payload) })
	a.optionalMgrs.netscanManager.SetEventEmitter(func(name string, payload any) { a.emit(name, payload) })
	a.optionalMgrs.packetcapManager.SetEventEmitter(func(name string, payload any) { a.emit(name, payload) })
	a.optionalMgrs.firewallManager.SetEventEmitter(func(name string, payload any) { a.emit(name, payload) })
	a.optionalMgrs.localsrvManager.SetEventEmitter(func(name string, payload any) { a.emit(name, payload) })
	a.optionalMgrs.containerManager.SetEventEmitter(func(name string, payload any) { a.emit(name, payload) })
}

func (a *App) stopOptionalManagers() {
	if a.optionalMgrs == nil {
		return
	}
	a.optionalMgrs.netscanManager.StopAll()
	a.optionalMgrs.packetcapManager.StopAll()
	go a.optionalMgrs.localsrvManager.StopAll()
}
