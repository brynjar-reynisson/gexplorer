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
