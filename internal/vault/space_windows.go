//go:build windows

package vault

import (
	"fmt"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procGetDiskFreeSpaceEx = kernel32.NewProc("GetDiskFreeSpaceExW")
)

func freeBytes(dir string) (uint64, error) {
	root := filepath.VolumeName(dir)
	if root == "" {
		root = dir
	}
	p, err := syscall.UTF16PtrFromString(root + `\`)
	if err != nil {
		return 0, err
	}
	var avail uint64
	r1, _, e := procGetDiskFreeSpaceEx.Call(
		uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(&avail)),
		0, 0,
	)
	if r1 == 0 {
		return 0, fmt.Errorf("free space query failed: %v", e)
	}
	return avail, nil
}

// ensureSpace refuses to start a job that cannot fit. 5% headroom plus 16 MiB.
// If the query itself fails we let the job run rather than block it.
func ensureSpace(dir string, need int64) error {
	if need <= 0 {
		return nil
	}
	free, err := freeBytes(dir)
	if err != nil {
		return nil
	}
	want := uint64(need) + uint64(need/20) + 16<<20
	if free < want {
		return fmt.Errorf("not enough free space in %s: need about %s, have %s",
			dir, humanBytes(need), humanBytes(int64(free)))
	}
	return nil
}
