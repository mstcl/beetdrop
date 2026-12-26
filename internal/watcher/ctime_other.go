//go:build !linux

package watcher

import (
	"os"
	"time"
)

// creationTime falls back to the modification time where birth time is not
// reachable through the standard library.
func creationTime(path string) time.Time {
	fi, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}

	return fi.ModTime()
}
