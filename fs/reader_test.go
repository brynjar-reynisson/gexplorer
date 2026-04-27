package fs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/brynjar-reynisson/gexplorer/fs"
)

func TestFileEntry_FormatSize(t *testing.T) {
	tests := []struct {
		entry    fs.FileEntry
		expected string
	}{
		{fs.FileEntry{IsDir: true, Size: 0}, "—"},
		{fs.FileEntry{IsDir: false, Size: 500}, "500 B"},
		{fs.FileEntry{IsDir: false, Size: 1536}, "1.5 KB"},
		{fs.FileEntry{IsDir: false, Size: 1572864}, "1.5 MB"},
		{fs.FileEntry{IsDir: false, Size: 1610612736}, "1.5 GB"},
	}
	for _, tt := range tests {
		got := tt.entry.FormatSize()
		if got != tt.expected {
			t.Errorf("FormatSize() = %q, want %q (size=%d, isDir=%v)", got, tt.expected, tt.entry.Size, tt.entry.IsDir)
		}
	}
}

func TestFileEntry_TypeString(t *testing.T) {
	tests := []struct {
		entry    fs.FileEntry
		expected string
	}{
		{fs.FileEntry{IsDir: true, Name: "mydir"}, "Folder"},
		{fs.FileEntry{IsDir: false, Name: "main.go"}, ".go"},
		{fs.FileEntry{IsDir: false, Name: "Makefile"}, ""},
		{fs.FileEntry{IsDir: false, Name: "archive.tar.gz"}, ".gz"},
		{fs.FileEntry{IsDir: false, Name: ".gitignore"}, ""},
	}
	for _, tt := range tests {
		got := tt.entry.TypeString()
		if got != tt.expected {
			t.Errorf("TypeString() for %q = %q, want %q", tt.entry.Name, got, tt.expected)
		}
	}
}

func TestListDir_Order(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "beta"), 0755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "alpha"), 0755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "z_file.txt"), []byte("z"), 0644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a_file.go"), []byte("a"), 0644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	entries, err := fs.ListDir(dir)
	if err != nil {
		t.Fatalf("ListDir error: %v", err)
	}
	if len(entries) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(entries))
	}
	if entries[0].Name != "alpha" || !entries[0].IsDir {
		t.Errorf("entries[0]: want dir 'alpha', got %q isDir=%v", entries[0].Name, entries[0].IsDir)
	}
	if entries[1].Name != "beta" || !entries[1].IsDir {
		t.Errorf("entries[1]: want dir 'beta', got %q isDir=%v", entries[1].Name, entries[1].IsDir)
	}
	if entries[2].Name != "a_file.go" || entries[2].IsDir {
		t.Errorf("entries[2]: want file 'a_file.go', got %q isDir=%v", entries[2].Name, entries[2].IsDir)
	}
	if entries[3].Name != "z_file.txt" || entries[3].IsDir {
		t.Errorf("entries[3]: want file 'z_file.txt', got %q isDir=%v", entries[3].Name, entries[3].IsDir)
	}
}

func TestListDir_PathField(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("x"), 0644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	entries, err := fs.ListDir(dir)
	if err != nil {
		t.Fatalf("ListDir error: %v", err)
	}
	expected := filepath.Join(dir, "file.txt")
	if entries[0].Path != expected {
		t.Errorf("Path = %q, want %q", entries[0].Path, expected)
	}
}

func TestListDir_NonExistent(t *testing.T) {
	entries, err := fs.ListDir(filepath.Join(t.TempDir(), "no_such_child"))
	if err == nil {
		t.Error("expected error for non-existent path, got nil")
	}
	if entries != nil {
		t.Errorf("expected nil entries on error, got %v", entries)
	}
}

func TestGetChildren_DirsOnly(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "subdir"), 0755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("x"), 0644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	children, err := fs.GetChildren(dir)
	if err != nil {
		t.Fatalf("GetChildren error: %v", err)
	}
	if len(children) != 1 {
		t.Fatalf("expected 1 child (dir only), got %d", len(children))
	}
	if children[0].Name != "subdir" || !children[0].IsDir {
		t.Errorf("expected dir 'subdir', got %q isDir=%v", children[0].Name, children[0].IsDir)
	}
}

func TestListRoots_NonEmpty(t *testing.T) {
	roots := fs.ListRoots()
	if len(roots) == 0 {
		t.Fatal("expected at least one root, got none")
	}
	for _, r := range roots {
		if !r.IsDir {
			t.Errorf("root %q should be a directory", r.Name)
		}
		if r.Path == "" {
			t.Errorf("root %q has empty Path", r.Name)
		}
		if !filepath.IsAbs(r.Path) {
			t.Errorf("root %q has non-absolute Path %q", r.Name, r.Path)
		}
	}
}

func TestGetChildren_Empty(t *testing.T) {
	dir := t.TempDir()
	// no subdirs, only a file
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("x"), 0644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	children, err := fs.GetChildren(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(children) != 0 {
		t.Errorf("expected 0 children, got %d", len(children))
	}
}

func TestGetChildren_NonExistent(t *testing.T) {
	children, err := fs.GetChildren(filepath.Join(t.TempDir(), "no_such_child"))
	if err == nil {
		t.Error("expected error for non-existent path, got nil")
	}
	if children != nil {
		t.Errorf("expected nil children on error, got %v", children)
	}
}
