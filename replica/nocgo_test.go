//go:build !cgo && (darwin || linux) && (amd64 || arm64)

package replica

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

// A build with cgo off opens a keyed read-only replica of a primary speaking
// libSQL's HTTP sync protocol through go-libsql's shared-library binding,
// serves its rows, and leaves the file encrypted.
func TestReplicaOpensWithoutCgo(t *testing.T) {
	if !Supported {
		t.Fatal("this build cannot open a replica")
	}
	path := filepath.Join(t.TempDir(), "replica.db")
	r, err := Open(context.Background(), httpSyncSpec(path, httpSyncPrimary(t), httpSyncKey(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := r.Close(); err != nil {
			t.Errorf("r.Close: %v", err)
		}
	}()
	var n int
	if err := r.DB().QueryRow("SELECT count(*) FROM t").Scan(&n); err != nil || n != 2*httpSyncRows {
		t.Fatalf("the replica holds %d rows, %v, want %d", n, err, 2*httpSyncRows)
	}
	b, err := os.ReadFile(path)
	if err != nil || bytes.HasPrefix(b, sqliteHeader) {
		t.Fatalf("the replica file is not encrypted (%d bytes, %v)", len(b), err)
	}
}
