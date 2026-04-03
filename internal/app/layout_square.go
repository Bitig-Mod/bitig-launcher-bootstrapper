package app

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

type fixedSquareLayout struct {
	side float32
}

func (f fixedSquareLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSquareSize(f.side)
}

func (f fixedSquareLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}
	s := f.side
	if size.Width < s {
		s = size.Width
	}
	if size.Height < s {
		s = size.Height
	}
	o := objects[0]
	o.Resize(fyne.NewSquareSize(s))
	o.Move(fyne.NewPos((size.Width-s)/2, (size.Height-s)/2))
}

func newSquareCell(side float32, obj fyne.CanvasObject) *fyne.Container {
	return container.New(fixedSquareLayout{side: side}, obj)
}
