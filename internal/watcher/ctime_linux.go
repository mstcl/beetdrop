//go:build linux

package watcher

import (
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// creationTime returns the directory's birth time when the filesystem
// provides one (statx btime), falling back to the modification time.
func creationTime(path string) time.Time {
	var st unix.Statx_t

	err := unix.Statx(
		unix.AT_FDCWD,
		path,
		unix.AT_SYMLINK_NOFOLLOW,
		unix.STATX_BTIME,
		&st,
	)
	if err == nil && st.Mask&unix.STATX_BTIME != 0 && st.Btime.Sec > 0 {
		return time.Unix(int64(st.Btime.Sec), int64(st.Btime.Nsec))
	}

	fi, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}

	return fi.ModTime()
}
