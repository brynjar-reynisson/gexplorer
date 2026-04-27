# gexplorer Design Spec

**Date:** 2026-04-27  
**Status:** Approved

## Overview

A fast, lightweight, cross-platform GUI file explorer written in Go using the Fyne toolkit. The initial release supports navigation only (browsing the filesystem). The architecture is explicitly designed so that file operations (copy, cut, paste, rename, delete, open) can be added later with minimal structural change.

## UI Layout

Classic two-panel layout:

- **Left panel:** Directory tree (`widget.Tree`). Roots are filesystem roots (`/` on Linux/macOS, drive letters on Windows). Nodes are lazy-loaded on expand. Selection drives the right panel.
- **Right panel:** File list (`widget.Table`) showing the contents of the selected directory. Four columns: Name, Size, Date Modified, Type. Sorted directories-first, then files, both alphabetically.
- **Divider:** A horizontal split container (`container.NewHSplit`) divides the two panels. The user can drag the divider.
- **Toolbar area:** Reserved above the file list via `container.NewBorder` with a placeholder `widget.Toolbar`. No buttons in the MVP; adding buttons later requires no layout changes.

The window opens with the user's home directory selected in the tree and its contents shown in the file list.

## Package Structure

```
gexplorer/
├── main.go             # Fyne app entry point, creates window, calls ui.NewLayout
├── fs/
│   ├── model.go        # FileEntry struct
│   ├── reader.go       # ListDir, GetChildren — read-only filesystem access
│   └── ops.go          # Placeholder for future Copy, Rename, Delete, etc.
└── ui/
    ├── layout.go       # HSplitContainer, wires tree and filelist together
    ├── tree.go         # Left-panel tree widget
    └── filelist.go     # Right-panel table widget
```

Nothing in `ui` imports `os` directly. All filesystem access goes through `fs`.

## Data Model

```go
// fs/model.go
type FileEntry struct {
    Name    string
    Size    int64
    ModTime time.Time
    IsDir   bool
    Path    string
}
```

## Filesystem API (fs package)

```go
// ListDir returns entries in path sorted: dirs first, then files, both alphabetical.
// Returns empty slice and error on permission denied or other read failures.
func ListDir(path string) ([]FileEntry, error)

// GetChildren is called by the tree widget on node expand (lazy loading).
// Same sorting and error semantics as ListDir.
func GetChildren(path string) ([]FileEntry, error)

// fs/ops.go — empty for now, home for future file operations
```

## Data Flow

1. App starts → home directory passed to `ui.NewLayout`
2. `layout.go` constructs tree and filelist, wires them via callbacks — no global state
3. User clicks tree node → `onSelect(path)` callback → `filelist.SetPath(path)` → `filelist.Refresh()`
4. User double-clicks folder in filelist → `tree.SelectPath(path)` → tree expands + same refresh
5. User double-clicks file in filelist → no-op handler (exists so file-open can be added without touching the table widget)

## Error Handling

- `fs.ListDir` returns `([]FileEntry, error)` — never panics
- Unreadable directory: file list shows a single greyed-out row with "Cannot read directory"
- Tree skips unreadable nodes on expand rather than blocking or crashing
- No silent failures — errors are surfaced to the user in the UI

## Extensibility Points

All extension points exist in the MVP even if they do nothing yet:

| Point | Location | How to extend |
|---|---|---|
| File operations impl | `fs/ops.go` | Add `Copy`, `Rename`, `Delete` functions |
| Right-click menu | `ui/filelist.go` | Append items to the existing `fyne.Menu` |
| Toolbar buttons | `ui/filelist.go` | Add `widget.ToolbarAction` to the existing `widget.Toolbar` |
| File open on double-click | `ui/filelist.go` | Replace the no-op handler with `fyne.CurrentApp().OpenURL` or `exec.Command` |

## Out of Scope (MVP)

- File operations (copy, cut, paste, rename, delete)
- Search / filtering
- Bookmarks / favourites sidebar
- Tabs or multiple windows
- Hidden file toggle
- Drag and drop
