package fs

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ListDir returns all entries in path sorted: directories first (alphabetical),
// then files (alphabetical). Returns nil and an error on read failure.
func ListDir(path string) ([]FileEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var dirs, files []FileEntry
	for _, e := range entries {
		fe := FileEntry{
			Name:  e.Name(),
			IsDir: e.IsDir(),
			Path:  filepath.Join(path, e.Name()),
		}
		info, infoErr := e.Info()
		if infoErr == nil {
			fe.Size    = info.Size()
			fe.ModTime = info.ModTime()
		}
		// Use os.Stat (follows symlinks) so symlink-to-directory is classified as dir.
		if stat, statErr := os.Stat(fe.Path); statErr == nil {
			fe.IsDir = stat.IsDir()
		}
		if fe.IsDir {
			dirs = append(dirs, fe)
		} else {
			files = append(files, fe)
		}
	}

	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].Name) < strings.ToLower(dirs[j].Name)
	})
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})

	return append(dirs, files...), nil
}

// GetChildren returns only the subdirectories of path (no files).
// Used by the tree widget for lazy node expansion.
func GetChildren(path string) ([]FileEntry, error) {
	all, err := ListDir(path)
	if err != nil {
		return nil, err
	}
	var dirs []FileEntry
	for _, e := range all {
		if e.IsDir {
			dirs = append(dirs, e)
		}
	}
	return dirs, nil
}
