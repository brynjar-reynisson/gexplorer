//go:build windows

package fs

import "os"

func ListRoots() []FileEntry {
	var roots []FileEntry
	for _, drive := range "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
		path := string(drive) + ":\\"
		if _, err := os.Stat(path); err == nil {
			roots = append(roots, FileEntry{Name: path, IsDir: true, Path: path})
		}
	}
	return roots
}
