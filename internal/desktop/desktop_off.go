//go:build !desktop

package desktop

// Run opens the window; this build has none.
func Run(string) error { return ErrNotBuilt }
