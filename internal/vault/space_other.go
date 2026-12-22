//go:build !windows

package vault

func freeBytes(dir string) (uint64, error)     { return 0, nil }
func ensureSpace(dir string, need int64) error { return nil }
