package sequence

import (
	"fmt"
	"os"
	"syscall"
)

const fadviseDontNeed = 4

func dropCache(path string) error {
	handle, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open '%v': %w", path, err)
	}
	defer handle.Close()
	if err = handle.Sync(); err != nil {
		return fmt.Errorf("failed to sync '%v': %w", path, err)
	} else if _, _, errno := syscall.Syscall6(syscall.SYS_FADVISE64, handle.Fd(), 0, 0,
		fadviseDontNeed, 0, 0); errno != 0 {
		return fmt.Errorf("failed to drop page cache of '%v': %w", path, errno)
	}
	return nil
}
