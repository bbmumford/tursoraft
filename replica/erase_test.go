package replica

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Erase removes the replica and each file the engine keeps beside it, leaves
// every other file, repeats harmlessly, and refuses a relative path.
func TestEraseRemovesTheReplicaAndItsCompanionsOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "segment.db")
	for _, suffix := range replicaFiles {
		if err := os.WriteFile(path+suffix, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	keep := []string{filepath.Join(dir, "segment.db.key"), filepath.Join(dir, "other.db"), filepath.Join(dir, "other.db-wal")}
	for _, k := range keep {
		if err := os.WriteFile(k, []byte("keep"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := Erase(path); err != nil {
		t.Fatalf("Erase: %v", err)
	}
	for _, suffix := range replicaFiles {
		if _, err := os.Stat(path + suffix); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s survived Erase (stat: %v)", path+suffix, err)
		}
	}
	for _, k := range keep {
		if _, err := os.Stat(k); err != nil {
			t.Errorf("Erase removed %s, which is not the replica's: %v", k, err)
		}
	}
	if err := Erase(path); err != nil {
		t.Errorf("Erase of an erased replica: %v", err)
	}
	// The relative path is resolved in the test's own directory, so an Erase
	// that failed to refuse it could reach only this test's files.
	t.Chdir(dir)
	if err := Erase("segment.db"); !errors.Is(err, ErrRelativePath) {
		t.Errorf("Erase of a relative path = %v, want ErrRelativePath", err)
	}
}

// Every file a replica engine writes beside its database is one Erase removes:
// SQLite's WAL and shared-memory index, and the replication state of the gRPC
// and HTTP sync paths.
func TestEraseKnowsEachCompanionTheEngineWrites(t *testing.T) {
	want := map[string]bool{"": true, "-wal": true, "-shm": true, "-client_wal_index": true, "-info": true}
	if len(replicaFiles) != len(want) {
		t.Fatalf("replicaFiles holds %d suffixes, want %d", len(replicaFiles), len(want))
	}
	for _, s := range replicaFiles {
		if !want[s] {
			t.Errorf("replicaFiles holds %q, which no engine path writes", s)
		}
	}
}
