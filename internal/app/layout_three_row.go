package app

import "fyne.io/fyne/v2"

type threeRowLayout struct{}

func (threeRowLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var w, h float32
	for _, o := range objects {
		if o == nil || !o.Visible() {
			continue
		}
		ms := o.MinSize()
		w = fyne.Max(w, ms.Width)
		h += ms.Height
	}
	return fyne.NewSize(w, h)
}

func (threeRowLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 3 {
		return
	}
	top, mid, bot := objects[0], objects[1], objects[2]
	th := top.MinSize().Height
	midMin := mid.MinSize().Height
	botMin := bot.MinSize().Height
	avail := size.Height - th
	if avail < 0 {
		avail = 0
	}
	extra := avail - midMin - botMin
	if extra < 0 {
		extra = 0
	}
	botH := botMin + extra
	midH := avail - botH
	if midH < midMin {
		midH = midMin
		botH = avail - midH
		if botH < botMin {
			botH = botMin
		}
	}
	top.Resize(fyne.NewSize(size.Width, th))
	top.Move(fyne.NewPos(0, 0))
	mid.Resize(fyne.NewSize(size.Width, midH))
	mid.Move(fyne.NewPos(0, th))
	bot.Resize(fyne.NewSize(size.Width, botH))
	bot.Move(fyne.NewPos(0, th+midH))
}
