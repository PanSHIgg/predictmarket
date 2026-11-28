//go:build linux

package testutil

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// LockChain serializes tests that drive the shared local Anvil chain. The
// integration packages run in separate processes under go test ./..., and a
// reorg in one package would otherwise rewind transactions belonging to
// another. The flock is machine-wide and released automatically if the test
// process dies, so crashed runs never wedge the lock. The returned function
// releases the lock; tests hold it for their entire duration.
func LockChain() (func(), error) {
	path := filepath.Join(os.TempDir(), "predictmarket-anvil-chain.lock")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open chain lock: %w", err)
	}
	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX); err != nil {
		file.Close()
		return nil, fmt.Errorf("acquire chain lock: %w", err)
	}
	return func() {
		_ = unix.Flock(int(file.Fd()), unix.LOCK_UN)
		file.Close()
	}, nil
}
