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
	if len(menu.Items) == 0 {
		return
	}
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
				label.Importance = widget.MediumImportance
				label.SetText("")
				label.onDoubleTap = nil
				return
			}
			entry := fl.entries[id.Row]
			// Grey out the error placeholder row (Path is empty, not a dir)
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
				label.onDoubleTap = func() {
					if fl.onFolderActivated != nil {
						fl.onFolderActivated(entry.Path)
					}
				}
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
