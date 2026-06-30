package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"photoeditor/pkg/version"
)

// buildToolbar constructs the top action bar. Buttons are grouped into logical
// clusters separated by thin dividers.
func (u *UI) buildToolbar() fyne.CanvasObject {
	iconBtn := func(res fyne.Resource, fn func()) *widget.Button {
		b := widget.NewButtonWithIcon("", res, fn)
		b.Importance = widget.LowImportance
		return b
	}

	// Branding.
	logo := canvas.NewImageFromResource(u.icons.App())
	logo.SetMinSize(fyne.NewSize(22, 22))
	logo.FillMode = canvas.ImageFillContain
	title := widget.NewLabelWithStyle(version.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	brand := container.NewHBox(logo, title)

	// File cluster.
	openBtn := iconBtn(u.icons.Open(), u.openImage)
	saveBtn := iconBtn(u.icons.Save(), u.exportImage)

	// History cluster.
	u.undoBtn = iconBtn(u.icons.Undo(), u.undo)
	u.redoBtn = iconBtn(u.icons.Redo(), u.redo)

	// Transform cluster.
	rotLeft := iconBtn(u.icons.RotateLeft(), func() { u.rotate(-90) })
	rotRight := iconBtn(u.icons.RotateRight(), func() { u.rotate(90) })
	flipH := iconBtn(u.icons.FlipH(), func() { u.flip(true, false) })
	flipV := iconBtn(u.icons.FlipV(), func() { u.flip(false, true) })

	// View cluster.
	zoomIn := iconBtn(u.icons.ZoomIn(), func() { u.zoom(1.25) })
	zoomOut := iconBtn(u.icons.ZoomOut(), func() { u.zoom(0.8) })

	// Primary export action.
	exportBtn := widget.NewButtonWithIcon("Export", u.icons.Export(), u.exportImage)
	exportBtn.Importance = widget.HighImportance

	sep := func() fyne.CanvasObject { return widget.NewSeparator() }

	bar := container.NewHBox(
		brand, sep(),
		openBtn, saveBtn, sep(),
		u.undoBtn, u.redoBtn, sep(),
		rotLeft, rotRight, flipH, flipV, sep(),
		zoomIn, zoomOut,
		layout.NewSpacer(),
		exportBtn,
	)

	padded := container.NewPadded(bar)
	return container.NewVBox(padded, widget.NewSeparator())
}
