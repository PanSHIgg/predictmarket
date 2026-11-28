//go:build !linux

package testutil

import "fmt"

// LockChain is unsupported outside Linux; the project runs its chain tests in
// WSL Ubuntu only. Returning an error here is safe because the real-service
// tests it protects cannot run on other platforms anyway.
func LockChain() (func(), error) {
	return nil, fmt.Errorf("chain lock is only implemented on linux")
}
