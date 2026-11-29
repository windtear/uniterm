package sync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ys-ll/uniterm/backend/utils"
)

var ErrWrongSyncPassword = errors.New("WRONG_SYNC_PASSWORD")

type SyncService struct {
	// configDir holds sync *metadata* — sync-config.json and the local
	// sync-repo clone. It is fixed to the OS user-config dir and is
	// independent of the migratable data directory.
	configDir string
	// dataDir is the resolved config data directory whose config files
	// (connections.json, ai.json, …) are encrypted to / decrypted
	// from the sync repo.
	dataDir     string
	repoPath    string
	keychain    *Keychain
	configStore *SyncConfigStore
	// passwordStore normalizes in-place encrypted fields (enc:v1:) to plaintext
	// on upload and back to enc:v1: on download. It is the credential store,
	// wired in after startup. nil until set; sync degrades to carrying fields
	// through opaque (best-effort) when it is absent.
	passwordStore PasswordStore
	// stores holds the config-exchange registry (SyncableStore), wired in
	// at startup. nil until set; sync then moves each store's blob through
	// ExportPlain/ImportPlain instead of touching per-file enc/dec itself.
	stores []SyncableStore
	mu     sync.Mutex

	// ready is closed by NewSyncService() once the disk-touching
	// init (UserConfigDir → MkdirAll → NewKeychain → NewSyncConfigStore)
	// has finished. Callers that arrive during the brief startup window
	// can wait on Ready() with a short timeout (F-407).
	ready     chan struct{}
	readyOnce sync.Once
}

type SyncResult struct {
	Direction SyncDirection `json:"direction"`
	Message   string        `json:"message"`
	Conflict  *ConflictInfo `json:"conflict,omitempty"`
}

type ConflictInfo struct {
	LocalTime  time.Time `json:"localTime"`
	RemoteTime time.Time `json:"remoteTime"`
}

func NewSyncService(dataDir string) (*SyncService, error) {
	metaDir, err := syncMetaDir()
	if err != nil {
		return nil, err
	}

	s := &SyncService{
		configDir:   metaDir,
		dataDir:     dataDir,
		repoPath:    filepath.Join(metaDir, "sync-repo"),
		keychain:    NewKeychain(),
		configStore: NewSyncConfigStore(metaDir),
		ready:       make(chan struct{}),
	}
	s.readyOnce.Do(func() { close(s.ready) })
	return s, nil
}

// NewSyncServiceAsync returns a SyncService whose disk-touching init
// (UserConfigDir / MkdirAll / NewKeychain) runs on a background
// goroutine. F-407: macOS Security framework keychain IPC + the
// PBKDF2 600k iterations probe can take 50–500ms+ on first launch —
// doing it synchronously inside wails.OnStartup blocks the first
// paint of the main window.
//
// Callers should `Ready()` (with a short timeout) before invoking
// service methods; otherwise methods may fail with
// ErrSyncNotInitialized until init completes.
func NewSyncServiceAsync(dataDir string) (*SyncService, context.Context) {
	s := &SyncService{ready: make(chan struct{})}
	initDone, cancel := context.WithCancel(context.Background())
	go func() {
		defer s.readyOnce.Do(func() { close(s.ready) })
		metaDir, err := syncMetaDir()
		if err != nil {
			return
		}
		s.configDir = metaDir
		s.dataDir = dataDir
		s.repoPath = filepath.Join(metaDir, "sync-repo")
		s.keychain = NewKeychain()
		s.configStore = NewSyncConfigStore(metaDir)
		cancel()
	}()
	return s, initDone
}

// Ready returns a channel closed once init has finished. Pair with
// a short timeout in callers that race startup (F-407).
func (s *SyncService) Ready() <-chan struct{} {
	return s.ready
}

// SetPasswordStore wires the credential store so sync can refuse to run on a
// locked vault. Field-level encryption is the stores' job now.
func (s *SyncService) SetPasswordStore(ps PasswordStore) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.passwordStore = ps
}

// SetSecretBackend swaps the keychain's backing storage. Server builds wire
// an encrypted-file store here: the container has no OS keychain (no Secret
// Service D-Bus), so every platform-keychain write would fail.
func (s *SyncService) SetSecretBackend(backend SecretStore) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.keychain != nil {
		s.keychain.backend = backend
	}
}

// SetStores wires the config-exchange registry (SyncableStore). Assembled
// in app.go — the only place that imports both sync and store. nil until
// set; sync then skips config exchange instead of touching files itself.
func (s *SyncService) SetStores(stores []SyncableStore) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stores = stores
}

// requireUnlocked refuses sync when the credential store is wired but locked.
// A nil store means no credential store was wired (test-only path) and is not
// an error; production always wires it via SetPasswordStore. Callers must hold
// s.mu.
func (s *SyncService) requireUnlocked() error {
	if s.passwordStore == nil {
		return nil
	}
	if !s.passwordStore.Unlocked() {
		return utils.UserErr("vault_locked")
	}
	return nil
}

// GetConfig returns the current sync configuration.
func (s *SyncService) GetConfig() (SyncConfig, error) {
	return s.configStore.Load()
}

// SaveConfig persists sync configuration and stores the token if provided.
func (s *SyncService) SaveConfig(config SyncConfig, token string) error {
	if token != "" {
		if err := s.keychain.SetGitToken(token); err != nil {
			return fmt.Errorf("store token: %w", err)
		}
	}
	return s.configStore.Save(config)
}

func (s *SyncService) getToken() string {
	token, _ := s.keychain.GetGitToken()
	return token
}

// effectiveFiles returns this device's resolved sync file scope.
// A saved scope that resolves to nothing (e.g. all-invalid names from a
// stale build) falls back to the legacy default so a broken scope list
// can never turn sync into a silent no-op or a wholesale wipe.
func (s *SyncService) effectiveFiles() []string {
	config, err := s.configStore.Load()
	if err != nil {
		return EffectiveSyncFiles(nil)
	}
	files := EffectiveSyncFiles(config.SyncScope)
	if len(files) == 0 {
		return EffectiveSyncFiles(nil)
	}
	return files
}

// Sync runs a full sync cycle: clone/open → fetch → three-way content
// analysis → commit/pull/push → decrypt.
//
// The remote state is fetched BEFORE anything is committed locally: the
// old commit-then-fetch order turned "not pulled yet" into a local commit
// on a stale head, so two machines used alternately diverged and hit the
// conflict dialog on every open. Content is then analyzed three-way
// (local data dir vs merge base vs remote head) so that "merely out of
// date" is a silent pull and only a genuine both-sides edit surfaces the
// conflict dialog.
func (s *SyncService) updateLastSyncResult(status string, errMsg string) {
	config, _ := s.configStore.Load()
	config.LastSyncAt = time.Now()
	config.LastSyncStatus = status
	config.LastSyncError = errMsg
	_ = s.configStore.Save(config)
}

// IsAutoSyncEnabled returns whether auto sync is enabled and configured
// for the active backend (git repo URL, or a WebDAV server in webdav mode).
func (s *SyncService) IsAutoSyncEnabled() bool {
	config, _ := s.configStore.Load()
	return config.AutoSync && (config.RepoURL != "" || snapshotConfigured(config))
}

// RepoPath returns the local git repo path.
func (s *SyncService) RepoPath() string {
	return s.repoPath
}

// PasswordStore returns the keychain as a PasswordStore for connection store integration.
func (s *SyncService) PasswordStore() *Keychain {
	return s.keychain
}

// ConfigureRepo sets up a new or existing sync repository.
func getConfigModTime(dir string) time.Time {
	var latest time.Time
	for _, name := range []string{"connections.json", "settings.json", "quickCommands.json", "tunnels.json", "identities.json", "proxies.json"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		if info.ModTime().After(latest) {
			latest = info.ModTime()
		}
	}
	return latest
}

// isConfigDirEmpty returns true if the config dir has no meaningful data
// over the given files. Counts every file in the list — not only connections —
// so a user with settings
// / quick-commands but no connections is not treated as "empty" and silently
// overwritten on first sync (SYNC-P0-1). Uses the given file list rather than
// every persisted JSON: ai-sessions.json / skills.json are local-only and never
// synced, so their presence must not block a first-sync add-and-pull
// (their files are not touched by decrypt either). favorites.json is an
// array file: only a non-empty array counts as data.
func isConfigDirEmpty(files []string, dir string) bool {
	for _, name := range files {
		v, err := readJSONValue(filepath.Join(dir, name))
		if err != nil {
			// Unparseable or unreadable — treat as non-empty so the
			// user's data is never silently nuked.
			return false
		}
		if v != nil {
			return false
		}
	}
	return true
}

// compareConfigDirs compares two decrypted config directories over the given
// files. Both sides are already plaintext (a decrypted remote copy against
// another), so no field-level normalization applies; the local store's
// plaintext is compared through storesMatchDir instead.
func compareConfigDirs(files []string, a, b string) (bool, error) {
	for _, name := range files {
		same, err := compareConfigFiles(filepath.Join(a, name), filepath.Join(b, name))
		if err != nil {
			return false, err
		}
		if !same {
			return false, nil
		}
	}
	return true, nil
}

// readJSONValue decodes a config file into a generic JSON value. Most synced
// files are objects, but favorites.json is a top-level array, so the value
// must not be assumed to be a map. A missing file and explicitly empty
// wrappers ({}, [], null) all normalize to nil — they all mean "no data" and
// must compare equal to each other.
func readJSONValue(path string) (interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return jsonValue(data)
}

// jsonValue normalizes a JSON document to a comparable value: blank input
// and the explicitly empty wrappers ({}, [], null) all mean "no data" and
// must compare equal to each other.
func jsonValue(raw []byte) (interface{}, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, nil
	}
	var v interface{}
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	switch t := v.(type) {
	case map[string]interface{}:
		if len(t) == 0 {
			return nil, nil
		}
	case []interface{}:
		if len(t) == 0 {
			return nil, nil
		}
	}
	return v, nil
}

// canonicalJSON renders raw JSON in the canonical comparable form: empty
// wrappers collapse to null and encoding/json sorts map keys, so a store's
// struct-order marshal and a remote blob's map-order marshal produce
// identical bytes for equal content.
func canonicalJSON(raw []byte) (string, error) {
	v, err := jsonValue(raw)
	if err != nil {
		return "", err
	}
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// compareConfigFiles compares two config files as canonical JSON. Array
// files (favorites.json) keep their order, which is meaningful. Both sides
// are decrypted plaintext by the time they get here — the local store's
// plaintext never enters this path; storesMatchDir covers the
// local-store-vs-remote direction.
func compareConfigFiles(aPath, bPath string) (bool, error) {
	aVal, err := readJSONValue(aPath)
	if err != nil {
		return false, fmt.Errorf("parse %s: %w", aPath, err)
	}
	bVal, err := readJSONValue(bPath)
	if err != nil {
		return false, fmt.Errorf("parse %s: %w", bPath, err)
	}
	aNorm, err := json.MarshalIndent(aVal, "", "  ")
	if err != nil {
		return false, fmt.Errorf("marshal %s: %w", aPath, err)
	}
	bNorm, err := json.MarshalIndent(bVal, "", "  ")
	if err != nil {
		return false, fmt.Errorf("marshal %s: %w", bPath, err)
	}
	return string(aNorm) == string(bNorm), nil
}

// storesMatchDir reports whether every registry store (restricted to files)
// exports content equal to the decrypted remote blob in dir. This is the
// local-vs-remote comparison: the store is the single source of truth for
// the local side, so no keychain backfill or enc:v1: normalization happens
// here — ExportPlain already applied the store's full semantics. A store
// whose backing file was never written and a blob the remote never carried
// both read as absent, and absent matches absent.
func storesMatchDir(stores []SyncableStore, files []string, dir string) (bool, error) {
	if err := requireStores(stores, files); err != nil {
		return false, err
	}
	wanted := make(map[string]bool, len(files))
	for _, name := range files {
		wanted[name] = true
	}
	for _, st := range stores {
		name := st.BlobName()
		if !wanted[name] {
			continue
		}
		var local []byte
		plain, err := st.ExportPlain()
		switch {
		case err == nil:
			local = plain
		case errors.Is(err, fs.ErrNotExist):
			// Never persisted: compares as absent.
		default:
			return false, fmt.Errorf("export %s: %w", name, err)
		}
		remote, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil && !os.IsNotExist(err) {
			return false, fmt.Errorf("read %s: %w", name, err)
		}
		if os.IsNotExist(err) {
			remote = nil
		}
		localNorm, err := canonicalJSON(local)
		if err != nil {
			return false, fmt.Errorf("parse local %s: %w", name, err)
		}
		remoteNorm, err := canonicalJSON(remote)
		if err != nil {
			return false, fmt.Errorf("parse remote %s: %w", name, err)
		}
		if localNorm != remoteNorm {
			return false, nil
		}
	}
	return true, nil
}

// VerifySyncPassword validates credentials against the remote and verifies the
// password can decrypt the remote config. username and token are the new values
// from the form; token may be empty to keep the stored one.
func commitMsg(action string) string {
	return fmt.Sprintf("%s | %s", action, time.Now().Format(time.RFC3339))
}

// repoHasFiles reports whether the repo carries any encrypted config blob.
// It is the "is there a remote copy to protect" heuristic, so ANY blob
// counts: sync skips a store whose backing file was never written, so a real
// repo routinely carries a subset of the synced files. Requiring all of them
// would silently disable the wrong-key guard below on most repos.
func repoHasFiles(repoPath string) bool {
	for _, name := range defaultSyncedFiles {
		if _, err := os.Stat(filepath.Join(repoPath, name)); err == nil {
			return true
		}
	}
	return false
}

// verifyDecryption checks that the given key can decrypt every config blob
// the repo carries — not just connections.json, which a scoped repo may
// legitimately lack. DecryptConfigFiles skips blobs that are absent.
func verifyDecryption(repoPath string, key []byte) error {
	if !repoHasFiles(repoPath) {
		return nil
	}
	tmpDir, err := os.MkdirTemp("", "sync-verify")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)
	return DecryptConfigFiles(repoPath, tmpDir, key)
}
