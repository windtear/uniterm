package session

import "os"

var clinkProfileDirOverride string

func SetClinkProfileDir(dir string) {
	clinkProfileDirOverride = dir
}

var _ = os.UserConfigDir
