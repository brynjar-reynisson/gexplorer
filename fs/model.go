package fs

import (
	"fmt"
	"path/filepath"
	"time"
)

type FileEntry struct {
	Name    string
	Size    int64
	ModTime time.Time
	IsDir   bool
	Path    string
}

func (f FileEntry) FormatSize() string {
	if f.IsDir {
		return "—"
	}
	switch {
	case f.Size >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(f.Size)/float64(1<<30))
	case f.Size >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(f.Size)/float64(1<<20))
	case f.Size >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(f.Size)/float64(1<<10))
	default:
		return fmt.Sprintf("%d B", f.Size)
	}
}

func (f FileEntry) TypeString() string {
	if f.IsDir {
		return "Folder"
	}
	ext := filepath.Ext(f.Name)
	if ext == f.Name {
		return ""
	}
	return ext
}
