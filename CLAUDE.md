# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build

Fyne requires CGo. On Windows, install MinGW-w64 via MSYS2 (`pacman -S mingw-w64-ucrt-x86_64-gcc`) and add `C:\msys64\ucrt64\bin` to PATH.

```bash
# Standard build
go build -o gexplorer.exe .

# No console window (production)
go build -ldflags="-H windowsgui" -o gexplorer.exe .
```

## Tests

The `fs` and `ui` packages are fully testable without a C compiler. The root `main` package cannot be tested without gcc.

```bash
# All testable packages
go test ./fs/... ./ui/...

# Single test
go test ./fs/... -run TestListDir_DirsFirst
go test ./ui/... -run TestFileList_SetPath
```

## Architecture

Two packages with a strict one-way dependency: `ui` → `fs` → stdlib. The `ui` package never imports `os` directly.

**`fs` package** — pure filesystem logic, no GUI:
- `model.go` — `FileEntry` struct with `FormatSize()` and `TypeString()`. Dotfile guard: `filepath.Ext(".gitignore")` returns `".gitignore"` (the whole name), so `TypeString` returns `""` when `ext == f.Name`.
- `reader.go` — `ListDir()` (all entries, dirs-first, case-insensitive sort) and `GetChildren()` (dirs only, for the tree panel). Both use `os.Stat` to follow symlinks so symlink-to-directory is classified as a directory.
- `roots_windows.go` / `roots_unix.go` — build-tag-gated `ListRoots()`. Windows uses `kernel32.dll!GetLogicalDrives` via `syscall.NewLazyDLL` (stdlib has no `syscall.GetLogicalDrives`).
- `ops.go` — empty placeholder for future Copy/Rename/Delete.

**`ui` package** — Fyne widgets, no direct OS calls:
- `filelist.go` — `FileList` wraps `widget.Table` with a custom `tappableLabel` (supports `DoubleTapped` for folder navigation and `MouseDown` for right-click menus). Always set `label.Importance` before `label.SetText()` — `SetText` triggers `Refresh()` which reads `Importance`.
- `tree.go` — `DirTree` wraps `widget.Tree`. Has an `inReveal bool` re-entrancy guard: programmatic `SelectAndReveal` suppresses the `OnSelected` callback to prevent double-firing. `SelectAndReveal` is a no-op on non-absolute paths.
- `layout.go` — `NewLayout(startPath)` wires tree + filelist together via closures and returns an `HSplit` container. Double-tapping a folder in the file list updates both panels.

**`main.go`** — creates the Fyne app, 1000×700 window, starts at `os.UserHomeDir()` (falls back to `"/"`).

## Extensibility Points

- **File operations** (Rename, Delete, Copy): add `widget.ToolbarAction` items to the `toolbar` in `NewFileList` and menu items inside `MouseDown` in `tappableLabel`.
- **New columns**: update `fileListHeaders`, `fileListColWidths`, and the `switch id.Col` block in `NewFileList`.
- **Platform roots**: add a new `roots_<os>.go` with the appropriate build tag.
