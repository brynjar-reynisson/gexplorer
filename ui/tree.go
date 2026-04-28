package ui

import (
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"github.com/brynjar-reynisson/gexplorer/fs"
)

// DirTree is the left-panel directory tree widget.
type DirTree struct {
	tree     *widget.Tree
	inReveal bool // suppresses onSelect re-firing during SelectAndReveal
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
			// Empty dirs simply show no children on expand.
			return true
		},
		func(_ bool) fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(uid widget.TreeNodeID, _ bool, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)
			name := filepath.Base(string(uid))
			// filepath.Base("/") returns "." on Unix; filepath.Base("C:\") returns "\" on Windows.
			// In either case fall back to the full UID so root nodes display correctly.
			if name == "." || name == "" || name == string(filepath.Separator) {
				name = string(uid)
			}
			label.SetText(name)
		},
	)

	dt.tree.OnSelected = func(uid widget.TreeNodeID) {
		if dt.inReveal {
			return
		}
		if onSelect != nil {
			onSelect(string(uid))
		}
	}

	return dt
}

// SelectAndReveal expands all ancestor branches and selects the given path.
// Uses inReveal to suppress the onSelect callback from firing during programmatic selection.
func (dt *DirTree) SelectAndReveal(path string) {
	if !filepath.IsAbs(path) {
		return
	}
	dt.inReveal = true
	defer func() { dt.inReveal = false }()
	for _, ancestor := range pathAncestors(path) {
		dt.tree.OpenBranch(widget.TreeNodeID(ancestor))
	}
	dt.tree.Select(widget.TreeNodeID(path))
}

// CanvasObject returns the renderable widget for embedding in layouts.
func (dt *DirTree) CanvasObject() fyne.CanvasObject {
	return dt.tree
}

// pathAncestors returns all ancestors of path from root to direct parent.
// For example: /home/user/docs → [/, /home, /home/user]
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
