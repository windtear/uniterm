//go:build ssh_only
// +build ssh_only

package recorder

// SSH-only builds exclude terminal session recording playback. The stub
// keeps the package API (New / RecordsDir) so app_confine and the App wiring
// compile unchanged; every recording operation is a no-op.

// Recorder is the ssh-only stub recorder.
type Recorder struct{}

// New returns the shared stub recorder.
func New() *Recorder { return &Recorder{} }

// RecordsDir returns "" in ssh-only builds; no records directory is created.
func (r *Recorder) RecordsDir() string { return "" }
