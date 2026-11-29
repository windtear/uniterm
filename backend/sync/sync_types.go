package sync

type SyncDirection int

const (
	SyncNone SyncDirection = iota
	SyncPush
	SyncPull
	SyncConflict
)
