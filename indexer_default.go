//go:build !freebsd && !openbsd && !netbsd && !dragonfly && !solaris && !illumos

package tar

// IndexArchive builds the index of an archive at indexPath, using whichever
// backend the tarindex_simple build tag currently binds to OpenIndex/Index
// (IndexBackendAuto). An index that could not be finished is removed again:
// the next open of the archive finds the file, takes it for a finished
// index and lists an empty archive without reporting anything (f4 issue
// #1187, where a tar.xz that cannot be decompressed at all opened as empty
// on the second try).
func IndexArchive(archivePath, indexPath string) error {
	return IndexArchiveWithBackend(archivePath, indexPath, IndexBackendAuto)
}
