package ui

import (
	"image"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const (
	minZoom = 0.1
	maxZoom = 8.0
)

// imageView is the central canvas. It shows the edited image, supports zooming
// and shows a friendly placeholder when nothing is loaded.
type imageView struct {
	raw         *canvas.Image
	placeholder *widget.Label
	stack       *container.Scroll
	view        fyne.CanvasObject // the outer object to drop into the layout

	natural fyne.Size // intrinsic pixel size of the current image
	scale   float32   // current zoom factor
}

func newImageView() *imageView {
	raw := canvas.NewImageFromImage(nil)
	raw.FillMode = canvas.ImageFillContain
	raw.ScaleMode = canvas.ImageScaleFastest

	placeholder := widget.NewLabelWithStyle(
		"Open an image to begin\n\n⌘O / Ctrl+O",
		fyne.TextAlignCenter,
		fyne.TextStyle{Italic: true},
	)

	scroll := container.NewScroll(raw)

	v := &imageView{
		raw:         raw,
		placeholder: placeholder,
		stack:       scroll,
		scale:       1,
	}
	// Show the placeholder until the first image arrives.
	v.view = container.NewStack(container.NewCenter(placeholder))
	return v
}

// CanvasObject returns the object to embed in the window layout.
func (v *imageView) CanvasObject() fyne.CanvasObject { return v.view }

// SetImage swaps in a freshly rendered image and keeps the current zoom.
func (v *imageView) SetImage(im image.Image) {
	first := v.raw.Image == nil
	v.raw.Image = im
	b := im.Bounds()
	v.natural = fyne.NewSize(float32(b.Dx()), float32(b.Dy()))
	if first {
		// Replace the placeholder with the live scroll view.
		stack := v.view.(*fyne.Container)
		stack.Objects = []fyne.CanvasObject{v.stack}
		stack.Refresh()
	}
	v.applyScale()
}

func (v *imageView) applyScale() {
	if v.natural.IsZero() {
		return
	}
	v.raw.SetMinSize(fyne.NewSize(v.natural.Width*v.scale, v.natural.Height*v.scale))
	canvas.Refresh(v.raw)
	v.stack.Refresh()
}

// Zoom multiplies the current zoom by factor, clamped to sane limits.
func (v *imageView) Zoom(factor float32) {
	v.scale *= factor
	if v.scale < minZoom {
		v.scale = minZoom
	}
	if v.scale > maxZoom {
		v.scale = maxZoom
	}
	v.applyScale()
}

// ResetZoom returns to 100%.
func (v *imageView) ResetZoom() {
	v.scale = 1
	v.applyScale()
}

// ZoomPercent returns the current zoom for display (e.g. 100 for 1.0x).
func (v *imageView) ZoomPercent() int { return int(v.scale * 100) }
