package app

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type windowDragLayer struct {
	widget.BaseWidget
}

func newWindowDragLayer() fyne.CanvasObject {
	d := &windowDragLayer{}
	d.ExtendBaseWidget(d)
	return d
}

func (d *windowDragLayer) MouseDown(e *desktop.MouseEvent) {
	if e.Button == desktop.MouseButtonPrimary {
		platformBeginWindowDrag()
	}
}

func (d *windowDragLayer) MouseUp(*desktop.MouseEvent) {}

func (d *windowDragLayer) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(colorTransparent))
}

type hSpacerDrag struct {
	widget.BaseWidget
}

func newHSpacerDrag() fyne.CanvasObject {
	s := &hSpacerDrag{}
	s.ExtendBaseWidget(s)
	return s
}

func (s *hSpacerDrag) ExpandHorizontal() bool { return true }
func (s *hSpacerDrag) ExpandVertical() bool   { return false }

func (s *hSpacerDrag) MouseDown(e *desktop.MouseEvent) {
	if e.Button == desktop.MouseButtonPrimary {
		platformBeginWindowDrag()
	}
}

func (s *hSpacerDrag) MouseUp(*desktop.MouseEvent) {}

func (s *hSpacerDrag) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(colorTransparent))
}

var _ layout.SpacerObject = (*hSpacerDrag)(nil)
