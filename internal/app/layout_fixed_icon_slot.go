package app

import "fyne.io/fyne/v2"

type fixedIconSlotLayout struct {
	side float32
}

func (f fixedIconSlotLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(f.side, f.side)
}

func (f fixedIconSlotLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		if o == nil || !o.Visible() {
			continue
		}
		o.Resize(size)
		o.Move(fyne.NewPos(0, 0))
	}
}
