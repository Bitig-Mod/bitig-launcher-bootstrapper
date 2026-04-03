package app

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

type chromeIconButton struct {
	widget.BaseWidget
	glyph string
	onTap func()
	hover bool
}

func newChromeIconButton(glyph string, onTap func()) fyne.CanvasObject {
	b := &chromeIconButton{glyph: glyph, onTap: onTap}
	b.ExtendBaseWidget(b)
	return b
}

func (b *chromeIconButton) Tapped(*fyne.PointEvent) {
	if b.onTap != nil {
		b.onTap()
	}
}

func (b *chromeIconButton) MouseIn(*desktop.MouseEvent) {
	b.hover = true
	b.Refresh()
}

func (b *chromeIconButton) MouseMoved(*desktop.MouseEvent) {}

func (b *chromeIconButton) MouseOut() {
	b.hover = false
	b.Refresh()
}

func (b *chromeIconButton) Cursor() desktop.Cursor {
	return desktop.PointerCursor
}

func (b *chromeIconButton) CreateRenderer() fyne.WidgetRenderer {
	t := canvas.NewText(b.glyph, colorChromeIcon)
	t.TextStyle = fyne.TextStyle{Bold: true}
	t.Alignment = fyne.TextAlignCenter
	return &chromeIconRenderer{btn: b, text: t}
}

type chromeIconRenderer struct {
	btn  *chromeIconButton
	text *canvas.Text
}

func (r *chromeIconRenderer) Destroy() {}

func (r *chromeIconRenderer) Layout(size fyne.Size) {
	r.text.Resize(size)
	r.text.Move(fyne.NewPos(0, 0))
}

func (r *chromeIconRenderer) MinSize() fyne.Size {
	return r.text.MinSize()
}

func (r *chromeIconRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.text}
}

func (r *chromeIconRenderer) Refresh() {
	if r.btn.hover {
		r.text.Color = colorAccentGold
	} else {
		r.text.Color = colorChromeIcon
	}
	canvas.Refresh(r.text)
}

var (
	_ fyne.Tappable       = (*chromeIconButton)(nil)
	_ desktop.Hoverable   = (*chromeIconButton)(nil)
	_ desktop.Cursorable  = (*chromeIconButton)(nil)
)
