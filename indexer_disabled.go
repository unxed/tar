//go:build freebsd || openbsd || netbsd || dragonfly || solaris || illumos

package tar

import "errors"

// errNoSqlite is declared here rather than in sqlite_disabled.go because this
// file applies on these OSes both with and without the tarindex_simple tag.
var errNoSqlite = errors.New("tar: SQLite indexing is not supported on this platform (requires CGO or missing libc support)")

func IndexArchive(archivePath, indexPath string) error {
	return errNoSqlite
}
