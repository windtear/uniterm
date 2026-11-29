package log

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"time"
)

var (
	mu        sync.Mutex
	file      *os.File
	crashFile *os.File
)

func Init() error {
	mu.Lock()
	defer mu.Unlock()

	if file != nil {
		return nil
	}
	return initLocked()
}

func Close() {
	mu.Lock()
	defer mu.Unlock()
	if file != nil {
		_ = debug.SetCrashOutput(nil, debug.CrashOptions{})
		file.Close()
		file = nil
	}
	if crashFile != nil {
		crashFile.Close()
		crashFile = nil
	}
}

func Writef(format string, args ...interface{}) {
	mu.Lock()
	defer mu.Unlock()

	msg := fmt.Sprintf(format, args...)
	line := fmt.Sprintf("%s %s\n", time.Now().Format("2006-01-02 15:04:05.000"), msg)

	// Init ran before the wails Android bridge attached, so its logPath
	// (/data/local/tmp) was unwritable and file stayed nil. Retry lazily:
	// once TMPDIR is pinned to the app sandbox (see utils.EnsureTempDir)
	// the next write opens the file and the log comes alive.
	if file == nil {
		_ = initLocked()
	}
	if file != nil {
		file.WriteString(line)
		file.Sync()
	}
}

// initLocked opens the log file; callers must hold mu.
func initLocked() error {
	dir := filepath.Dir(logPath())
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(logPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	file = f

	// A recover in main cannot capture panics in other goroutines or runtime
	// fatal errors such as concurrent map access. GUI launches may discard
	// stderr, so give the runtime a separate, private crash sink. The file has
	// to stay open for the life of the process: Close owns it.
	if crashFile == nil {
		cf, cerr := os.OpenFile(filepath.Join(dir, "crash.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if cerr != nil {
			return fmt.Errorf("open crash log: %w", cerr)
		}
		if cerr := debug.SetCrashOutput(cf, debug.CrashOptions{}); cerr != nil {
			cf.Close()
			return fmt.Errorf("configure crash log: %w", cerr)
		}
		crashFile = cf
		fmt.Fprintf(cf, "\n=== uniTerm started %s ===\n", time.Now().Format(time.RFC3339))
	}
	return nil
}
