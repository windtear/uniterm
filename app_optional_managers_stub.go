//go:build ssh_only
// +build ssh_only

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"

	"github.com/google/uuid"
	"github.com/ys-ll/uniterm/backend/credentials"
	"github.com/ys-ll/uniterm/backend/log"
	"github.com/ys-ll/uniterm/backend/platform"
	"github.com/ys-ll/uniterm/backend/session"
	"github.com/ys-ll/uniterm/backend/store"
)

type optionalManagers struct{}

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

func newOptionalManagers() *optionalManagers { return nil }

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

// TestConnection keeps the SSH-family / local terminal probe path available
// in SSH-only builds. K8s and container probes live in the non-ssh_only
// optional managers implementation.
func (a *App) TestConnection(config session.ConnectionConfig) (string, error) {
	mc, err := a.materializeIdentity(config)
	if err != nil {
		return "", err
	}
	mc, err = a.materializeProxy(mc)
	if err != nil {
		return "", err
	}

	if mc.TunnelSSHConnID != "" {
		key := uuid.New().String()
		if err := a.setupJumpHostTunnel(key, mc.Type, &mc); err != nil {
			return "", err
		}
		defer a.tunnelService.Stop(key)
	}
	return session.ProbeConnection(mc)
}

func (a *App) GetPlatform() string { return goruntime.GOOS }

func (a *App) RelaunchApp() {
	if a.app == nil {
		return
	}
	relaunchPending.Store(true)
	a.app.Quit()
}

func (a *App) SetMonitorSections(sessionID string, sections map[string]bool) {
	// Monitor panels are excluded in SSH-only builds; this keeps the binding
	// exported without touching an absent monitor session.
}

func (a *App) GetDataDirInfo() (DataDirInfo, error) {
	if a.dataDir == "" {
		return DataDirInfo{DataDir: "", Type: "default", FirstRun: true}, nil
	}
	return DataDirInfo{DataDir: a.dataDir, Type: a.dataDirType(), FirstRun: false}, nil
}

// SetDataDir restores the desktop data-directory picker in SSH-only builds.
// The system/default directory is intentionally unavailable; portable and
// explicit custom directories remain selectable.
func (a *App) SetDataDir(kind, customDir string, migrate bool) error {
	if kind == "default" {
		return errors.New("system default data directory is unavailable in SSH-only build")
	}
	target, err := dataDirFor(kind, customDir)
	if err != nil {
		return err
	}
	if a.dataDir != "" && dataDirContains(a.dataDir, target) {
		return fmt.Errorf("the chosen directory is the current data dir (or inside it): %s", target)
	}
	if !isWritable(target) {
		return fmt.Errorf("directory not writable: %s", target)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}

	if a.dataDir == "" {
		a.dataDir = target
		if err := store.WriteBootstrap(kind, customDir); err != nil {
			log.Writef("bootstrap write failed (data dir pointer): %v", err)
		}
		a.initStores(target, false)
		a.emit("app:dataDirReady", target)
		return nil
	}

	if migrate {
		if err := copyDir(a.dataDir, target); err != nil {
			return err
		}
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
	if migrate {
		if err := removeDataDir(a.dataDir); err != nil {
			return err
		}
	}
	return errors.New("restart required")
}

func (a *App) dataDirType() string {
	if dd, err := store.ResolveDataDir(); err == nil {
		return dd.Type
	}
	return "custom"
}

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

func dataDirFor(kind, customDir string) (string, error) {
	switch kind {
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
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	if err := os.WriteFile(probe, []byte("x"), 0o600); err != nil {
		return false
	}
	_ = os.Remove(probe)
	return true
}

func removeDataDir(src string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if path == src {
			return nil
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
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
}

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
		return true
	}
	probe := credentials.New(target, credentialKeychain())
	if err := probe.AutoUnlock(); err != nil {
		return false
	}
	return probe.Status().Unlocked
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
		return errOptionalFeature
	}
	return a.credentialStore.Setup(mode, masterPassword)
}

func (a *App) UnlockCredentials(masterPassword string) error {
	if a.credentialStore == nil {
		return errOptionalFeature
	}
	return a.credentialStore.Unlock(masterPassword)
}

func (a *App) SwitchCredentialMode(targetMode, masterPassword string) error {
	return errOptionalFeature
}

func (a *App) ChangeMasterPassword(oldPassword, newPassword string) error {
	return errOptionalFeature
}

func (a *App) ResetCredentials() error {
	if a.credentialStore == nil {
		return errOptionalFeature
	}
	a.credentialStore.SetKey(nil)
	return nil
}

func (a *App) K8sExecSession(connID, namespace, pod, container string) (*session.SessionInfo, error) {
	return nil, errOptionalFeature
}

func (a *App) ContainerExecSession(connectionID, containerID, shell string) (*session.SessionInfo, error) {
	return nil, errOptionalFeature
}

func (a *App) QuitApp() {
	if a.app == nil {
		return
	}
	a.app.Quit()
}

func (a *App) LaunchMstsc(config session.ConnectionConfig) error {
	return errOptionalFeature
}

func (a *App) GetSaveTempPath(fileName string) (string, error) {
	name := filepath.Base(strings.ReplaceAll(fileName, "\\", "/"))
	if name == "" || name == "." || name == ".." {
		name = "export.bin"
	}
	dir := filepath.Join(os.TempDir(), "save")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, strings.ReplaceAll(name, string(filepath.Separator), "_")), nil
}

func (a *App) FrontendLog(tag string, message string) {}

func (a *App) OpenKubeconfigFile() (string, error) {
	return "", errOptionalFeature
}

func (a *App) ListSerialPorts() ([]string, error) {
	return nil, errOptionalFeature
}

func (a *App) GetDefaultSSHKeyPaths() []string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil
	}
	sshDir := filepath.Join(home, ".ssh")
	var paths []string
	for _, name := range []string{"id_ed25519", "id_rsa", "id_ecdsa", "id_dsa"} {
		if p := filepath.Join(sshDir, name); fileExists(p) {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		paths = append(paths, filepath.Join(sshDir, "id_rsa"))
	}
	return paths
}

func (a *App) GetAllFonts() ([]platform.FontInfo, error) {
	return nil, nil
}
