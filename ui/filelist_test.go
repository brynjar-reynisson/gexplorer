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

	fl.SetPath("C:/path/that/does/not/exist/ever") // must not panic; shows error row
}
