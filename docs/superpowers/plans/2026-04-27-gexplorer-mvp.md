# gexplorer MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a cross-platform GUI file explorer with a directory tree on the left and a file list on the right, using Go and Fyne.

**Architecture:** Two packages — `fs` for all filesystem access and `ui` for presentation. Nothing in `ui` imports `os` directly. Components communicate via callbacks passed at construction in `ui/layout.go`. The `ui` package exposes struct types (`*FileList`, `*DirTree`) with `SetPath`/`SelectAndReveal` methods and a `CanvasObject()` accessor for use in layouts.

**Tech Stack:** Go 1.21+, Fyne v2

**Prerequisites:** A C compiler is required to build Fyne. On Windows use GCC via MSYS2/TDM-GCC. On Linux install `gcc` and OpenGL headers (`libgl1-mesa-dev xorg-dev`). On macOS Xcode command-line tools suffice.

---

## File Map

| File | Responsibility |
|---|---|
| `go.mod` | Module definition and Fyne dependency |
| `fs/model.go` | `FileEntry` struct + `FormatSize()` and `TypeString()` methods |
| `fs/reader.go` | `ListDir()` (all entries) and `GetChildren()` (dirs only) |
| `fs/roots_unix.go` | `ListRoots()` returning `[/]` on Linux/macOS |
| `fs/roots_windows.go` | `ListRoots()` returning available drive letters on Windows |
| `fs/ops.go` | Empty placeholder package for future file operations |
| `fs/reader_test.go` | Unit tests for `ListDir`, `GetChildren`, `ListRoots`, `FileEntry` methods |
| `ui/filelist.go` | `FileList` widget: `widget.Table` + header row + double-tap + right-click stub |
| `ui/tree.go` | `DirTree` widget: `widget.Tree` with lazy loading and `SelectAndReveal` |
| `ui/layout.go` | `NewLayout()`: wires tree and filelist via callbacks, returns `fyne.CanvasObject` |
| `ui/filelist_test.go` | Smoke tests: `NewFileList` renders without panic, `SetPath` works |
| `ui/tree_test.go` | Smoke test: `NewDirTree` renders without panic |
| `main.go` | Fyne app entry point |

---

### Task 1: Initialize Go module and Fyne dependency

**Files:**
- Create: `go.mod`, `go.sum`

- [ ] **Step 1: Initialize the Go module**

Run:
```bash
go mod init github.com/brynjar-reynisson/gexplorer
```
Expected: `go.mod` created with `module github.com/brynjar-reynisson/gexplorer` and `go 1.21` (or current version).

- [ ] **Step 2: Add Fyne dependency**

Run:
```bash
go get fyne.io/fyne/v2@latest
```
Expected: `go.mod` and `go.sum` updated. Fyne and all its transitive dependencies are now listed.

- [ ] **Step 3: Commit**

```bash
git add go.mod go.sum
git commit -m "feat: initialize Go module with Fyne dependency"
```

---

### Task 2: fs/model.go — FileEntry struct and helpers

**Files:**
- Create: `fs/model.go`
- Create: `fs/reader_test.go` (model tests only; more tests added in later tasks)

- [ ] **Step 1: Write the failing tests**

Create `fs/reader_test.go`:

```go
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run:
```bash
go test ./fs/... -run "TestFileEntry" -v
```
Expected: FAIL — `fs` package doesn't exist yet.

- [ ] **Step 3: Implement fs/model.go**

Create `fs/model.go`:

```go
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
	return filepath.Ext(f.Name)
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run:
```bash
go test ./fs/... -run "TestFileEntry" -v
```
Expected: PASS for both `TestFileEntry_FormatSize` and `TestFileEntry_TypeString`.

- [ ] **Step 5: Commit**

```bash
git add fs/model.go fs/reader_test.go
git commit -m "feat: add FileEntry model with FormatSize and TypeString"
```

---

### Task 3: fs/reader.go — ListDir

**Files:**
- Create: `fs/reader.go`
- Modify: `fs/reader_test.go` (add `TestListDir` tests)

- [ ] **Step 1: Write the failing tests**

Append these functions to `fs/reader_test.go` (after the existing tests, before the last `var _` lines — remove those placeholder lines first):

```go
func TestListDir_Order(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "beta"), 0755)
	os.MkdirAll(filepath.Join(dir, "alpha"), 0755)
	os.WriteFile(filepath.Join(dir, "z_file.txt"), []byte("z"), 0644)
	os.WriteFile(filepath.Join(dir, "a_file.go"), []byte("a"), 0644)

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
	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("x"), 0644)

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
	entries, err := fs.ListDir("/path/that/does/not/exist/ever")
	if err == nil {
		t.Error("expected error for non-existent path, got nil")
	}
	if entries != nil {
		t.Errorf("expected nil entries on error, got %v", entries)
	}
}
```

Also remove the `var _ = os.MkdirAll` and `var _ = filepath.Join` placeholder lines added in Task 2.

- [ ] **Step 2: Run tests to verify they fail**

Run:
```bash
go test ./fs/... -run "TestListDir" -v
```
Expected: FAIL — `fs.ListDir` undefined.

- [ ] **Step 3: Implement fs/reader.go**

Create `fs/reader.go`:

```go
package fs

import (
	"os"
	"path/filepath"
	"sort"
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
		info, err := e.Info()
		if err != nil {
			continue
		}
		fe := FileEntry{
			Name:    e.Name(),
			Size:    info.Size(),
			ModTime: info.ModTime(),
			IsDir:   e.IsDir(),
			Path:    filepath.Join(path, e.Name()),
		}
		if e.IsDir() {
			dirs = append(dirs, fe)
		} else {
			files = append(files, fe)
		}
	}

	sort.Slice(dirs, func(i, j int) bool { return dirs[i].Name < dirs[j].Name })
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })

	return append(dirs, files...), nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run:
```bash
go test ./fs/... -run "TestListDir" -v
```
Expected: all three `TestListDir_*` tests PASS.

- [ ] **Step 5: Commit**

```bash
git add fs/reader.go fs/reader_test.go
git commit -m "feat: implement ListDir with dirs-first alphabetical sorting"
```

---

### Task 4: GetChildren + platform-specific ListRoots

**Files:**
- Modify: `fs/reader.go` (append `GetChildren`)
- Create: `fs/roots_unix.go`
- Create: `fs/roots_windows.go`
- Modify: `fs/reader_test.go` (add `TestGetChildren` and `TestListRoots`)

- [ ] **Step 1: Write the failing tests**

Append to `fs/reader_test.go`:

```go
func TestGetChildren_DirsOnly(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "subdir"), 0755)
	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("x"), 0644)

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
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run:
```bash
go test ./fs/... -run "TestGetChildren|TestListRoots" -v
```
Expected: FAIL — `fs.GetChildren` and `fs.ListRoots` undefined.

- [ ] **Step 3: Add GetChildren to fs/reader.go**

Append to the end of `fs/reader.go`:

```go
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
```

- [ ] **Step 4: Create fs/roots_unix.go**

Create `fs/roots_unix.go`:

```go
//go:build !windows

package fs

func ListRoots() []FileEntry {
	return []FileEntry{{Name: "/", IsDir: true, Path: "/"}}
}
```

- [ ] **Step 5: Create fs/roots_windows.go**

Create `fs/roots_windows.go`:

```go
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
```

- [ ] **Step 6: Run the full fs test suite**

Run:
```bash
go test ./fs/... -v
```
Expected: all tests PASS.

- [ ] **Step 7: Commit**

```bash
git add fs/reader.go fs/roots_unix.go fs/roots_windows.go fs/reader_test.go
git commit -m "feat: add GetChildren and platform-specific ListRoots"
```

---

### Task 5: fs/ops.go — placeholder

**Files:**
- Create: `fs/ops.go`

- [ ] **Step 1: Create the placeholder file**

Create `fs/ops.go`:

```go
// File operations (Copy, Rename, Delete, Move, Open) will be implemented here.
package fs
```

- [ ] **Step 2: Verify the package still compiles and tests still pass**

Run:
```bash
go test ./fs/...
```
Expected: all tests PASS, no errors.

- [ ] **Step 3: Commit**

```bash
git add fs/ops.go
git commit -m "feat: add fs/ops.go placeholder for future file operations"
```

---

### Task 6: ui/filelist.go — FileList widget

**Files:**
- Create: `ui/filelist.go`
- Create: `ui/filelist_test.go`

`FileList` wraps `widget.Table` with a manual header row above it. A custom `tappableLabel` cell widget implements `fyne.DoubleTappable` for folder navigation and `desktop.Mouseable` for the right-click menu stub.

- [ ] **Step 1: Write the failing tests**

Create `ui/filelist_test.go`:

```go
package ui_test

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/brynjar-reynisson/gexplorer/ui"
)

func TestNewFileList_Renders(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	fl := ui.NewFileList(func(path string) {})
	w := test.NewWindow(fl.CanvasObject())
	defer w.Close()

	if fl == nil {
		t.Fatal("NewFileList returned nil")
	}
}

func TestFileList_SetPath(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	fl := ui.NewFileList(func(path string) {})
	w := test.NewWindow(fl.CanvasObject())
	defer w.Close()

	fl.SetPath(t.TempDir()) // must not panic
}

func TestFileList_SetPath_BadDir(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	fl := ui.NewFileList(func(path string) {})
	w := test.NewWindow(fl.CanvasObject())
	defer w.Close()

	fl.SetPath("/path/that/does/not/exist/ever") // must not panic; shows error row
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run:
```bash
go test ./ui/... -run "TestNewFileList|TestFileList_SetPath" -v
```
Expected: FAIL — `ui` package doesn't exist yet.

- [ ] **Step 3: Implement ui/filelist.go**

Create `ui/filelist.go`:

```go
package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"github.com/brynjar-reynisson/gexplorer/fs"
)

var fileListHeaders = []string{"Name", "Size", "Date Modified", "Type"}
var fileListColWidths = []float32{300, 80, 150, 80}

// tappableLabel is a Label that supports double-tap (folder navigation)
// and right-click (extensibility point for future file operations).
type tappableLabel struct {
	widget.Label
	onDoubleTap func()
}

func newTappableLabel() *tappableLabel {
	l := &tappableLabel{}
	l.ExtendBaseWidget(l)
	return l
}

func (l *tappableLabel) DoubleTapped(_ *fyne.PointEvent) {
	if l.onDoubleTap != nil {
		l.onDoubleTap()
	}
}

func (l *tappableLabel) MouseDown(ev *desktop.MouseEvent) {
	if ev.Button != desktop.MouseButtonSecondary {
		return
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(l)
	if c == nil {
		return
	}
	// File operations (Rename, Delete, Copy…) will be added as menu items here.
	menu := fyne.NewMenu("")
	pop := widget.NewPopUpMenu(menu, c)
	pop.ShowAtPosition(ev.AbsolutePosition)
}

func (l *tappableLabel) MouseUp(_ *desktop.MouseEvent) {}

// FileList displays directory contents as a four-column table.
type FileList struct {
	container         fyne.CanvasObject
	table             *widget.Table
	entries           []fs.FileEntry
	onFolderActivated func(path string)
}

// NewFileList creates a FileList. onFolderActivated is called when the user
// double-taps a folder row.
func NewFileList(onFolderActivated func(path string)) *FileList {
	fl := &FileList{
		onFolderActivated: onFolderActivated,
		entries:           []fs.FileEntry{},
	}

	fl.table = widget.NewTable(
		func() (int, int) { return len(fl.entries), len(fileListHeaders) },
		func() fyne.CanvasObject { return newTappableLabel() },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label := obj.(*tappableLabel)
			if id.Row >= len(fl.entries) {
				label.SetText("")
				label.onDoubleTap = nil
				label.Importance = widget.MediumImportance
				return
			}
			entry := fl.entries[id.Row]
			// Grey out the error placeholder row
			if entry.Path == "" && !entry.IsDir {
				label.Importance = widget.LowImportance
			} else {
				label.Importance = widget.MediumImportance
			}
			switch id.Col {
			case 0:
				label.SetText(entry.Name)
			case 1:
				label.SetText(entry.FormatSize())
			case 2:
				label.SetText(entry.ModTime.Format(time.DateTime))
			case 3:
				label.SetText(entry.TypeString())
			}
			if id.Col == 0 && entry.IsDir {
				label.onDoubleTap = func() { fl.onFolderActivated(entry.Path) }
			} else {
				label.onDoubleTap = nil
			}
		},
	)

	for i, w := range fileListColWidths {
		fl.table.SetColumnWidth(i, w)
	}

	headers := container.NewGridWithColumns(len(fileListHeaders))
	for _, h := range fileListHeaders {
		lbl := widget.NewLabel(h)
		lbl.TextStyle = fyne.TextStyle{Bold: true}
		headers.Add(lbl)
	}

	// Toolbar reserved for future file operations (Rename, Delete, Copy…).
	// Add widget.ToolbarAction items here to extend.
	toolbar := widget.NewToolbar()

	fl.container = container.NewBorder(
		container.NewVBox(toolbar, headers, widget.NewSeparator()),
		nil, nil, nil,
		fl.table,
	)

	return fl
}

// SetPath loads and displays the contents of path. On error, shows a single
// greyed-out "Cannot read directory" row instead of crashing.
func (fl *FileList) SetPath(path string) {
	entries, err := fs.ListDir(path)
	if err != nil {
		fl.entries = []fs.FileEntry{{Name: "Cannot read directory"}}
	} else {
		fl.entries = entries
	}
	fl.table.Refresh()
}

// CanvasObject returns the renderable widget for embedding in layouts.
func (fl *FileList) CanvasObject() fyne.CanvasObject {
	return fl.container
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run:
```bash
go test ./ui/... -run "TestNewFileList|TestFileList_SetPath" -v
```
Expected: all three tests PASS.

- [ ] **Step 5: Commit**

```bash
git add ui/filelist.go ui/filelist_test.go
git commit -m "feat: add FileList widget with 4-column table, double-tap nav, right-click stub"
```

---

### Task 7: ui/tree.go — DirTree widget

**Files:**
- Create: `ui/tree.go`
- Create: `ui/tree_test.go`

`DirTree` wraps `widget.Tree`. Node UIDs are absolute directory paths. Root nodes come from `fs.ListRoots()`. `SelectAndReveal` opens each ancestor branch in order and scrolls to the target.

- [ ] **Step 1: Write the failing test**

Create `ui/tree_test.go`:

```go
package ui_test

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/brynjar-reynisson/gexplorer/ui"
)

func TestNewDirTree_Renders(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	dt := ui.NewDirTree(func(path string) {})
	w := test.NewWindow(dt.CanvasObject())
	defer w.Close()

	if dt == nil {
		t.Fatal("NewDirTree returned nil")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:
```bash
go test ./ui/... -run "TestNewDirTree" -v
```
Expected: FAIL — `ui.NewDirTree` undefined.

- [ ] **Step 3: Implement ui/tree.go**

Create `ui/tree.go`:

```go
package ui

import (
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"github.com/brynjar-reynisson/gexplorer/fs"
)

// DirTree is the left-panel directory tree widget.
type DirTree struct {
	tree *widget.Tree
}

// NewDirTree creates a DirTree. onSelect is called with the full path whenever
// the user selects a directory node.
func NewDirTree(onSelect func(path string)) *DirTree {
	roots := fs.ListRoots()
	rootPaths := make([]string, len(roots))
	for i, r := range roots {
		rootPaths[i] = r.Path
	}

	dt := &DirTree{}
	dt.tree = widget.NewTree(
		func(uid widget.TreeNodeID) []widget.TreeNodeID {
			if uid == "" {
				ids := make([]widget.TreeNodeID, len(rootPaths))
				for i, p := range rootPaths {
					ids[i] = widget.TreeNodeID(p)
				}
				return ids
			}
			children, err := fs.GetChildren(string(uid))
			if err != nil {
				return nil
			}
			ids := make([]widget.TreeNodeID, len(children))
			for i, c := range children {
				ids[i] = widget.TreeNodeID(c.Path)
			}
			return ids
		},
		func(uid widget.TreeNodeID) bool {
			// All nodes are branches so expand arrows are shown.
			// Empty dirs will simply show no children on expand.
			return true
		},
		func(_ bool) fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(uid widget.TreeNodeID, _ bool, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)
			name := filepath.Base(string(uid))
			// filepath.Base returns "." for empty string and the drive letter
			// path on Windows (e.g. "C:\") already looks correct via filepath.Base.
			if name == "." || name == "" {
				name = string(uid)
			}
			label.SetText(name)
		},
	)

	dt.tree.OnSelected = func(uid widget.TreeNodeID) {
		onSelect(string(uid))
	}

	return dt
}

// SelectAndReveal expands all ancestor branches and selects the given path.
func (dt *DirTree) SelectAndReveal(path string) {
	for _, ancestor := range pathAncestors(path) {
		dt.tree.OpenBranch(widget.TreeNodeID(ancestor))
	}
	dt.tree.Select(widget.TreeNodeID(path))
	dt.tree.ScrollTo(widget.TreeNodeID(path))
}

// CanvasObject returns the renderable widget for embedding in layouts.
func (dt *DirTree) CanvasObject() fyne.CanvasObject {
	return dt.tree
}

// pathAncestors returns all ancestors of path from root to direct parent.
// E.g. /home/user/docs → [/, /home, /home/user]
func pathAncestors(path string) []string {
	var ancestors []string
	cur := path
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		ancestors = append([]string{parent}, ancestors...)
		cur = parent
	}
	return ancestors
}
```

- [ ] **Step 4: Run all ui tests**

Run:
```bash
go test ./ui/... -v
```
Expected: all tests PASS.

- [ ] **Step 5: Commit**

```bash
git add ui/tree.go ui/tree_test.go
git commit -m "feat: add DirTree widget with lazy loading and SelectAndReveal"
```

---

### Task 8: ui/layout.go — split layout

**Files:**
- Create: `ui/layout.go`

- [ ] **Step 1: Implement ui/layout.go**

Create `ui/layout.go`:

```go
package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// NewLayout creates the two-panel split layout starting at startPath.
// Returns the root CanvasObject to set as window content.
func NewLayout(startPath string) fyne.CanvasObject {
	var tree *DirTree
	var fileList *FileList

	fileList = NewFileList(func(folderPath string) {
		fileList.SetPath(folderPath)
		tree.SelectAndReveal(folderPath)
	})

	tree = NewDirTree(func(path string) {
		fileList.SetPath(path)
	})

	fileList.SetPath(startPath)
	tree.SelectAndReveal(startPath)

	return container.NewHSplit(tree.CanvasObject(), fileList.CanvasObject())
}
```

- [ ] **Step 2: Verify the whole project compiles**

Run:
```bash
go build ./...
```
Expected: no errors.

- [ ] **Step 3: Run full test suite**

Run:
```bash
go test ./...
```
Expected: all tests PASS.

- [ ] **Step 4: Commit**

```bash
git add ui/layout.go
git commit -m "feat: add HSplit layout wiring tree and file list via callbacks"
```

---

### Task 9: main.go — application entry point

**Files:**
- Create: `main.go`

- [ ] **Step 1: Implement main.go**

Create `main.go`:

```go
package main

import (
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"github.com/brynjar-reynisson/gexplorer/ui"
)

func main() {
	a := app.New()
	w := a.NewWindow("gexplorer")
	w.Resize(fyne.NewSize(1000, 700))

	startPath, err := os.UserHomeDir()
	if err != nil {
		startPath = "/"
	}

	w.SetContent(ui.NewLayout(startPath))
	w.ShowAndRun()
}
```

- [ ] **Step 2: Build the application**

Run:
```bash
go build -o gexplorer .
```
Expected: `gexplorer` (Linux/macOS) or `gexplorer.exe` (Windows) binary created.

- [ ] **Step 3: Run the application and verify manually**

Launch the binary and confirm:
- Window opens at ~1000×700 pixels
- Left panel: directory tree with filesystem roots visible
- Right panel: home directory contents with columns Name, Size, Date Modified, Type
- Directories appear before files in the list
- Clicking a tree node updates the right panel
- Double-tapping a folder in the right panel updates both panels and expands the tree to that folder
- Right-clicking a row shows an empty context menu (not a crash)
- Permission-denied directories show "Cannot read directory" in the list

- [ ] **Step 4: Run the full test suite one final time**

Run:
```bash
go test ./...
```
Expected: all tests PASS, zero failures.

- [ ] **Step 5: Commit**

```bash
git add main.go
git commit -m "feat: add main.go — gexplorer MVP complete"
```
