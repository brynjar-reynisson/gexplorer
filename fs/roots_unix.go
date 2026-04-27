//go:build !windows

package fs

func ListRoots() []FileEntry {
	return []FileEntry{{Name: "/", IsDir: true, Path: "/"}}
}
