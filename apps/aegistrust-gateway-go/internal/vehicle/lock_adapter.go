package vehicle

import "context"

// LockAdapter is the local vehicle boundary for Digital Key. Cloud tokens,
// signing keys and lease state never cross this interface.
type LockAdapter interface {
	Unlock(context.Context, string) error
	Lock(context.Context, string) error
}
