# Double-Click to Open Files — Implementation Plan

**Source spec:** `docs/specs/2026-05-09-double-click-open-file.md`  
**Date:** 2025-07-18

## Summary

Assign an open-file callback to `onDoubleTap` for file (non-directory) rows in the file list table, so double-clicking a file opens it with the OS default handler. The open logic lives in `fs/ops.go` (respecting `ui` → `fs` → stdlib). Platform commands are selected via `runtime.GOOS`. Errors are surfaced through Fyne dialogs without crashing or blocking the UI.

---

## Task 1: Implement `fs.OpenFile` in `fs/ops.go`

**File:** `fs/ops.go`  
**What:** Replace the placeholder comment with a working `OpenFile` function.

### Steps

1. **Add imports** — `os/exec`, `runtime`, and `fmt` (stdlib only; no Fyne dependency).

2. **Implement `OpenFile(path string) error`**:
   - Use a `switch runtime.GOOS` to select the platform command:
     - `"windows"` → `rundll32 url.dll,FileProtocolHandler <path>`
     - `"darwin"` → `open <path>`
     - default (Linux/BSD) → `xdg-open <path>`
   - Use `exec.Command(cmd, arg, path).Start()` for **non-blocking** execution (the command returns immediately on all platforms; `Start()` ensures the UI is never held up).
   - Return `nil` if `Start()` succeeds, or a wrapped error if the command fails to launch (e.g. `xdg-open` not found).
   - If `path` is empty, return an error immediately.

3. **Pseudo-code:**

```go
// OpenFile opens the file at path using the operating system's default handler.
// It launches the appropriate platform command and returns immediately.
// Returns an error if the command cannot be started.
func OpenFile(path string) error {
    if path == "" {
        return fmt.Errorf("cannot open file: empty path")
    }
    var cmd string
    var args []string
    switch runtime.GOOS {
    case "windows":
        cmd = "rundll32"
        args = []string{"url.dll,FileProtocolHandler", path}
    case "darwin":
        cmd = "open"
        args = []string{path}
    default:
        cmd = "xdg-open"
        args = []string{path}
    }
    return exec.Command(cmd, args...).Start()
}
```

**Tip:** Check `exec.LookPath(cmd)` first and return a clear error if the command is not found, to avoid a confusing `Start()` error.

---

## Task 2: Add tests for `fs.OpenFile` in `fs/ops_test.go`

**File:** `fs/ops_test.go` (new file)  
**What:** Tests covering success and failure paths.

### Test cases

| Test | Description |
|---|---|
| `TestOpenFile_EmptyPath` | Passing `""` returns an error |
| `TestOpenFile_NonExistentFile` | Passing a path that doesn't exist — command still starts but the OS handler will show its own error. `Start()` should return `nil` (the command itself launched). |
| `TestOpenFile_ExistingFile` | Create a temp `.txt` file, call `OpenFile`. On Linux/macOS, `xdg-open`/`open` should launch without error. On Windows, `rundll32` should start. Assert `err == nil`. |
| `TestOpenFile_CommandNotFound` | (Optional) If feasible in CI, test the error path when the launcher command is missing. Can be skipped on standard environments. |

**Testing approach:**
- Use `t.TempDir()` and `os.WriteFile` to create a real file.
- Call `fs.OpenFile(filePath)`.
- Since the actual GUI application launch can't be asserted in a unit test, verify only that `Start()` does not return an error (the OS command was found and invoked).
- Add a build-constraint or `t.Skip` for the command-not-found test if the command is always present in CI.

---

## Task 3: Wire `onDoubleTap` for file entries in `ui/filelist.go`

**File:** `ui/filelist.go`  
**What:** Change the `else` branch in the `updateCell` callback to set `onDoubleTap` for file entries, calling `fs.OpenFile` and showing errors via a Fyne dialog.

### Steps

1. **Add import** — `"fyne.io/fyne/v2/dialog"` and `"github.com/brynjar-reynisson/gexplorer/fs"` (already imported).

2. **Add a window field to `FileList`**:
   ```go
   type FileList struct {
       container         fyne.CanvasObject
       table             *widget.Table
       entries           []fs.FileEntry
       onFolderActivated func(path string)
       window            fyne.Window    // NEW: for showing error dialogs
   }
   ```

3. **Change `NewFileList` signature** to accept a `fyne.Window`:
   ```go
   func NewFileList(onFolderActivated func(path string), window fyne.Window) *FileList
   ```

4. **Modify the `updateCell` callback** — in the `else` branch (non-directory, column 0), replace `label.onDoubleTap = nil` with:
   ```go
   label.onDoubleTap = func() {
       if err := fs.OpenFile(entry.Path); err != nil {
           dialog.ShowError(err, fl.window)
       }
   }
   ```
   Keep `label.onDoubleTap = nil` for non-column-0 cells and for the error placeholder row (where `entry.Path == "" && !entry.IsDir`).

### Concrete diff (conceptual)

```diff
  } else {
-     label.onDoubleTap = nil
+     // Column 0 of a file row: double-click to open
+     if id.Col == 0 && entry.Path != "" {
+         label.onDoubleTap = func() {
+             if err := fs.OpenFile(entry.Path); err != nil {
+                 dialog.ShowError(err, fl.window)
+             }
+         }
+     } else {
+         label.onDoubleTap = nil
+     }
  }
```

---

## Task 4: Thread window parameter through `ui/layout.go`

**File:** `ui/layout.go`  
**What:** Accept a `fyne.Window` in `NewLayout` and pass it to `NewFileList`.

### Steps

1. **Change `NewLayout` signature:**
   ```go
   func NewLayout(startPath string, window fyne.Window) fyne.CanvasObject
   ```

2. **Pass `window` to `NewFileList`:**
   ```diff
   - fileList = NewFileList(func(folderPath string) { ... })
   + fileList = NewFileList(func(folderPath string) { ... }, window)
   ```

---

## Task 5: Pass window from `main.go`

**File:** `main.go`  
**What:** Pass the `fyne.Window` to `NewLayout`.

### Steps

1. **Change the `NewLayout` call:**
   ```diff
   - w.SetContent(ui.NewLayout(startPath))
   + w.SetContent(ui.NewLayout(startPath, w))
   ```

---

## Task 6: Update existing tests

### 6a: `ui/filelist_test.go`

**File:** `ui/filelist_test.go`  
**What:** Update `NewFileList` calls to pass a window.

Create a test window in each test and pass it:
```go
w := test.NewWindow(nil) // or use the existing window
fl := ui.NewFileList(func(path string) {}, w)
```

The existing tests create a `test.NewWindow(fl.CanvasObject())` — restructure to create the window first, then `NewFileList`, then set the content.

### 6b: Verify all tests pass

Run:
```bash
go test ./fs/... ./ui/...
```

All existing tests plus the new `TestOpenFile_*` tests must pass with zero failures.

---

## Task 7: Manual verification (cross-platform)

Per success criteria SC1–SC5, manually verify on each target OS:

| # | What to verify |
|---|---|
| SC1 | Double-click `.txt`, `.pdf`, `.png` files → each opens in the OS default application |
| SC2 | Double-click a file with no extension / unknown extension → error dialog appears, app continues running |
| SC3 | After opening a file, the file list and tree remain at the current directory |
| SC4 | Permission errors (e.g. opening a file in `/root/`) show an error dialog, no crash |
| SC5 | Double-clicking a folder still navigates into it (existing behaviour unchanged) |
| SC6 | `go test ./...` has zero failures |

---

## Execution order

```
Task 1 (fs/ops.go)     ← no dependencies
Task 2 (fs/ops_test.go) ← depends on Task 1
Task 3 (ui/filelist.go) ← depends on Task 1
Task 4 (ui/layout.go)   ← depends on Task 3
Task 5 (main.go)        ← depends on Task 4
Task 6 (test updates)   ← depends on Tasks 2–5
Task 7 (manual verify)  ← depends on all above
```

Tasks 1–2 can be done in parallel with a first PR; Tasks 3–5 in a second PR; Task 6 in the same PR as the changes it updates.

---

## Risk notes

- **Windows `rundll32`**: This command is available on all supported Windows versions. If it ever fails, the error from `exec.Start()` is surfaced.
- **Linux without `xdg-open`**: Minimal/headless Linux installs may lack `xdg-open`. The `exec.LookPath` check in `OpenFile` catches this and returns a clear error.
- **Non-blocking guarantee**: `exec.Command.Start()` spawns the process and returns immediately. The UI thread is never blocked.
- **Symlinks**: `fs.ListDir` already resolves symlinks via `os.Stat`, so `entry.Path` points to the resolved target, matching OS convention.
