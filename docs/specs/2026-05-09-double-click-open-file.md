# Double-Click to Open Files

**Date:** 2025-07-18
**Status:** Draft

## Overview

Users need to open files directly from the file list by double-clicking them. Currently, double-clicking a folder navigates into it, but double-clicking a file does nothing. This feature extends double-click behaviour so that files with a known type (recognized extension) are opened using the operating system's default application.

## Business Requirement

A file explorer is incomplete without the ability to open files. Users expect that double-clicking a file will launch it in the associated application — a `.pdf` opens in their PDF reader, a `.txt` opens in their text editor, a `.png` opens in their image viewer, and so on. Failing to provide this forces users to leave the application, locate the file in their OS file manager, and open it from there. This undermines gexplorer's value as a primary file browsing tool.

## User Problem

**As a** gexplorer user browsing my filesystem,
**I want to** double-click a file and have it open in the appropriate application,
**So that** I can use gexplorer as my primary file manager without needing to switch to the OS default file manager to open files.

### Concrete scenario

1. User navigates to `~/Documents/` in gexplorer
2. User sees `report.pdf`, `notes.txt`, `screenshot.png`, and `data.csv` in the file list
3. User double-clicks `report.pdf` → the system PDF viewer opens the file
4. User double-clicks `notes.txt` → the system text editor opens the file
5. User double-clicks `screenshot.png` → the system image viewer opens the file

## Success Criteria

| # | Criterion | Measurement |
|---|---|---|
| SC1 | Double-clicking any file with a recognized extension opens it in the OS default handler | Manual verification on Windows, macOS, and Linux |
| SC2 | Double-clicking a file with no recognized extension produces a clear, non-crashing indication to the user | Error is surfaced, app continues running |
| SC3 | Opening a file does not change the current directory or navigation state | The file list and tree remain at the current directory |
| SC4 | Permission errors or OS-level failures to open are handled gracefully | Error message shown, app does not crash or hang |
| SC5 | The existing double-click-on-folder behaviour is unchanged | Folders continue to navigate as before |
| SC6 | All existing tests continue to pass | `go test ./...` has zero failures |

## Scope

### In Scope

- **Double-click to open files:** When the user double-clicks a non-directory entry in the file list, the application attempts to open it with the OS default handler
- **All file types the OS recognises:** The OS determines what "known" means — if the OS has a registered handler for that file extension, it opens; if not, an error is surfaced
- **Cross-platform support:** Works on Windows, macOS, and Linux using the platform-appropriate mechanism
- **Graceful failure:** Unrecognised file types and OS-level open failures produce a user-visible message without crashing
- **Non-blocking:** Opening a file does not block the gexplorer UI or alter the current browsing state

### Out of Scope

- **"Open With…" / choosing an alternative program:** Only the OS default handler is used. Manual selection of a different program is deferred to a future iteration
- **In-app file editing or preview:** Files are handed off to external applications. In-app preview/editing is a separate feature
- **Opening executable files with elevated privileges:** Standard OS behaviour applies; no special handling for executables
- **Drag-and-drop to open:** Only double-click triggers the open action
- **Configuring file associations:** gexplorer does not modify or manage OS-level file type associations
- **Batch opening:** Selecting multiple files and opening them simultaneously is out of scope

## Architecture Notes

This feature fits into the existing extensibility point in `ui/filelist.go`. In the current code, `tappableLabel` already has a `DoubleTapped` handler that checks `onDoubleTap`. For files (non-directories), `onDoubleTap` is set to `nil` in the table cell update function. The implementation will assign an open-file callback to `onDoubleTap` for file entries.

The file-open logic itself should reside in the `fs` package (per the `ui` → `fs` → stdlib dependency rule). The `fs/ops.go` file was created as the designated home for file operations and its original placeholder comment already lists "Open" as an intended operation:

```
// File operations (Copy, Rename, Delete, Move, Open) will be implemented here.
```

## Edge Cases

| Case | Expected behaviour |
|---|---|
| File has no extension (e.g. `Makefile`) | The OS may still recognise it; if not, show an error message |
| File extension is unknown to the OS | Show "Cannot open file: no associated application" or equivalent |
| File is on a network/external drive that becomes unavailable mid-operation | Graceful error, app remains responsive |
| File path contains Unicode or special characters | Handled correctly on all platforms |
| File is a symlink to a regular file | The target file opens (following OS convention) |
| Double-click is very fast (rapid fire) | Only one open action is triggered per double-click |

## Dependencies

- The `fs/ops.go` placeholder file already exists and is the intended location for this logic
- The `tappableLabel.DoubleTapped` handler in `ui/filelist.go` is the integration point
- No new external dependencies are anticipated; the Fyne toolkit provides `fyne.App.OpenURL()` and the Go standard library provides `os/exec` with platform-specific command builders

## References

- Original design spec: `docs/superpowers/specs/2026-04-27-gexplorer-design.md` — lists "File open on double-click" as an extensibility point
- MVP plan: `docs/superpowers/plans/2026-04-27-gexplorer-mvp.md` — Task 6, Step 3 sets file `onDoubleTap` to `nil` with the explicit intent that it be replaced
- `CLAUDE.md` — documents the `ui` → `fs` → stdlib dependency rule and extensibility points
