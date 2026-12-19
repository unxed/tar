//go:build freebsd || openbsd || netbsd || dragonfly || solaris || illumos

package tar

import (
	"path/filepath"
	"testing"
)

func TestNewFSIndexBackendArcidxOnBSD(t *testing.T) {
	archivePath := buildIndexBackendTestArchive(t)
	indexPath := filepath.Join(t.TempDir(), "explicit.arcidx")

	tfs, err := NewFS(archivePath, indexPath, WithFSIndexBackend(IndexBackendArcidx))
	if err != nil {
		t.Fatalf("NewFS with IndexBackendArcidx failed: %v", err)
	}
	defer tfs.Close()

	data, err := readAllFromFS(tfs, "src/hello.txt")
	if err != nil {
		t.Fatalf("reading src/hello.txt via the explicit arcidx backend failed: %v", err)
	}
	if string(data) != "hello, index backend" {
		t.Fatalf("unexpected content: %q", data)
	}
}
