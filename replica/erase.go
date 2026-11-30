package replica

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Erase removes the replica file at path and every companion file the engine
// keeps beside it (replicaFiles: its WAL, its shared-memory index and the
// replication state of either sync path), so a holder erasing a replica it may
// no longer read never needs the engine's file names. A file already absent is
// not an error, so Erase repeated is Erase once. Other files in the directory
// are left. The replica must be closed first: Erase does not close an engine
// that holds the file.
//
// Consumed by a device's replica holder when the person signs out, when it
// learns its grant was revoked, when a segment's epoch moves and when its
// partition is absorbed: each erases the file instead of keeping rows it may no
// longer read.
func Erase(path string) error {
	if path == "" || !filepath.IsAbs(path) {
		return fmt.Errorf("%w: %q", ErrRelativePath, path)
	}
	var errs []error
	for _, suffix := range replicaFiles {
		if err := os.Remove(path + suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, fmt.Errorf("tursoraft/replica: erase %s: %w", path+suffix, err))
		}
	}
	return errors.Join(errs...)
}
