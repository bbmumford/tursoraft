//go:build !cgo && !((darwin || linux) && (amd64 || arm64))

package manager

import (
	"context"
	"errors"
	"testing"
)

// A build without cgo for a target go-libsql embeds no libSQL shared library
// for, that declares a shared group, is refused at validation, before anything
// is opened: its replicas cannot exist.
func TestSharedGroupNeedsCGO(t *testing.T) {
	cfg := validConfig(t)
	if err := cfg.Validate(); !errors.Is(err, ErrReplicaNeedsCGO) {
		t.Fatalf("Validate: got %v, want ErrReplicaNeedsCGO", err)
	}
	if _, err := NewManager(context.Background(), cfg); !errors.Is(err, ErrReplicaNeedsCGO) {
		t.Fatalf("NewManager: got %v, want ErrReplicaNeedsCGO", err)
	}
}
