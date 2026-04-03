package app

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
)

const progressStripRadius float32 = 6

type stripLayouter struct {
	prog binding.Float
}

func (s stripLayouter) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(120, 26)
}

func (s stripLayouter) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) != 3 {
		return
	}
	track := objects[0].(*canvas.Rectangle)
	fill := objects[1].(*canvas.Rectangle)
	label := objects[2].(*canvas.Text)
	track.Move(fyne.NewPos(0, 0))
	track.Resize(size)
	track.CornerRadius = progressStripRadius
	v, err := s.prog.Get()
	if err != nil {
		v = 0
	}
	r := float32(v)
	if r < 0 {
		r = 0
	}
	if r > 1 {
		r = 1
	}
	fw := size.Width * r
	fill.Hidden = fw < 1
	if !fill.Hidden {
		fill.Move(fyne.NewPos(0, 0))
		fill.Resize(fyne.NewSize(fw, size.Height))
		fill.CornerRadius = progressStripRadius
	}
	label.Move(fyne.NewPos(0, 0))
	label.Resize(size)
	pct := int(r*100 + 0.5)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	label.Text = fmt.Sprintf("%d%%", pct)
	if r >= 0.14 {
		label.Color = colorOnPrimary
	} else {
		label.Color = colorAccentGold
	}
	canvas.Refresh(track)
	canvas.Refresh(fill)
	canvas.Refresh(label)
}

func newGoldProgressStrip(prog binding.Float) *fyne.Container {
	track := canvas.NewRectangle(colorProgressTrack)
	fill := canvas.NewRectangle(colorAccentGold)
	label := canvas.NewText("0%", colorAccentGold)
	label.TextStyle = fyne.TextStyle{Bold: true}
	label.Alignment = fyne.TextAlignCenter
	c := container.New(stripLayouter{prog: prog}, track, fill, label)
	prog.AddListener(binding.NewDataListener(func() {
		fyne.Do(func() { c.Refresh() })
	}))
	return c
}
