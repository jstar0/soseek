// Package private checks that secrets and stored results are readable by their
// owner only.
//
// Unix states this in the file mode. Windows ignores those bits: files there
// inherit the access list of their folder, and the user's profile folder, where
// soseek keeps its data by default, admits only that user and administrators.
package private

import (
	"os"
	"runtime"
)

// Mode reports whether info has exactly the wanted permissions.
func Mode(info os.FileInfo, want os.FileMode) bool {
	return runtime.GOOS == "windows" || info.Mode().Perm() == want
}

// Owned reports whether no other user has any access.
func Owned(info os.FileInfo) bool {
	return runtime.GOOS == "windows" || info.Mode().Perm()&0077 == 0
}

// SyncDir makes a rename in a directory durable. Windows has no such call for
// directories and orders the change itself.
func SyncDir(dir *os.File) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	return dir.Sync()
}
