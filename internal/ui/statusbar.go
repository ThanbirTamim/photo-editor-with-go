package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// statusBar is the slim footer showing the file name, image size, zoom level
// and the most recent status message.
type statusBar struct {
	name    *widget.Label
	dims    *widget.Label
	zoom    *widget.Label
	message *canvas.Text
	view    fyne.CanvasObject
}

func newStatusBar() *statusBar {
	s := &statusBar{
		name:    widget.NewLabel("No image"),
		dims:    widget.NewLabel("—"),
		zoom:    widget.NewLabel("100%"),
		message: canvas.NewText("Ready", colMuted),
	}
	s.message.TextSize = 12

	left := container.NewHBox(
		widget.NewIcon(nil),
		s.name,
		widget.NewSeparator(),
		s.dims,
	)
	right := container.NewHBox(
		s.message,
		widget.NewSeparator(),
		s.zoom,
	)
	bar := container.NewBorder(nil, nil, left, right, layout.NewSpacer())
	s.view = container.NewVBox(widget.NewSeparator(), bar)
	return s
}

func (s *statusBar) CanvasObject() fyne.CanvasObject { return s.view }

func (s *statusBar) SetName(name string) {
	if name == "" {
		name = "No image"
	}
	s.name.SetText(name)
}

func (s *statusBar) SetDims(w, h int) {
	if w == 0 && h == 0 {
		s.dims.SetText("—")
		return
	}
	s.dims.SetText(fmt.Sprintf("%d × %d px", w, h))
}

func (s *statusBar) SetZoom(percent int) {
	s.zoom.SetText(fmt.Sprintf("%d%%", percent))
}

func (s *statusBar) SetMessage(msg string) {
	s.message.Text = msg
	s.message.Refresh()
}
