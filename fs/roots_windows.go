//go:build windows

package fs

import "syscall"

var (
	modkernel32        = syscall.NewLazyDLL("kernel32.dll")
	procGetLogicalDrives = modkernel32.NewProc("GetLogicalDrives")
)

func getLogicalDrives() (uint32, error) {
	ret, _, errno := procGetLogicalDrives.Call()
	if ret == 0 {
		return 0, errno
	}
	return uint32(ret), nil
}

func ListRoots() []FileEntry {
	mask, err := getLogicalDrives()
	if err != nil {
		return []FileEntry{{Name: `C:\`, IsDir: true, Path: `C:\`}}
	}
	var roots []FileEntry
	for i := range 26 {
		if mask&(1<<uint(i)) != 0 {
			letter := string(rune('A'+i)) + `:\`
			roots = append(roots, FileEntry{Name: letter, IsDir: true, Path: letter})
		}
	}
	return roots
}
