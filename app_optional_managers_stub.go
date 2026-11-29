//go:build ssh_only
// +build ssh_only

package main

import (
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"

	"github.com/google/uuid"
	"github.com/ys-ll/uniterm/backend/platform"
	"github.com/ys-ll/uniterm/backend/session"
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
	return DataDirInfo{DataDir: a.dataDir, Type: "default", FirstRun: false}, nil
}

func (a *App) SetDataDir(kind, customDir string, migrate bool) error {
	return errOptionalFeature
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

func (a *App) OpenDirectoryDialog(startDir ...string) (string, error) {
	return "", errOptionalFeature
}

func (a *App) OpenMultipleFilesDialog(startDir ...string) ([]string, error) {
	return nil, errOptionalFeature
}

func (a *App) SaveFileDialogFiltered(title, defaultName, filterDisplayName, filterPattern string, startDir ...string) (string, error) {
	return "", errOptionalFeature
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

func (a *App) SaveFileDialog(defaultName string, startDir ...string) (string, error) {
	return "", errOptionalFeature
}

func (a *App) FrontendLog(tag string, message string) {}

func (a *App) OpenFileDialogFiltered(title, filterDisplayName, filterPattern string, startDir ...string) (string, error) {
	return "", errOptionalFeature
}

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
