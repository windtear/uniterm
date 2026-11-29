//go:build !ssh_only
// +build !ssh_only

package sync

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-git/go-git/v5/plumbing"
	ggittransport "github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/ys-ll/uniterm/backend/log"
	"github.com/ys-ll/uniterm/backend/utils"
)

func (s *SyncService) Sync() (*SyncResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.requireUnlocked(); err != nil {
		return nil, err
	}

	config, err := s.configStore.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if config.Backend != "" && config.Backend != "git" {
		if !snapshotConfigured(config) {
			return nil, fmt.Errorf("sync not configured: %s remote not set", config.Backend)
		}
		secret, _ := s.keychain.GetRemoteSecret(config.Backend)
		backend, err := s.newRemoteBackend(config.Backend, config.Remote, secret, nil)
		if err != nil {
			return nil, err
		}
		defer closeBackend(backend)
		return s.syncSnapshot(backend)
	}
	if config.RepoURL == "" {
		return nil, fmt.Errorf("sync not configured: repo URL not set")
	}

	encKey, err := s.keychain.GetEncryptionKey()
	if err != nil {
		return nil, fmt.Errorf("encryption key: %w", err)
	}

	username := config.Username
	token := s.getToken()
	files := s.effectiveFiles()

	// 1. Clone or open repo.
	repo, err := CloneOrOpen(s.repoPath, config.RepoURL, config.Branch, username, token)
	if err != nil {
		s.updateLastSyncResult("failed", fmt.Sprintf("open repo: %v", err))
		return nil, fmt.Errorf("open repo: %w", err)
	}

	// SYNC-P1-11: a key that cannot open the existing ciphertext (wrong
	// master password, corrupted blob) must abort the sync before any
	// locally-derived ciphertext can be pushed over the only good copy.
	if repoHasFiles(s.repoPath) {
		if err := verifyDecryption(s.repoPath, encKey); err != nil {
			s.updateLastSyncResult("password_mismatch", err.Error())
			return nil, err
		}
	}

	// 2. Fetch on a truly empty remote returns ErrEmptyRemoteRepository —
	// treat as "remote has no branch yet", not as an error.
	if err := repo.Fetch(username, token); err != nil {
		if !errors.Is(err, ggittransport.ErrEmptyRemoteRepository) {
			s.updateLastSyncResult("failed", fmt.Sprintf("fetch: %v", err))
			return nil, fmt.Errorf("fetch: %w", err)
		}
	}

	heads, err := repo.ResolveBranchHeads(config.Branch)
	if err != nil {
		s.updateLastSyncResult("failed", fmt.Sprintf("resolve heads: %v", err))
		return nil, fmt.Errorf("resolve heads: %w", err)
	}

	// 3. Bootstrap cases.
	if heads.Local == nil && heads.Remote == nil {
		// Nothing anywhere: publish the local config as the initial commit.
		return s.pushLocalConfig(repo, encKey, username, token)
	}
	if heads.Local == nil {
		// Fresh local repo — adopt the remote silently.
		if err := repo.ResetToRemote(config.Branch); err != nil {
			s.updateLastSyncResult("failed", fmt.Sprintf("reset: %v", err))
			return nil, fmt.Errorf("reset: %w", err)
		}
		if err := decryptStoresScoped(s.stores, files, s.repoPath, encKey); err != nil {
			s.updateLastSyncResult("failed", fmt.Sprintf("decrypt files: %v", err))
			return nil, fmt.Errorf("decrypt files: %w", err)
		}
		s.updateLastSyncResult("success", "")
		return &SyncResult{Direction: SyncPull, Message: "配置已下载"}, nil
	}
	if heads.Remote == nil {
		// The remote branch does not exist (wiped or force-emptied) —
		// re-publish the local config on top of it.
		return s.pushLocalConfig(repo, encKey, username, token)
	}

	// 4. Heads in sync — only local data drift can require a push.
	if *heads.Local == *heads.Remote {
		same, err := s.dataMatchesCommit(files, repo, encKey, *heads.Local)
		if err != nil {
			s.updateLastSyncResult("failed", err.Error())
			return nil, err
		}
		if same {
			s.updateLastSyncResult("success", "")
			return &SyncResult{Message: "已是最新"}, nil
		}
		return s.pushLocalConfig(repo, encKey, username, token)
	}

	// 5. Heads diverged or fast-forwardable — three-way content analysis
	// against the merge base, so "only the remote moved" is a silent pull
	// and only a genuine both-sides edit surfaces the conflict dialog.
	base, err := repo.MergeBase(*heads.Local, *heads.Remote)
	if err != nil {
		s.updateLastSyncResult("failed", fmt.Sprintf("merge base: %v", err))
		return nil, fmt.Errorf("merge base: %w", err)
	}

	// History rewritten on another device (compaction force-push, manual
	// rewrite): no common ancestor exists. Compare the two sides' contents
	// directly — identical → silently re-anchor on the remote head;
	// different → the conflict dialog. Either way the device re-anchors
	// and shares history again afterwards.
	if base == nil {
		remoteDir, cleanupRemote, err := s.decryptCommitToDir(files, repo, encKey, heads.Remote)
		if err != nil {
			s.updateLastSyncResult("failed", err.Error())
			return nil, err
		}
		defer cleanupRemote()
		same, err := storesMatchDir(s.stores, files, remoteDir)
		if err != nil {
			s.updateLastSyncResult("failed", err.Error())
			return nil, err
		}
		if same {
			if err := repo.ResetToRemote(config.Branch); err != nil {
				s.updateLastSyncResult("failed", fmt.Sprintf("reset: %v", err))
				return nil, fmt.Errorf("reset: %w", err)
			}
			s.updateLastSyncResult("success", "")
			return &SyncResult{Message: "已是最新"}, nil
		}
		localTime, err := repo.CommitTime(*heads.Local)
		if err != nil {
			s.updateLastSyncResult("failed", err.Error())
			return nil, err
		}
		remoteTime, err := repo.CommitTime(*heads.Remote)
		if err != nil {
			s.updateLastSyncResult("failed", err.Error())
			return nil, err
		}
		s.updateLastSyncResult("conflict", "")
		return &SyncResult{
			Direction: SyncConflict,
			Conflict:  &ConflictInfo{LocalTime: localTime, RemoteTime: remoteTime},
		}, nil
	}

	baseDir, cleanupBase, err := s.decryptCommitToDir(files, repo, encKey, base)
	if err != nil {
		s.updateLastSyncResult("failed", err.Error())
		return nil, err
	}
	defer cleanupBase()
	remoteDir, cleanupRemote, err := s.decryptCommitToDir(files, repo, encKey, heads.Remote)
	if err != nil {
		s.updateLastSyncResult("failed", err.Error())
		return nil, err
	}
	defer cleanupRemote()

	// The local side is the store's canonical export; base/remote are
	// decrypted commit copies, so both sides are plaintext here.
	localSame, err := storesMatchDir(s.stores, files, baseDir)
	if err != nil {
		s.updateLastSyncResult("failed", err.Error())
		return nil, err
	}
	localChanged := !localSame
	remoteChanged, err := dirsDiffer(files, remoteDir, baseDir)
	if err != nil {
		s.updateLastSyncResult("failed", err.Error())
		return nil, err
	}

	switch {
	case !localChanged && !remoteChanged:
		// Content identical on both sides, heads diverged anyway (e.g.
		// re-encrypt noise from older builds) — heal the history
		// silently; no data changes.
		if err := repo.ResetToRemote(config.Branch); err != nil {
			s.updateLastSyncResult("failed", fmt.Sprintf("reset: %v", err))
			return nil, fmt.Errorf("reset: %w", err)
		}
		s.updateLastSyncResult("success", "")
		return &SyncResult{Message: "已是最新"}, nil

	case localChanged && !remoteChanged:
		// Only the local content is newer. Re-anchor the clone on the
		// remote head and publish the local content as one commit on top
		// of it, so the push is a fast-forward (any unpushed local
		// commits are squashed — they were never shared).
		if err := repo.ResetToRemote(config.Branch); err != nil {
			s.updateLastSyncResult("failed", fmt.Sprintf("reset: %v", err))
			return nil, fmt.Errorf("reset: %w", err)
		}
		return s.pushLocalConfig(repo, encKey, username, token)

	case !localChanged && remoteChanged:
		// Only the remote moved — silent pull.
		if err := repo.ResetToRemote(config.Branch); err != nil {
			s.updateLastSyncResult("failed", fmt.Sprintf("reset: %v", err))
			return nil, fmt.Errorf("reset: %w", err)
		}
		if err := decryptStoresScoped(s.stores, files, s.repoPath, encKey); err != nil {
			s.updateLastSyncResult("failed", fmt.Sprintf("decrypt files: %v", err))
			return nil, fmt.Errorf("decrypt files: %w", err)
		}
		s.updateLastSyncResult("success", "")
		return &SyncResult{Direction: SyncPull, Message: "配置已下载"}, nil

	default:
		// Both sides changed content since the merge base — a genuine
		// conflict; let the user pick a direction.
		localTime, err := repo.CommitTime(*heads.Local)
		if err != nil {
			s.updateLastSyncResult("failed", err.Error())
			return nil, err
		}
		remoteTime, err := repo.CommitTime(*heads.Remote)
		if err != nil {
			s.updateLastSyncResult("failed", err.Error())
			return nil, err
		}
		s.updateLastSyncResult("conflict", "")
		return &SyncResult{
			Direction: SyncConflict,
			Conflict: &ConflictInfo{
				LocalTime:  localTime,
				RemoteTime: remoteTime,
			},
		}, nil
	}
}

const (
	// compactionThreshold is the first-parent depth at which sync history
	// is rewritten down to compactionKeep commits. Encrypted config blobs
	// do not delta-compress, so every commit stores a near-full copy of
	// all files and repo size grows as ≈ commits × full-size.
	compactionThreshold = 50
	// compactionKeep is how many recent commits survive a rewrite.
	compactionKeep = 10
)

// maybeCompactHistory bounds the sync repo size: once the first-parent
// depth reaches compactionThreshold, the remote history is rewritten down
// to the most recent compactionKeep commits, force-pushed, and the local
// clone is rebuilt (go-git cannot gc old objects, so only a fresh clone
// sheds them).
//
// Best-effort by contract: any failure logs and skips the round —
// compaction never fails or blocks the sync that triggered it. Callers
// must hold s.mu.
func (s *SyncService) maybeCompactHistory() {
	config, err := s.configStore.Load()
	if err != nil || config.RepoURL == "" {
		return
	}
	username := config.Username
	token := s.getToken()

	repo, err := CloneOrOpen(s.repoPath, config.RepoURL, config.Branch, username, token)
	if err != nil {
		log.Writef("sync compaction: open repo: %v", err)
		return
	}
	depth, err := repo.CommitDepth()
	if err != nil {
		log.Writef("sync compaction: depth: %v", err)
		return
	}
	if depth < compactionThreshold {
		return
	}
	// The force-push below replaces remote history wholesale. If another
	// device pushed between our own push and this rewrite, force-pushing
	// would silently orphan its commit and surface a spurious conflict
	// there. Right after a successful push the two heads must be equal —
	// anything else means the remote moved, so skip the round.
	if err := repo.Fetch(username, token); err != nil && !errors.Is(err, ggittransport.ErrEmptyRemoteRepository) {
		log.Writef("sync compaction: fetch: %v", err)
		return
	}
	heads, err := repo.ResolveBranchHeads(config.Branch)
	if err != nil {
		log.Writef("sync compaction: resolve heads: %v", err)
		return
	}
	if heads.Local == nil || heads.Remote == nil || *heads.Local != *heads.Remote {
		log.Writef("sync compaction: remote head moved since push, skipping round")
		return
	}
	// Remember the pre-rewrite head: if the force-push below fails, the
	// branch must be restored, or local and remote are half-rewritten —
	// no common ancestor — and the next sync surfaces a spurious conflict.
	prevHead, err := repo.HeadRef()
	if err != nil {
		log.Writef("sync compaction: head: %v", err)
		return
	}
	if err := repo.RewriteHistory(compactionKeep); err != nil {
		log.Writef("sync compaction: rewrite: %v", err)
		return
	}
	if err := repo.PushForce(username, token); err != nil {
		log.Writef("sync compaction: force push: %v", err)
		if refErr := repo.RestoreHead(prevHead.Name(), prevHead.Hash()); refErr != nil {
			log.Writef("sync compaction: restore head: %v", refErr)
		}
		return
	}
	// Rebuild the clone from scratch — the only way to shed the old
	// objects; go-git cannot prune them.
	if err := os.RemoveAll(s.repoPath); err != nil {
		log.Writef("sync compaction: remove clone: %v", err)
		return
	}
	if _, err := CloneOrOpen(s.repoPath, config.RepoURL, config.Branch, username, token); err != nil {
		log.Writef("sync compaction: re-clone: %v", err)
		return
	}
	log.Writef("sync compaction: depth %d → %d commits", depth, compactionKeep)
}

// pushLocalConfig encrypts the local config into the repo, commits it on
// top of the current HEAD and pushes.
func (s *SyncService) pushLocalConfig(repo *GitRepo, encKey []byte, username, token string) (*SyncResult, error) {
	files := s.effectiveFiles()
	if err := encryptStoresScoped(s.stores, files, s.repoPath, encKey, nil); err != nil {
		s.updateLastSyncResult("failed", fmt.Sprintf("encrypt files: %v", err))
		return nil, fmt.Errorf("encrypt files: %w", err)
	}
	if _, err := repo.StageAndCommitFiles(commitMsg("uniTerm config sync"), files); err != nil {
		s.updateLastSyncResult("failed", fmt.Sprintf("commit: %v", err))
		return nil, fmt.Errorf("commit: %w", err)
	}
	if err := repo.Push(username, token); err != nil {
		s.updateLastSyncResult("failed", fmt.Sprintf("push: %v", err))
		return nil, fmt.Errorf("push: %w", err)
	}
	s.updateLastSyncResult("success", "")
	s.maybeCompactHistory()
	return &SyncResult{Direction: SyncPush, Message: "配置已上传"}, nil
}

// dataMatchesCommit compares the local config dir with the config as
// committed at hash over the given files. A decrypt error is surfaced, not
// swallowed (SYNC-P1-11).
func (s *SyncService) dataMatchesCommit(files []string, repo *GitRepo, encKey []byte, hash plumbing.Hash) (bool, error) {
	dir, cleanup, err := s.decryptCommitToDir(files, repo, encKey, &hash)
	if err != nil {
		return false, err
	}
	defer cleanup()
	same, err := storesMatchDir(s.stores, files, dir)
	if err != nil {
		return false, err
	}
	return same, nil
}

// decryptCommitToDir extracts the given files as committed at hash and
// decrypts them into a fresh temp dir. A nil hash yields an empty dir
// (nothing committed at that side). The caller owns cleanup via the
// returned function.
func (s *SyncService) decryptCommitToDir(files []string, repo *GitRepo, encKey []byte, hash *plumbing.Hash) (string, func(), error) {
	cipherDir, err := os.MkdirTemp("", "sync-cipher-")
	if err != nil {
		return "", nil, err
	}
	plainDir, err := os.MkdirTemp("", "sync-plain-")
	if err != nil {
		os.RemoveAll(cipherDir)
		return "", nil, err
	}
	cleanup := func() {
		os.RemoveAll(cipherDir)
		os.RemoveAll(plainDir)
	}
	if hash != nil {
		if err := repo.ExtractCommitFilesIn(*hash, files, cipherDir); err != nil {
			cleanup()
			return "", nil, err
		}
		if err := DecryptConfigFilesScoped(files, cipherDir, plainDir, encKey); err != nil {
			cleanup()
			return "", nil, fmt.Errorf("decrypt commit: %w", err)
		}
	}
	return plainDir, cleanup, nil
}

// dirsDiffer reports whether the two decrypted config directories differ
// over the given files.
func dirsDiffer(files []string, a, b string) (bool, error) {
	same, err := compareConfigDirs(files, a, b)
	if err != nil {
		return false, err
	}
	return !same, nil
}

// ResolveConflict handles a conflict by forcing push or reset.
func (s *SyncService) ResolveConflict(useLocal bool) (*SyncResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.requireUnlocked(); err != nil {
		return nil, err
	}

	config, err := s.configStore.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if config.Backend != "" && config.Backend != "git" {
		if !snapshotConfigured(config) {
			return nil, fmt.Errorf("sync not configured: %s remote not set", config.Backend)
		}
		secret, _ := s.keychain.GetRemoteSecret(config.Backend)
		backend, err := s.newRemoteBackend(config.Backend, config.Remote, secret, nil)
		if err != nil {
			return nil, err
		}
		defer closeBackend(backend)
		return s.resolveConflictSnapshot(backend, useLocal)
	}
	username := config.Username
	token := s.getToken()
	files := s.effectiveFiles()

	repo, err := CloneOrOpen(s.repoPath, config.RepoURL, config.Branch, username, token)
	if err != nil {
		return nil, fmt.Errorf("open repo: %w", err)
	}

	encKey, err := s.keychain.GetEncryptionKey()
	if err != nil {
		return nil, fmt.Errorf("encryption key: %w", err)
	}

	// SYNC-P1-11: same guard as Sync — a key that cannot open the
	// existing ciphertext must abort before anything is pushed.
	if repoHasFiles(s.repoPath) {
		if err := verifyDecryption(s.repoPath, encKey); err != nil {
			s.updateLastSyncResult("password_mismatch", err.Error())
			return nil, err
		}
	}

	// Learn the remote state first — same ordering rule as Sync.
	if err := repo.Fetch(username, token); err != nil {
		if !errors.Is(err, ggittransport.ErrEmptyRemoteRepository) {
			return nil, fmt.Errorf("fetch: %w", err)
		}
	}
	heads, err := repo.ResolveBranchHeads(config.Branch)
	if err != nil {
		return nil, fmt.Errorf("resolve heads: %w", err)
	}

	if useLocal {
		// Re-anchor the clone on the remote head and publish the local
		// content as one commit on top of it. The push is then a
		// fast-forward — force-pushing here orphaned the other machines'
		// heads and made them conflict again on their next open, creating
		// an endless resolve-conflict ping-pong.
		if heads.Remote != nil {
			if err := repo.ResetToRemote(config.Branch); err != nil {
				return nil, fmt.Errorf("reset: %w", err)
			}
		}
		if err := encryptStoresScoped(s.stores, files, s.repoPath, encKey, nil); err != nil {
			return nil, fmt.Errorf("encrypt files: %w", err)
		}
		if _, err := repo.StageAndCommitFiles(commitMsg("uniTerm config sync (resolve conflict)"), files); err != nil {
			return nil, fmt.Errorf("commit: %w", err)
		}
		if err := repo.Push(username, token); err != nil {
			return nil, fmt.Errorf("push: %w", err)
		}
		s.updateLastSyncResult("success", "")
		s.maybeCompactHistory()
		return &SyncResult{Direction: SyncPush, Message: "已用本地配置覆盖远端"}, nil
	}

	if heads.Remote != nil {
		if err := repo.ResetToRemote(config.Branch); err != nil {
			return nil, fmt.Errorf("reset: %w", err)
		}
	}
	if err := decryptStoresScoped(s.stores, files, s.repoPath, encKey); err != nil {
		return nil, fmt.Errorf("decrypt files: %w", err)
	}

	s.updateLastSyncResult("success", "")
	return &SyncResult{Direction: SyncPull, Message: "已用远端配置覆盖本地"}, nil
}

// TestConnection verifies the sync backend is reachable with stored credentials.
func (s *SyncService) TestConnection() error {
	config, err := s.configStore.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if config.Backend != "" && config.Backend != "git" {
		if !snapshotConfigured(config) {
			return utils.UserErr("repo_not_configured")
		}
		secret, _ := s.keychain.GetRemoteSecret(config.Backend)
		backend, err := s.newRemoteBackend(config.Backend, config.Remote, secret, nil)
		if err != nil {
			return err
		}
		defer closeBackend(backend)
		return backend.Probe()
	}
	if config.RepoURL == "" {
		return utils.UserErr("repo_not_configured")
	}
	username := config.Username
	token := s.getToken()
	return TestConnection(config.RepoURL, username, token)
}

// TestRemote probes a snapshot remote with form-provided values, without
// touching the stored configuration — the add-repo dialog's test button.
// Unlike TestConnection it never reads sync-config.json, so it can verify
// a candidate remote before the user commits to it.
func (s *SyncService) TestRemote(backend string, remote RemoteConfig, secret string) error {
	b, err := s.newRemoteBackend(backend, remote, secret, nil)
	if err != nil {
		return err
	}
	defer closeBackend(b)
	return b.Probe()
}

func (s *SyncService) ConfigureRepo(repoURL, username, token, masterPassword string) (*SyncResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.requireUnlocked(); err != nil {
		return nil, err
	}

	repo, err := CloneOrOpen(s.repoPath, repoURL, "main", username, token)
	if err != nil {
		return nil, fmt.Errorf("clone/open repo: %w", err)
	}
	files := s.effectiveFiles()

	// Check if remote has .sync-salt
	salt, err := ReadSaltFile(s.repoPath)
	if err != nil {
		return nil, fmt.Errorf("read salt: %w", err)
	}

	var encKey []byte
	if salt != nil {
		// Existing repo: verify password, then compare remote vs local
		encKey = DeriveKey(masterPassword, salt)
		if err := verifyDecryption(s.repoPath, encKey); err != nil {
			return nil, utils.UserErr("master_password_mismatch")
		}

		if err := s.keychain.StoreEncryptionKey(encKey); err != nil {
			return nil, fmt.Errorf("store encryption key: %w", err)
		}

		// Decrypt remote to temp dir for comparison
		tmpDir, err := os.MkdirTemp("", "sync-compare")
		if err != nil {
			return nil, fmt.Errorf("create temp dir: %w", err)
		}
		defer os.RemoveAll(tmpDir)

		if err := DecryptConfigFilesScoped(files, s.repoPath, tmpDir, encKey); err != nil {
			return nil, fmt.Errorf("decrypt remote for comparison: %w", err)
		}

		localEmpty := isConfigDirEmpty(files, s.dataDir)
		remoteEmpty := isConfigDirEmpty(files, tmpDir)

		if localEmpty {
			// Local has no config — pull remote to local
			if err := decryptStoresScoped(s.stores, files, s.repoPath, encKey); err != nil {
				return nil, fmt.Errorf("decrypt files: %w", err)
			}
			// Carry over device-local fields: re-configuring the repo must
			// not wipe this device's sync scope or auto-sync setting.
			prev, _ := s.configStore.Load()
			cfg := SyncConfig{
				RepoURL:   repoURL,
				Branch:    "main",
				Username:  username,
				AutoSync:  prev.AutoSync,
				SyncScope: prev.SyncScope,
			}
			if token != "" {
				_ = s.keychain.SetGitToken(token)
			}
			_ = s.configStore.Save(cfg)
			s.updateLastSyncResult("success", "")
			return &SyncResult{Direction: SyncPull, Message: "仓库配置成功，已从远端同步配置"}, nil
		}
		if !remoteEmpty {
			// Both have data — compare
			same, err := storesMatchDir(s.stores, files, tmpDir)
			if err != nil {
				return nil, fmt.Errorf("compare configs: %w", err)
			}
			if !same {
				// Carry over device-local fields: re-configuring the repo
				// must not wipe this device's sync scope or auto-sync setting.
				prev, _ := s.configStore.Load()
				cfg := SyncConfig{
					RepoURL:   repoURL,
					Branch:    "main",
					Username:  username,
					AutoSync:  prev.AutoSync,
					SyncScope: prev.SyncScope,
				}
				if token != "" {
					_ = s.keychain.SetGitToken(token)
				}
				_ = s.configStore.Save(cfg)
				localTime := getConfigModTime(s.dataDir)
				remoteTime := getConfigModTime(tmpDir)
				s.updateLastSyncResult("conflict", "")
				return &SyncResult{
					Direction: SyncConflict,
					Message:   "本地和远端配置不一致，请选择覆盖方向",
					Conflict: &ConflictInfo{
						LocalTime:  localTime,
						RemoteTime: remoteTime,
					},
				}, nil
			}
			// Same — save config then return, no need to re-encrypt/push
			// Carry over device-local fields: re-configuring the repo must
			// not wipe this device's sync scope or auto-sync setting.
			prev, _ := s.configStore.Load()
			cfg := SyncConfig{
				RepoURL:   repoURL,
				Branch:    "main",
				Username:  username,
				AutoSync:  prev.AutoSync,
				SyncScope: prev.SyncScope,
			}
			if token != "" {
				_ = s.keychain.SetGitToken(token)
			}
			_ = s.configStore.Save(cfg)
			if err := decryptStoresScoped(s.stores, files, s.repoPath, encKey); err != nil {
				return nil, fmt.Errorf("decrypt files: %w", err)
			}
			s.updateLastSyncResult("success", "")
			return &SyncResult{Message: "仓库配置成功"}, nil
		}
		// Remote is empty — fall through to encrypt and push below
	} else {
		// New repo: generate salt, derive key
		salt, err = GenerateSalt()
		if err != nil {
			return nil, fmt.Errorf("generate salt: %w", err)
		}
		encKey = DeriveKey(masterPassword, salt)
		if err := WriteSaltFile(s.repoPath, salt); err != nil {
			return nil, fmt.Errorf("write salt: %w", err)
		}

		if err := s.keychain.StoreEncryptionKey(encKey); err != nil {
			return nil, fmt.Errorf("store encryption key: %w", err)
		}
	}

	// Encrypt and push local config
	if err := encryptStoresScoped(s.stores, files, s.repoPath, encKey, nil); err != nil {
		return nil, fmt.Errorf("encrypt files: %w", err)
	}

	if _, err := repo.StageAndCommitFiles(commitMsg("uniTerm config sync"), files); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	if err := repo.PushToBranch("main", username, token); err != nil {
		// Pull first then push
		if pullErr := repo.Pull(username, token); pullErr == nil {
			if pushErr := repo.PushToBranch("main", username, token); pushErr != nil {
				return nil, fmt.Errorf("push: %w", pushErr)
			}
		} else {
			return nil, fmt.Errorf("push: %w", err)
		}
	}

	// Carry over device-local fields: re-configuring the repo must not
	// wipe this device's sync scope or auto-sync setting.
	prev, _ := s.configStore.Load()
	cfg := SyncConfig{
		RepoURL:   repoURL,
		Branch:    "main",
		Username:  username,
		AutoSync:  prev.AutoSync,
		SyncScope: prev.SyncScope,
	}
	if token != "" {
		if err := s.keychain.SetGitToken(token); err != nil {
			return nil, fmt.Errorf("store token: %w", err)
		}
	}
	if err := s.configStore.Save(cfg); err != nil {
		return nil, fmt.Errorf("save config: %w", err)
	}

	// Decrypt remote files to local
	if err := decryptStoresScoped(s.stores, files, s.repoPath, encKey); err != nil {
		return nil, fmt.Errorf("decrypt files: %w", err)
	}

	// Compaction deletes and re-clones s.repoPath best-effort, so it must
	// run after the last use of that directory in this function.
	s.maybeCompactHistory()

	s.updateLastSyncResult("success", "")
	return &SyncResult{Direction: SyncPush, Message: "仓库配置成功"}, nil
}

// getConfigModTime returns the latest modification time of config files in a directory.
func (s *SyncService) VerifySyncPassword(password, username, token string) error {
	config, err := s.configStore.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if config.RepoURL == "" {
		return fmt.Errorf("no repo configured")
	}

	if token == "" {
		token = s.getToken()
	}

	// 1. Verify the new credentials can reach the remote
	if err := TestConnection(config.RepoURL, username, token); err != nil {
		return fmt.Errorf("cannot reach remote: %w", err)
	}

	// 2. Open repo and fetch latest encrypted files with validated credentials
	repo, err := CloneOrOpen(s.repoPath, config.RepoURL, config.Branch, username, token)
	if err != nil {
		return fmt.Errorf("open repo: %w", err)
	}
	_ = repo.Fetch(username, token)

	// 3. Derive or load key and verify it can decrypt the remote config
	salt, err := ReadSaltFile(s.repoPath)
	if err != nil {
		return fmt.Errorf("read salt: %w", err)
	}
	if salt == nil {
		return utils.UserErr("salt_missing")
	}

	var key []byte
	if password == "" {
		key, err = s.keychain.GetEncryptionKey()
		if err != nil {
			return ErrWrongSyncPassword
		}
	} else {
		key = DeriveKey(password, salt)
	}

	// Try each scoped file on the remote, then the local mirror — the
	// scope may legitimately exclude any specific file.
	files := s.effectiveFiles()
	var encrypted []byte
	for _, name := range files {
		data, rerr := repo.ReadRemoteFile(config.Branch, name)
		if rerr == nil && len(data) > 0 {
			encrypted = data
			break
		}
	}
	if encrypted == nil {
		for _, name := range files {
			data, rerr := os.ReadFile(filepath.Join(s.repoPath, name))
			if rerr == nil && len(data) > 0 {
				encrypted = data
				break
			}
		}
	}
	if encrypted == nil {
		// No scoped ciphertext on the remote or local mirror — an empty
		// repo also lands here (pre-existing semantics).
		return ErrWrongSyncPassword
	}

	if _, err := decryptBytes(string(encrypted), key); err != nil {
		return ErrWrongSyncPassword
	}
	return nil
}

// ChangePassword re-encrypts every ciphertext file present in the repo
// with a new master password and a fresh random salt. The rotation is
// repo-global because the salt is repo-global: every device derives its
// key from the same salt, so no ciphertext may survive under the old key.
// A new salt is required so PBKDF2 work cannot be
// amortized across old and new passwords (SYNC-P1-6). The repo's existing
// ciphertext is decrypted with the old key and re-encrypted with the new
// key via a temp-then-rename pattern, so a crash mid-rotation leaves the
// repo decryptable with the old key.
func (s *SyncService) ChangePassword(oldPassword, newPassword string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	config, err := s.configStore.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if config.Backend == "webdav" {
		return s.changePasswordSnapshot(oldPassword, newPassword)
	}
	if config.RepoURL == "" {
		return fmt.Errorf("no repo configured")
	}

	oldSalt, err := ReadSaltFile(s.repoPath)
	if err != nil {
		return fmt.Errorf("read salt: %w", err)
	}
	if oldSalt == nil {
		return utils.UserErr("salt_missing")
	}

	// Verify old password can decrypt the repo.
	oldKey := DeriveKey(oldPassword, oldSalt)
	if err := verifyDecryption(s.repoPath, oldKey); err != nil {
		return utils.UserErr("current_password_mismatch")
	}

	// Fresh 16-byte salt via crypto/rand (SYNC-P1-6).
	newSalt, err := GenerateSalt()
	if err != nil {
		return fmt.Errorf("generate new salt: %w", err)
	}
	newKey := DeriveKey(newPassword, newSalt)
	if err := s.keychain.StoreEncryptionKey(newKey); err != nil {
		return fmt.Errorf("store new encryption key: %w", err)
	}

	// Rotate every ciphertext present in the repo, not just the local
	// scope: the new salt changes every device's derived key, so any
	// file left under the old key would permanently break their sync.
	var files []string
	for _, name := range syncableFiles {
		if _, err := os.Stat(filepath.Join(s.repoPath, name)); err == nil {
			files = append(files, name)
		}
	}

	// Re-encrypt every existing repo ciphertext: decrypt with oldKey,
	// re-encrypt with newKey, atomic rename. A crash before the rename
	// leaves the original ciphertext intact and decryptable with oldKey.
	for _, name := range files {
		srcPath := filepath.Join(s.repoPath, name)
		ciphertext, err := os.ReadFile(srcPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("read %s: %w", name, err)
		}
		plaintext, err := decryptBytes(string(ciphertext), oldKey)
		if err != nil {
			return fmt.Errorf("decrypt %s: %w", name, err)
		}
		encoded, err := encryptBytes(plaintext, newKey)
		if err != nil {
			return fmt.Errorf("encrypt %s: %w", name, err)
		}
		tmpPath := srcPath + ".tmp"
		if err := os.WriteFile(tmpPath, []byte(encoded), 0600); err != nil {
			os.Remove(tmpPath)
			return fmt.Errorf("write %s.tmp: %w", name, err)
		}
		if err := os.Rename(tmpPath, srcPath); err != nil {
			os.Remove(tmpPath)
			return fmt.Errorf("rename %s: %w", name, err)
		}
	}

	// Atomic swap of .sync-salt.
	saltPath := filepath.Join(s.repoPath, ".sync-salt")
	saltTmp := saltPath + ".tmp"
	if err := os.WriteFile(saltTmp, []byte(hex.EncodeToString(newSalt)), 0600); err != nil {
		os.Remove(saltTmp)
		return fmt.Errorf("write .sync-salt.tmp: %w", err)
	}
	if err := os.Rename(saltTmp, saltPath); err != nil {
		os.Remove(saltTmp)
		return fmt.Errorf("rename .sync-salt: %w", err)
	}

	username := config.Username
	token := s.getToken()

	repo, err := CloneOrOpen(s.repoPath, config.RepoURL, config.Branch, username, token)
	if err != nil {
		return fmt.Errorf("open repo: %w", err)
	}

	if _, err := repo.StageAndCommitFiles(commitMsg("uniTerm config sync (change password)"), files); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	if err := repo.Push(username, token); err != nil {
		return fmt.Errorf("push: %w", err)
	}

	s.maybeCompactHistory()

	return nil
}

// DeleteRepo removes the local sync repo and credentials.
func (s *SyncService) DeleteRepo() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.RemoveAll(s.repoPath); err != nil {
		return fmt.Errorf("remove repo: %w", err)
	}

	_ = s.keychain.Delete("encryption-key")
	_ = s.keychain.Delete("git-token")
	_ = s.keychain.Delete("webdav-password")
	_ = s.keychain.DeleteRemoteSecret("sftp")
	_ = s.keychain.DeleteRemoteSecret("s3")
	_ = s.keychain.DeleteRemoteSecret("smb")

	return s.configStore.Save(SyncConfig{Branch: "main"})
}

// commitMsg builds a commit message. Hostname and user identity are
// intentionally NOT included — the sync repo is often shared across
// devices and machines, and leaking os.Hostname() to a public-by-mistake
// repo is a privacy regression (SYNC-P1-4).
