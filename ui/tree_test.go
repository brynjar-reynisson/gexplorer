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
	dt.SelectAndReveal("") // non-absolute path — must not panic
}
