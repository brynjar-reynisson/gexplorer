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
