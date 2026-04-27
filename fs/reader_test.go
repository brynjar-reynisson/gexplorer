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

// Placeholder so the os and filepath imports used in later tasks don't cause errors when added.
var _ = os.MkdirAll
var _ = filepath.Join
