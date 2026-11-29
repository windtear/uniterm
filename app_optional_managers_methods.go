//go:build !ssh_only
// +build !ssh_only

package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"net"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/ys-ll/uniterm/backend/container"
	"github.com/ys-ll/uniterm/backend/credentials"
	"github.com/ys-ll/uniterm/backend/firewall"
	"github.com/ys-ll/uniterm/backend/k8s"
	"github.com/ys-ll/uniterm/backend/log"
	"github.com/ys-ll/uniterm/backend/netscan"
	"github.com/ys-ll/uniterm/backend/packetcap"
	"github.com/ys-ll/uniterm/backend/platform"
	"github.com/ys-ll/uniterm/backend/session"
	"github.com/ys-ll/uniterm/backend/store"
	"github.com/ys-ll/uniterm/backend/sync"
	"github.com/ys-ll/uniterm/backend/update"
	"github.com/ys-ll/uniterm/backend/utils"
)

// OpenKubeconfigFile opens the kubeconfig picker, reads the selected file and
// returns its text for pasting into the inline kubeconfig field. The content is
// parsed as a kubeconfig before returning so obviously wrong files are rejected
// up front; full connection validity is still checked when a context is loaded.
// Starts in ~/.kube with hidden files shown, for the same reason as the key
// picker.
func (a *App) OpenKubeconfigFile() (string, error) {
	path, err := a.openFileDialog("Select Kubeconfig", "~/.kube").
		PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	if path == "" {
		// Picker cancelled — nothing to import.
		return "", nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read kubeconfig: %w", err)
	}
	if _, err := k8s.ParseBytes(data); err != nil {
		return "", utils.UserErr("invalid_kubeconfig")
	}
	return string(data), nil
}

// OpenFileDialogFiltered is like OpenFileDialog but restricts the picker to
// a single extension filter (e.g. for importing a specific file format).
func (a *App) OpenFileDialogFiltered(title, filterDisplayName, filterPattern string, startDir ...string) (string, error) {
	return a.app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:     title,
		Directory: resolveDialogDir(firstArg(startDir)),
		Filters: []application.FileFilter{
			{DisplayName: filterDisplayName, Pattern: filterPattern},
		},
	}).PromptForSingleSelection()
}

// OpenMultipleFilesDialog / OpenDirectoryDialog accept a candidate list of
// start directories (e.g. [last-used dir, local pane cwd]); the first existing
// one wins, home is the final fallback.
func (a *App) OpenMultipleFilesDialog(startDir ...string) ([]string, error) {
	return a.openFileDialog("Select Files", startDir...).
		PromptForMultipleSelection()
}

func (a *App) OpenDirectoryDialog(startDir ...string) (string, error) {
	return a.openFileDialog("Select Directory", startDir...).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
}

func (a *App) SaveFileDialog(defaultName string, startDir ...string) (string, error) {
	return a.app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:     "Save File",
		Filename:  defaultName,
		Directory: resolveDialogDir(firstArg(startDir)),
	}).PromptForSingleSelection()
}

// SaveFileDialogFiltered is like SaveFileDialog but restricts the picker to
// a single extension filter (e.g. for exporting a specific file format).
func (a *App) SaveFileDialogFiltered(title, defaultName, filterDisplayName, filterPattern string, startDir ...string) (string, error) {
	return a.app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:     title,
		Filename:  defaultName,
		Directory: resolveDialogDir(firstArg(startDir)),
		Filters: []application.FileFilter{
			{DisplayName: filterDisplayName, Pattern: filterPattern},
		},
	}).PromptForSingleSelection()
}

func (a *App) GetDesktopPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, "Desktop"), nil
}

// GetSaveTempPath stages a file under the app's temp dir for the Android
// "save to" flow: Android has no save dialog that returns a filesystem path
// (the system picker yields a SAF URI), so exports are written here first and
// the Android layer streams the staged file into the user-chosen destination,
// deleting it afterwards. Only used on Android; desktop flows pick a real
// destination via the save dialog instead. The returned name is uniquified so
// concurrent exports never collide on the same staged file.
func (a *App) GetSaveTempPath(fileName string) (string, error) {
	name := filepath.Base(strings.ReplaceAll(fileName, "\\", "/"))
	if name == "" || name == "." || name == ".." {
		name = "export.bin"
	}
	dir := filepath.Join(os.TempDir(), "save")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, fmt.Sprintf("%d_%s", time.Now().UnixNano(), name)), nil
}

// GetDefaultSSHKeyPaths returns the local default SSH private-key paths for
// the connection form's "use default" button. The standard OpenSSH names under
// ~/.ssh are listed in preference order (id_ed25519, id_rsa, id_ecdsa,
// id_dsa), and only the ones that exist are returned — the frontend cycles
// through them on repeated clicks. When none exist it returns the
// conventional ~/.ssh/id_rsa so the field still gets filled. Paths are always
// absolute — "~" is never expanded at connect time, so a bare "~/.ssh/id_rsa"
// would fail to read.
// ListSerialPorts returns available serial port names.
func (a *App) ListSerialPorts() ([]string, error) {
	return session.ListSerialPorts()
}

func (a *App) GetDefaultSSHKeyPaths() []string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil
	}
	sshDir := filepath.Join(home, ".ssh")
	var paths []string
	for _, name := range []string{"id_ed25519", "id_rsa", "id_ecdsa", "id_dsa"} {
		p := filepath.Join(sshDir, name)
		if _, err := os.Stat(p); err == nil {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		paths = append(paths, filepath.Join(sshDir, "id_rsa"))
	}
	return paths
}

func (a *App) GetPlatform() string {
	return goruntime.GOOS
}

func (a *App) GetAllFonts() ([]platform.FontInfo, error) {
	return platform.GetAllFonts()
}

func (a *App) OnConnectionsChanged(callback func(session.ConnectionStoreData)) {
	a.app.Event.On("store:connections:changed", func(e *application.CustomEvent) {
		if data, ok := e.Data.(session.ConnectionStoreData); ok {
			callback(data)
		}
	})
}

type AppInfo struct {
	Name     string          `json:"name"`
	Version  string          `json:"version"`
	Features map[string]bool `json:"features"`
}

func (a *App) GetAppInfo() AppInfo {
	return AppInfo{
		Name:     "Carrear's Terminal",
		Version:  Version,
		Features: appFeatureFlags(),
	}
}

// RelaunchApp quits the current instance and spawns a fresh one afterwards
// so settings that are fixed at startup (e.g. the window title bar) can take
// effect.
func (a *App) RelaunchApp() {
	relaunchPending.Store(true)
	a.app.Quit()
}

// QuitApp exits the application. The unlock dialog offers it so a user who
// wants neither to unlock nor to clear credentials is never forced into
// either choice.
func (a *App) QuitApp() {
	a.app.Quit()
}

func (a *App) CheckForUpdate(source string) (*update.UpdateInfo, error) {
	// In the headless server build updates come from the container image, not
	// from a self-updating binary.
	if serverMode {
		return nil, errors.New("updates are managed by the container image in server mode")
	}
	return update.Check(Version, source)
}

// emitUpdateProgress forwards update progress payloads to the frontend.
func (a *App) emitUpdateProgress(p update.Progress) {
	a.app.Event.Emit("update:progress", p)
}

// DownloadUpdate downloads and verifies the best available update asset from
// the ordered candidate list (primary source first, mirror as fallback).
// Progress is streamed to the frontend via the update:progress event.
func (a *App) DownloadUpdate(assets []update.UpdateAsset) error {
	if devBuild {
		return fmt.Errorf("updates are disabled in development builds")
	}
	if serverMode {
		return fmt.Errorf("updates are managed by the container image in server mode")
	}
	if len(assets) == 0 {
		return fmt.Errorf("no update assets available")
	}
	_, err := updateManager.Download(assets, a.emitUpdateProgress)
	return err
}

// ApplyUpdate installs the staged update and restarts the app. For Windows
// installer-channel installs it spawns a detached updater that runs the new
// NSIS installer after this process exits (the installer relaunches the app),
// so it just quits instead of relaunching.
func (a *App) ApplyUpdate() error {
	if serverMode {
		return fmt.Errorf("updates are managed by the container image in server mode")
	}
	if err := updateManager.Apply(a.emitUpdateProgress); err != nil {
		return err
	}
	if update.DetectChannel() == update.ChannelInstaller {
		a.app.Quit()
		return nil
	}
	a.RelaunchApp()
	return nil
}

// FrontendLog writes a frontend log message to the application log file.
// This is the canonical interface for the frontend to persist debug/audit
// messages alongside backend logs.
func (a *App) FrontendLog(tag string, message string) {
	_ = log.Init()
	log.Writef("[%s] %s", tag, message)
}

// OpenPathInExplorer reveals the given file in the platform file
// manager. On Windows uses `explorer /select,<path>`; macOS uses
// `open -R`; Linux uses `xdg-open <dir>` (no selection semantic in
// xdg-open, so the parent directory is opened).

// LaunchMstsc opens the given RDP connection in the Windows Remote Desktop
// client (mstsc.exe) instead of the built-in RDP client. Windows-only;
// other platforms return an error.
func (a *App) LaunchMstsc(config session.ConnectionConfig) error {
	if config.Type != "rdp" {
		return fmt.Errorf("not an RDP connection")
	}
	return platform.LaunchMstsc(platform.MstscOptions{
		Host:   config.Host,
		Port:   config.Port,
		User:   config.User,
		Domain: config.RdpDomain,
		Admin:  config.RdpAdminSession,
	})
}

type DataDirInfo struct {
	DataDir  string `json:"dataDir"`
	Type     string `json:"type"`
	FirstRun bool   `json:"firstRun"`
}

type CredentialStatus struct {
	Mode            string `json:"mode"`
	Unlocked        bool   `json:"unlocked"`
	NeedsSetup      bool   `json:"needsSetup"`
	KeychainLost    bool   `json:"keychainLost"`
	DecryptFailed   bool   `json:"decryptFailed"`
	ExistingSecrets int    `json:"existingSecrets"`
}

// GetDataDirInfo returns the current data directory info for the settings tab.
func (a *App) GetDataDirInfo() (DataDirInfo, error) {
	if a.dataDir == "" {
		return DataDirInfo{DataDir: "", Type: "default", FirstRun: true}, nil
	}
	return DataDirInfo{DataDir: a.dataDir, Type: a.dataDirType(), FirstRun: false}, nil
}

// SetDataDir selects the data directory (first-run) or changes it (migrate
// flag). Returns an error if the target is not writable or, for a non-migrate
// change into an existing dir, the new dir's credentials cannot be unlocked.
func (a *App) SetDataDir(kind, customDir string, migrate bool) error {
	target, err := dataDirFor(kind, customDir)
	if err != nil {
		return err
	}
	// Migrating onto the current data dir (or into a directory inside it)
	// would copyDir the dir onto itself and then removeDataDir the only
	// copy. Refuse before anything is touched.
	if a.dataDir != "" && dataDirContains(a.dataDir, target) {
		return fmt.Errorf("the chosen directory is the current data dir (or inside it): %s", target)
	}
	if !isWritable(target) {
		return fmt.Errorf("directory not writable: %s", target)
	}
	if err := os.MkdirAll(target, 0755); err != nil {
		return err
	}

	// On first run: init stores at the target and return.
	if a.dataDir == "" {
		a.dataDir = target
		if err := store.WriteBootstrap(kind, customDir); err != nil {
			log.Writef("bootstrap write failed (data dir pointer): %v", err)
		}
		a.initStores(target, false)
		a.emit("app:dataDirReady", target)
		return nil
	}

	// Change directory (runtime).
	if migrate {
		if err := copyDir(a.dataDir, target); err != nil {
			return err
		}
		// Ruling 15: keychain entries are scoped by data-dir hash. The copied
		// files are still encrypted under the current key, but the target dir
		// has no keychain-key/<targetHash> entry, so AutoUnlock would report
		// KeychainLost after restart. Re-scope the current key to the target
		// hash (no re-encryption needed — files stay under the same key).
		// Master-password mode needs nothing: its salt is copied and the user
		// re-enters the password.
		if cs := a.credentialStore; cs != nil {
			st := cs.Status()
			if st.Mode == credentials.ModeKeychain && st.Unlocked {
				if err := credentials.New(target, credentialKeychain()).Rekey(credentials.ModeKeychain, nil, cs.Key()); err != nil {
					return err
				}
			}
		}
	} else if !dirUnlockable(target) {
		return errors.New("cannot unlock credentials in the target directory")
	}
	if err := store.WriteBootstrap(kind, customDir); err != nil {
		log.Writef("bootstrap write failed (migrate pointer): %v", err)
	}
	// Remove the source only after bootstrap points at the target; any earlier
	// failure leaves the old dir intact so the user can retry without loss.
	if migrate {
		if err := removeDataDir(a.dataDir); err != nil {
			return err
		}
	}
	return errors.New("restart required") // frontend prompts restart
}

func (a *App) GetCredentialStatus() (CredentialStatus, error) {
	if a.credentialStore == nil {
		return CredentialStatus{NeedsSetup: true}, nil
	}
	st := a.credentialStore.Status()
	return CredentialStatus{
		Mode:            st.Mode,
		Unlocked:        st.Unlocked,
		NeedsSetup:      st.NeedsSetup,
		KeychainLost:    st.KeychainLost,
		DecryptFailed:   st.DecryptFailed,
		ExistingSecrets: st.ExistingSecrets,
	}, nil
}

func (a *App) SetupCredentials(mode, masterPassword string) error {
	if a.credentialStore == nil {
		return errors.New("credential store not initialized")
	}
	return a.credentialStore.Setup(mode, masterPassword)
}

func (a *App) UnlockCredentials(masterPassword string) error {
	if a.credentialStore == nil {
		return errors.New("credential store not initialized")
	}
	return a.credentialStore.Unlock(masterPassword)
}

func (a *App) SwitchCredentialMode(targetMode, masterPassword string) error {
	cs := a.credentialStore
	if cs == nil || !cs.Status().Unlocked {
		return errors.New("credentials locked")
	}
	oldKey := cs.Key()

	var newKey, newSalt []byte
	switch targetMode {
	case credentials.ModeKeychain:
		// Switching away from master-password removes a protection layer, so
		// require the current master password once — the same verification
		// ChangeMasterPassword does before re-keying.
		if meta, _ := credentials.ReadMeta(a.dataDir); meta != nil && meta.Mode == credentials.ModeMasterPassword {
			if string(sync.DeriveKey(masterPassword, meta.Salt)) != string(oldKey) {
				return errors.New("master password incorrect")
			}
		}
		var err error
		newKey, err = randomKey32()
		if err != nil {
			return err
		}
	case credentials.ModeMasterPassword:
		if masterPassword == "" {
			return errors.New("master password required")
		}
		var err error
		newSalt, err = sync.GenerateSalt()
		if err != nil {
			return err
		}
		newKey = sync.DeriveKey(masterPassword, newSalt)
	default:
		return fmt.Errorf("unknown mode %q", targetMode)
	}

	if err := a.reencryptAll(cs, oldKey, newKey); err != nil {
		return err
	}
	if err := cs.Rekey(targetMode, newSalt, newKey); err != nil {
		// Roll files back under oldKey; otherwise a failed Rekey leaves them
		// encrypted under a key that is never persisted.
		_ = a.reencryptAll(cs, newKey, oldKey)
		return err
	}
	if a.syncSecrets != nil {
		if err := a.syncSecrets.Rekey(oldKey, newKey); err != nil {
			// Restore consistency: put the sync secrets back under oldKey and
			// roll the config stores back too, mirroring the Rekey rollback.
			_ = a.syncSecrets.Rekey(newKey, oldKey)
			_ = a.reencryptAll(cs, newKey, oldKey)
			return err
		}
	}
	if targetMode == credentials.ModeKeychain {
		_ = cs.ClearKeychainCache()
	}
	return nil
}

func (a *App) ChangeMasterPassword(oldPassword, newPassword string) error {
	cs := a.credentialStore
	if cs == nil {
		return errors.New("credential store not initialized")
	}
	meta, _ := credentials.ReadMeta(a.dataDir)
	if meta == nil || meta.Mode != credentials.ModeMasterPassword {
		return errors.New("not in master-password mode")
	}
	// Verify the old password derives the current key.
	if string(sync.DeriveKey(oldPassword, meta.Salt)) != string(cs.Key()) {
		return errors.New("old password incorrect")
	}
	oldKey := cs.Key()
	newSalt, err := sync.GenerateSalt()
	if err != nil {
		return err
	}
	newKey := sync.DeriveKey(newPassword, newSalt)
	if err := a.reencryptAll(cs, oldKey, newKey); err != nil {
		return err
	}
	if err := cs.Rekey(credentials.ModeMasterPassword, newSalt, newKey); err != nil {
		_ = a.reencryptAll(cs, newKey, oldKey)
		return err
	}
	if a.syncSecrets != nil {
		if err := a.syncSecrets.Rekey(oldKey, newKey); err != nil {
			_ = a.syncSecrets.Rekey(newKey, oldKey)
			_ = a.reencryptAll(cs, newKey, oldKey)
			return err
		}
	}
	return nil
}

func (a *App) ResetCredentials() error {
	cs := a.credentialStore
	if cs == nil {
		return errors.New("credential store not initialized")
	}
	// Clear all encrypted fields, delete meta + keychain cache.
	a.clearEncryptedFields()
	_ = cs.ClearKeychainCache()
	_ = os.Remove(credentials.MetaPath(a.dataDir))
	// Force re-setup on next launch.
	cs.SetKey(nil)
	return nil
}

// reencryptAll decrypts all secret fields under oldKey and re-encrypts them
// under newKey by loading (decrypt) then force-saving (encrypt) every store
// with wired secrets. The force flag bypasses the F-105 hash-skip: a rekey
// saves unchanged plaintext under a new key, which the skip would otherwise
// swallow — meta/keychain would then point at the new key while every file
// stays under the old one (an unrecoverable lockout).
//
// All loads run before any write, so a load failure leaves the files
// untouched. Saves all run to completion before errors are checked; on any
// failure the key goes back to oldKey and every store is force-saved again,
// which re-encrypts it under the old key — all files end up under a single
// consistent key, exactly as before the rekey.
//
// The wired store set is checked against the SecretFiles manifest before any
// key is swapped, so a secret file without a wired store (the ai.json gap
// that once stayed under the old key) fails the rekey loudly instead of
// being silently skipped.
func (a *App) reencryptAll(cs *credentials.Store, oldKey, newKey []byte) error {
	if a.connectionStore == nil || a.settingsStore == nil || a.identityStore == nil || a.proxyStore == nil || a.aiConfigStore == nil || a.mcpClientStore == nil || a.tunnelStore == nil {
		return errors.New("stores not initialized")
	}
	conns, err := a.connectionStore.Load()
	if err != nil {
		return err
	}
	settings, err := a.settingsStore.Load()
	if err != nil {
		return err
	}
	idents, err := a.identityStore.Load()
	if err != nil {
		return err
	}
	proxies, err := a.proxyStore.Load()
	if err != nil {
		return err
	}
	ai, err := a.aiConfigStore.Load()
	if err != nil {
		return err
	}
	mcpClients, err := a.mcpClientStore.Load()
	if err != nil {
		return err
	}
	tunnels, err := a.tunnelStore.Load()
	if err != nil {
		return err
	}
	saves := []func() error{
		func() error { return a.connectionStore.ForceSave(conns) },
		func() error { return a.settingsStore.ForceSave(settings) },
		func() error { return a.identityStore.ForceSave(idents) },
		func() error { return a.proxyStore.ForceSave(proxies) },
		func() error { return a.aiConfigStore.ForceSave(ai) },
		func() error { return a.mcpClientStore.ForceSave(mcpClients) },
		func() error { return a.tunnelStore.ForceSave(tunnels) },
	}
	cs.SetKey(newKey)
	var saveErrs []error
	for _, save := range saves {
		if err := save(); err != nil {
			saveErrs = append(saveErrs, err)
		}
	}
	if len(saveErrs) == 0 {
		return nil
	}
	// Roll everything back under oldKey. The failed store's file is still
	// under the old key, so re-saving it is a no-op rewrite of the same
	// ciphertext; the rest are switched back.
	cs.SetKey(oldKey)
	for _, save := range saves {
		_ = save()
	}
	return errors.Join(saveErrs...)
}

// dataDirContains reports whether sub denotes the same directory as dir or
// lies inside it. The comparison is lexical after Clean — the migration guard
// runs before the target necessarily exists, so there is no filesystem
// round-trip to resolve symlinks through; Windows paths are case-insensitive.
func dataDirContains(dir, sub string) bool {
	dir, sub = filepath.Clean(dir), filepath.Clean(sub)
	if goruntime.GOOS == "windows" {
		dir, sub = strings.ToLower(dir), strings.ToLower(sub)
	}
	if dir == sub {
		return true
	}
	rel, err := filepath.Rel(dir, sub)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// clearEncryptedFields blanks every manifest-declared secret field WITHOUT
// decrypting. It must work while the credential store is gone (reset), when
// Load()/Save() would fail because they require the master key to decrypt the
// very fields being cleared. The field list is the store's secret-field
// manifest — the same one encryption and the setup guard derive from; the
// hand-written list this used to be missed key content and ai.json, leaving
// ciphertext behind that wedged the next Setup.
func (a *App) clearEncryptedFields() {
	store.ClearAllSecretFields(a.dataDir)
}

// clearSecretsInFile blanks the secret fields (connections[].password or
// ai.models[].apiKey) in a raw JSON config file, preserving every other field.
// Missing/corrupt files are left untouched.
func clearSecretsInFile(path, kind string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return
	}
	switch kind {
	case "connections":
		if conns, ok := obj["connections"].([]interface{}); ok {
			for _, c := range conns {
				if cm, ok := c.(map[string]interface{}); ok {
					cm["password"] = ""
				}
			}
		}
	case "settings":
		if ai, ok := obj["ai"].(map[string]interface{}); ok {
			if models, ok := ai["models"].([]interface{}); ok {
				for _, m := range models {
					if mm, ok := m.(map[string]interface{}); ok {
						mm["apiKey"] = ""
					}
				}
			}
		}
	case "identities":
		if ids, ok := obj["identities"].([]interface{}); ok {
			for _, id := range ids {
				if im, ok := id.(map[string]interface{}); ok {
					im["password"] = ""
				}
			}
		}
	case "proxies":
		if ps, ok := obj["proxies"].([]interface{}); ok {
			for _, p := range ps {
				if pm, ok := p.(map[string]interface{}); ok {
					pm["pass"] = ""
				}
			}
		}
	}
	out, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, out, 0600)
}

func (a *App) dataDirType() string {
	if dd, err := store.ResolveDataDir(); err == nil {
		return dd.Type
	}
	return "custom"
}

func dataDirFor(kind, customDir string) (string, error) {
	switch kind {
	case "default":
		return store.DefaultDataDir()
	case "portable":
		exe, err := os.Executable()
		if err != nil {
			return "", err
		}
		return filepath.Join(filepath.Dir(exe), "data"), nil
	case "custom":
		if customDir == "" {
			return "", errors.New("custom dir required")
		}
		return customDir, nil
	default:
		return "", fmt.Errorf("unknown data dir kind %q", kind)
	}
}

func isWritable(dir string) bool {
	probe := filepath.Join(dir, ".probe")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false
	}
	if err := os.WriteFile(probe, []byte("x"), 0600); err != nil {
		return false
	}
	_ = os.Remove(probe)
	return true
}

func randomKey32() ([]byte, error) {
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		return nil, err
	}
	return k, nil
}

// removeDataDir deletes the files copied out of src during a migration so the
// move leaves no duplicate user data behind. It skips the same skipMigrate
// artifacts (sync repo, sync-config.json, bootstrap.json, .git) that copyDir
// left in place — those are not user config and must stay put.
func removeDataDir(src string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if path == src {
			return nil // keep the source directory itself
		}
		rel, _ := filepath.Rel(src, path)
		if skipMigrate(rel) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if err := os.RemoveAll(path); err != nil {
			return err
		}
		if info.IsDir() {
			return filepath.SkipDir
		}
		return nil
	})
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if skipMigrate(rel) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
}

// skipMigrate reports whether a path (relative to the data-dir root) should be
// excluded from a migration copy. Sync artifacts — the sync working repo, a
// legacy bare repo, and sync-config.json — live in the system default dir and
// are not user data; bootstrap.json is a startup pointer that always sits at
// <exe>/data. Any .git directory is skipped defensively: git object files are
// read-only, so copying them is slow and error-prone.
func skipMigrate(rel string) bool {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	for _, p := range parts {
		if p == ".git" {
			return true
		}
	}
	switch parts[0] {
	case "sync-repo", "sync-repo.git", "sync-config.json", "bootstrap.json":
		return true
	}
	return false
}

func dirUnlockable(target string) bool {
	meta, err := credentials.ReadMeta(target)
	if err != nil || meta == nil {
		return true // no meta → new/empty dir is fine
	}
	probe := credentials.New(target, credentialKeychain())
	if err := probe.AutoUnlock(); err != nil {
		return false
	}
	return probe.Status().Unlocked
}

// ── Network Scanner tool (IP-range scan + per-host port scan) ──
// Scans run asynchronously; results stream back as "netscan:*" events
// carrying the scanId returned here.

// GetLocalSubnet returns the /24 subnet of the primary outbound interface
// (first three octets plus this machine's own last octet), so the frontend
// can prefill the IP-range inputs in Moba-style base + last-octet form.

func (a *App) GetLocalSubnet() (netscan.LocalSubnet, error) {
	return netscan.DetectLocalSubnet()
}

// StartIPScan scans [startIP, endIP] for alive hosts (TCP liveness, service
// ports, MAC from the ARP cache, reverse-DNS hostname). Returns the scan id.
func (a *App) StartIPScan(startIP, endIP string) (string, error) {
	return a.optionalMgrs.netscanManager.StartIPScan(startIP, endIP)
}

// StopIPScan cancels a running IP scan. A no-op for unknown/finished ids.
func (a *App) StopIPScan(scanId string) {
	a.optionalMgrs.netscanManager.Stop(scanId)
}

// StartPortScan scans one host's ports: the known-ports list when commonOnly
// is true, otherwise the inclusive range [startPort, endPort] (1-65535).
// workers caps the concurrent probes (<=0 uses the backend default).
// Returns the scan id.
func (a *App) StartPortScan(host string, commonOnly bool, startPort, endPort, workers int) (string, error) {
	return a.optionalMgrs.netscanManager.StartPortScan(host, commonOnly, startPort, endPort, workers)
}

// StopPortScan cancels a running port scan. A no-op for unknown/finished ids.
func (a *App) StopPortScan(scanId string) {
	a.optionalMgrs.netscanManager.Stop(scanId)
}

// ListCaptureInterfaces returns the interfaces that can be captured on,
// ordered with the most likely-to-work (real, non-loopback, has an IP) first.
// On Windows this is available without elevation; starting a capture is where
// an elevated worker may be spawned.
func (a *App) ListCaptureInterfaces() []packetcap.Interface {
	return packetcap.ListInterfaces()
}

// StartCapture begins a live packet capture on the selected interface with the
// given filter. When uniTerm runs unelevated it transparently spawns an
// elevated worker (runas) that does the raw-socket capture and streams packets
// back; an admin-rights prompt may appear unless the system suppresses UAC
// prompts. Returns the capture id.
func (a *App) StartCapture(cfg packetcap.CaptureConfig) (string, error) {
	return a.optionalMgrs.packetcapManager.Start(cfg)
}

// StopCapture stops the capture with the given id. A no-op for unknown or
// already-finished ids.
func (a *App) StopCapture(captureId string) {
	log.Writef("pktcap StopCapture called id=%q", captureId)
	a.optionalMgrs.packetcapManager.Stop(captureId)
}

// ListRemoteInterfaces enumerates the network interfaces of a remote Linux /
// macOS host over SSH (tcpdump host). user/password are inline credentials
// resolved by the frontend's credential dialog for a connection with nothing
// saved; they only fill empty fields (same semantics as tunnels).
func (a *App) ListRemoteInterfaces(connID, user, password string) ([]packetcap.Interface, error) {
	r, err := a.resolveRemoteSSH(connID, user, password)
	if err != nil {
		return nil, err
	}
	return packetcap.ListRemoteInterfaces(r)
}

// StartRemoteCapture begins a remote packet capture: it connects to the SSH
// host referenced by cfg.RemoteConnID, runs tcpdump there and streams the
// resulting frames back through the same capture pipeline as local captures.
// user/password are inline credentials resolved by the frontend for a
// connection with nothing saved (fill empty fields only). Returns the capture
// id.
func (a *App) StartRemoteCapture(cfg packetcap.CaptureConfig, user, password string) (string, error) {
	// Remote captures must carry the resolved SSH target before the manager
	// will accept them; resolve from the saved connection now.
	r, err := a.resolveRemoteSSH(cfg.RemoteConnID, user, password)
	if err != nil {
		return "", err
	}
	cfg.Remote = true
	cfg.SSHConfig = r
	return a.optionalMgrs.packetcapManager.Start(cfg)
}

// resolveRemoteSSH resolves a saved connection id into a ResolvedSSH dial
// target, applying the same "inline credentials only fill empty fields" rule as
// tunnels (withExitCredOverride) so a connection without saved credentials can
// still be used with a one-time password from the UI.
func (a *App) resolveRemoteSSH(connID, user, password string) (*packetcap.ResolvedSSH, error) {
	resolve, err := a.connResolver()
	if err != nil {
		return nil, fmt.Errorf("connections unavailable: %w", err)
	}
	// 远程抓包必须优先采用前端本次输入的账密（用户显式重新输入，往往是为了
	// 纠正连接里已存的旧/错误密码）。若沿用隧道“只填空缺”的 withExitCredOverride，
	// 连接里已存的密码会一直压过新输入值，导致输对也登录失败。
	resolve = withRemoteCredOverride(resolve, connID, user, password)
	cfg, ok := resolve(connID)
	if !ok {
		return nil, fmt.Errorf("remote connection %q not found", connID)
	}
	if cfg.Host == "" || cfg.User == "" {
		return nil, fmt.Errorf("remote connection %q has no host/user", connID)
	}
	return &packetcap.ResolvedSSH{
		Host:       cfg.Host,
		Port:       cfg.Port,
		User:       cfg.User,
		Password:   cfg.Password,
		AuthType:   cfg.AuthType,
		KeyPath:    cfg.KeyPath,
		KeyContent: cfg.KeyContent,
		IdentityID: cfg.IdentityId,
	}, nil
}

// withRemoteCredOverride prioritises the user/password supplied inline by the
// frontend over whatever the connection config already holds. This is the
// correct semantic for remote packet capture: the user dialogs in fresh
// credentials precisely to correct a stale/wrong password, so the new values
// must win. For key-based auth (password is not used) we never overwrite the
// password, only the user field.
func withRemoteCredOverride(resolve session.ConnResolver, exitID, user, password string) session.ConnResolver {
	return func(id string) (session.ConnectionConfig, bool) {
		cfg, ok := resolve(id)
		if !ok || id != exitID {
			return cfg, ok
		}
		if user != "" {
			cfg.User = user
		}
		isKey := cfg.AuthType == "key" || cfg.AuthType == "keyText"
		if password != "" && !isKey {
			cfg.Password = password
		}
		return cfg, true
	}
}

// firewallResolve resolves a saved connection id into a firewall.ResolvedSSH
// dial target, applying the same "inline credentials only fill empty fields"
// rule as remote captures. Called by every firewall bound method.
func (a *App) firewallResolve(connID, user, password string) (*firewall.ResolvedSSH, error) {
	resolve, err := a.connResolver()
	if err != nil {
		return nil, fmt.Errorf("connections unavailable: %w", err)
	}
	resolve = withRemoteCredOverride(resolve, connID, user, password)
	cfg, ok := resolve(connID)
	if !ok {
		return nil, fmt.Errorf("remote connection %q not found", connID)
	}
	if cfg.Host == "" || cfg.User == "" {
		return nil, fmt.Errorf("remote connection %q has no host/user", connID)
	}
	return &firewall.ResolvedSSH{
		Host:       cfg.Host,
		Port:       cfg.Port,
		User:       cfg.User,
		Password:   cfg.Password,
		AuthType:   cfg.AuthType,
		KeyPath:    cfg.KeyPath,
		KeyContent: cfg.KeyContent,
		IdentityID: cfg.IdentityId,
	}, nil
}

// FirewallProbe detects which firewall backend the remote host has and whether
// it is active. Returns an error wrapping firewall.ErrNotInstalled when neither
// firewalld nor ufw is present. user/password are inline credentials resolved
// by the frontend for a connection with nothing saved.
func (a *App) FirewallProbe(connID, user, password string) (*firewall.Status, error) {
	r, err := a.firewallResolve(connID, user, password)
	if err != nil {
		return nil, err
	}
	ev := map[string]any{"host": r.Host}
	status, err := a.optionalMgrs.firewallManager.Probe(r)
	ev["status"] = status
	if err != nil {
		if errors.Is(err, firewall.ErrNotInstalled) {
			a.emit(firewall.EventError, map[string]any{"host": r.Host, "message": err.Error()})
		}
		return status, err
	}
	a.emit(firewall.EventStatus, ev)
	return status, nil
}

// FirewallSetEnabled turns the detected firewall on (enable) or off (disable).
func (a *App) FirewallSetEnabled(connID, user, password string, enable bool) error {
	r, err := a.firewallResolve(connID, user, password)
	if err != nil {
		return err
	}
	if err := a.optionalMgrs.firewallManager.SetEnabled(r, enable); err != nil {
		return err
	}
	// Refresh status so the UI reflects the new active state.
	_, _ = a.FirewallProbe(connID, user, password)
	return nil
}

// FirewallSetAutoStart toggles whether the detected firewall starts on boot
// (systemctl enable/disable). It does not change the current runtime state or
// rules, so a lockout check is not needed.
func (a *App) FirewallSetAutoStart(connID, user, password string, enable bool) error {
	r, err := a.firewallResolve(connID, user, password)
	if err != nil {
		return err
	}
	if err := a.optionalMgrs.firewallManager.SetAutoStart(r, enable); err != nil {
		return err
	}
	// Refresh status so the UI reflects the new auto-start state.
	_, _ = a.FirewallProbe(connID, user, password)
	return nil
}

// FirewallSaveConfig writes the desired port rules to the server's persistent
// configuration. For firewalld this deliberately does not reload the runtime
// configuration; FirewallApplyConfig performs that separate step.
func (a *App) FirewallSaveConfig(connID, user, password string, rules []firewall.PortRule) error {
	r, err := a.firewallResolve(connID, user, password)
	if err != nil {
		return err
	}
	return a.optionalMgrs.firewallManager.SaveConfig(r, rules)
}

// FirewallApplyConfig reloads the persistent configuration into the running
// firewall after verifying that SSH cannot be locked out.
func (a *App) FirewallApplyConfig(connID, user, password string) error {
	r, err := a.firewallResolve(connID, user, password)
	if err != nil {
		return err
	}
	return a.optionalMgrs.firewallManager.ApplyConfig(r)
}

// FirewallListRules returns the current port rules for display.
func (a *App) FirewallListRules(connID, user, password string) ([]firewall.PortRule, error) {
	r, err := a.firewallResolve(connID, user, password)
	if err != nil {
		return nil, err
	}
	return a.optionalMgrs.firewallManager.ListRules(r)
}

// autotestUpdate drives the full update pipeline (check → download → verify →
// apply → restart) unattended. It is inert unless UNITERM_UPDATE_AUTOTEST=1;
// combine with UNITERM_UPDATE_API_BASE pointing at a local release server to
// end-to-end test a locally built old/new version pair:
//
//	run 1 (old binary): check → download → apply → relaunch itself with the
//	                    same env, then quit
//	run 2 (new binary): check finds no newer version → log PASS → exit 0
//
// The verdict is observable in ~/.uniterm/uniterm.log:
//
//	[autotest] APPLIED vX → vY
//	[autotest] PASS: running latest vY

// TestConnection returns a short human-readable description on success, or a
// readable error (never echoing the password) on failure.
func (a *App) TestConnection(config session.ConnectionConfig) (string, error) {
	// Resolve identity / proxy references for the protocols that consume them
	// (ssh-family). No-ops when not configured.
	mc, err := a.materializeIdentity(config)
	if err != nil {
		return "", err
	}
	mc, err = a.materializeProxy(mc)
	if err != nil {
		return "", err
	}

	switch mc.Type {
	case "k8s":
		return a.testK8sConnection(mc)
	case "container":
		return a.testContainerConnection(mc)
	default:
		// Honor the jump-host tunnel exactly like a real session connect
		// (CreateSession): establish the local forward first, point the
		// probe at the listener, then tear the tunnel down when done.
		if mc.TunnelSSHConnID != "" {
			key := uuid.New().String()
			if err := a.setupJumpHostTunnel(key, mc.Type, &mc); err != nil {
				return "", err
			}
			defer a.tunnelService.Stop(key)
		}
		return session.ProbeConnection(mc)
	}
}

// testContainerConnection probes the container engine reachability. Reuses the
// same building blocks as ContainerConnect (NewProvider + ValidateRuntime), but
// without registering a persistent connection. For SSH transport it loads the
// referenced SSH connection from the store, materializes its identity, dials,
// and runs the runtime probe on the remote host.

func (a *App) testContainerConnection(config session.ConnectionConfig) (string, error) {
	if a.connectionStore == nil {
		return "", fmt.Errorf("connection store not initialized")
	}
	rt := container.Runtime(config.ContainerRuntime)

	if config.ContainerTransport == "local" {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		runner := container.NewLocalRunner()
		if err := container.ValidateRuntime(ctx, rt, runner); err != nil {
			return "", err
		}
		return fmt.Sprintf("container: %s engine reachable locally", rt), nil
	}

	// SSH transport: resolve the referenced SSH connection.
	if config.ContainerSSHConnID == "" {
		return "", fmt.Errorf("referenced SSH connection missing")
	}
	data, err := a.connectionStore.Load()
	if err != nil {
		return "", err
	}
	var sshCfg *session.ConnectionConfig
	for _, c := range data.Connections {
		if c.ID == config.ContainerSSHConnID {
			sshCfg = &c
			break
		}
	}
	if sshCfg == nil {
		return "", fmt.Errorf("referenced SSH connection not found: %s", config.ContainerSSHConnID)
	}
	if sshCfg.AuthType == "identity" {
		m, err := a.materializeIdentity(*sshCfg)
		if err != nil {
			return "", err
		}
		sshCfg = &m
	}

	// Mirror ContainerConnect: honor the referenced connection's own jump-host
	// tunnel before dialing through it.
	if sshCfg.TunnelSSHConnID != "" && a.tunnelService != nil {
		key := uuid.New().String()
		if err := a.setupJumpHostTunnel(key, "container", sshCfg); err != nil {
			return "", err
		}
		defer a.tunnelService.Stop(key)
	}

	client, err := session.DialSSHClient(*sshCfg)
	if err != nil {
		return "", fmt.Errorf("container over ssh: %w", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	runner := container.NewSSHRunner(client)
	if err := container.ValidateRuntime(ctx, rt, runner); err != nil {
		return "", err
	}
	return fmt.Sprintf("container: %s engine reachable via ssh %s@%s", rt, sshCfg.User, sshCfg.Host), nil
}

// testK8sConnection probes the kubernetes apiserver by building a client from
// the kubeconfig (lazy, no I/O) and issuing a GET /version. Reuses ConnectWith /
// Request / Disconnect so auth, tunnel dial override and TLS all behave exactly
// like a real K8sConnect. An incorrect cluster name or credentials surface as
// a non-2xx status or a dial error.

func (a *App) testK8sConnection(config session.ConnectionConfig) (string, error) {
	if a.optionalMgrs.k8sManager == nil {
		return "", fmt.Errorf("k8s manager not initialized")
	}

	sourceIsPath := config.K8sConfigInline == ""
	source := config.K8sConfigInline
	if sourceIsPath {
		source = config.K8sConfigPath
	}
	raw, err := a.readKubeconfigSource(source, sourceIsPath)
	if err != nil {
		return "", err
	}
	contextName := config.K8sContext
	tunnelID := config.TunnelSSHConnID

	if tunnelID == "" {
		opts := k8s.ConnectOptions{}
		if config.ProxyId != "" {
			// The "system" sentinel resolves against the apiserver target, so
			// fill Host/Port from the kubeconfig when the form left them empty.
			if config.Host == "" || config.Port == 0 {
				if kc, err := k8s.ParseBytes(raw); err == nil {
					if host, port, err := k8sContextServerAddr(kc, contextName); err == nil {
						config.Host, config.Port = host, port
					}
				}
			}
			mc, err := a.materializeProxy(config)
			if err != nil {
				return "", err
			}
			if mc.Proxy != nil {
				opts.DialOverride = session.ProxyDialFunc(mc.Proxy)
			}
		}
		connID, err := a.optionalMgrs.k8sManager.ConnectWith(raw, contextName, opts)
		if err != nil {
			return "", err
		}
		defer a.optionalMgrs.k8sManager.Disconnect(connID)
		return a.probeK8sAPIServer(connID, contextName)
	}

	// SSH tunnel for k8s (mirrors K8sConnect).
	if a.tunnelService == nil || a.connectionStore == nil {
		return "", fmt.Errorf("tunnel service or connection store not initialized")
	}

	kc, err := k8s.ParseBytes(raw)
	if err != nil {
		return "", fmt.Errorf("kubeconfig: %w", err)
	}
	ctxName := contextName
	if ctxName == "" {
		ctxName = kc.CurrentContext
	}
	ctxEntry, ok := kc.Contexts[ctxName]
	if !ok {
		return "", fmt.Errorf("context %q not found", ctxName)
	}
	cluster, ok := kc.Clusters[ctxEntry.Cluster]
	if !ok {
		return "", fmt.Errorf("cluster %q not found", ctxEntry.Cluster)
	}
	targetHost, targetPort, err := k8s.ParseServerAddr(cluster.Server)
	if err != nil {
		return "", fmt.Errorf("parse apiserver url: %w", err)
	}

	tunnelKey := uuid.New().String()
	tunnelConfig := config
	tunnelConfig.Host, tunnelConfig.Port = targetHost, targetPort
	if err := a.setupJumpHostTunnel(tunnelKey, "k8s", &tunnelConfig); err != nil {
		return "", err
	}
	localPort := tunnelConfig.Port

	var dialer net.Dialer
	dialOverride := func(ctx context.Context, _, _ string) (net.Conn, error) {
		return dialer.DialContext(ctx, "tcp", k8s.LocalAddr(localPort))
	}
	onClose := func() { a.tunnelService.Stop(tunnelKey) }
	connID, err := a.optionalMgrs.k8sManager.ConnectWith(raw, contextName, k8s.ConnectOptions{
		PresetID:     tunnelKey,
		DialOverride: dialOverride,
		OnClose:      onClose,
	})
	if err != nil {
		a.tunnelService.Stop(tunnelKey)
		return "", err
	}
	defer a.optionalMgrs.k8sManager.Disconnect(connID)
	return a.probeK8sAPIServer(connID, contextName)
}

// probeK8sAPIServer issues a GET /version on an existing k8s connection and maps
// the result to a readable success/failure.

func (a *App) probeK8sAPIServer(connID, contextName string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	status, _, err := a.optionalMgrs.k8sManager.Request(ctx, connID, "GET", "/version", nil, "")
	if err != nil {
		return "", fmt.Errorf("k8s apiserver: %w", err)
	}
	if status >= 400 {
		label := contextName
		if label == "" {
			label = "current context"
		}
		return "", fmt.Errorf("k8s apiserver (%s) returned HTTP %d", label, status)
	}
	label := contextName
	if label == "" {
		label = "current context"
	}
	return fmt.Sprintf("k8s: connected to apiserver (context %q)", label), nil
}

var updateManager = update.NewManager()

func (a *App) autotestUpdate() {
	time.Sleep(4 * time.Second) // let the app + event plumbing settle
	if a.window != nil {
		a.window.Hide() // defensive: headless e2e runs must not flash a window
	}

	log.Writef("[autotest] start, current=%s", Version)

	info, err := update.Check(Version, "github")
	if err != nil {
		log.Writef("[autotest] CHECK FAILED: %v", err)
		os.Exit(2)
	}
	if !info.HasUpdate {
		log.Writef("[autotest] PASS: running latest %s", info.Latest)
		os.Exit(0)
	}

	log.Writef("[autotest] update available: %s -> %s (%d assets)", Version, info.Latest, len(info.Assets))

	if _, err := updateManager.Download(info.Assets, func(p update.Progress) {
		log.Writef("[autotest] progress: %s received=%d total=%d", p.Phase, p.Received, p.Total)
	}); err != nil {
		log.Writef("[autotest] DOWNLOAD FAILED: %v", err)
		os.Exit(3)
	}
	log.Writef("[autotest] download verified, applying")

	if err := updateManager.Apply(func(p update.Progress) {
		log.Writef("[autotest] APPLY FAILED: %v", err)
	}); err != nil {
		log.Writef("[autotest] APPLY FAILED: %v", err)
		os.Exit(4)
	}

	log.Writef("[autotest] APPLIED %s -> %s; relaunching same env", Version, info.Latest)
	relaunchPending.Store(true)
	a.app.Quit()
}
