package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// sliderSpec describes one adjustment slider.
type sliderSpec struct {
	label  string
	min    float64
	max    float64
	step   float64
	get    func() float64  // read current working value
	set    func(v float64) // write working value
	format func(v float64) string
}

// buildSidebar builds the scrollable right-hand panel of adjustment controls.
func (u *UI) buildSidebar() fyne.CanvasObject {
	pct := func(v float64) string { return fmt.Sprintf("%d%%", int(v*100)) }

	specs := []sliderSpec{
		{"Brightness", 0.2, 2.0, 0.01, func() float64 { return u.working.Brightness }, func(v float64) { u.working.Brightness = v }, pct},
		{"Contrast", 0.2, 2.0, 0.01, func() float64 { return u.working.Contrast }, func(v float64) { u.working.Contrast = v }, pct},
		{"Saturation", 0.0, 2.0, 0.01, func() float64 { return u.working.Saturation }, func(v float64) { u.working.Saturation = v }, pct},
		{"Blur", 0.0, 12.0, 0.1, func() float64 { return u.working.Blur }, func(v float64) { u.working.Blur = v }, func(v float64) string { return fmt.Sprintf("%.1f", v) }},
		{"Sharpen", 0.0, 6.0, 0.1, func() float64 { return u.working.Sharpen }, func(v float64) { u.working.Sharpen = v }, func(v float64) string { return fmt.Sprintf("%.1f", v) }},
	}

	adjRows := []fyne.CanvasObject{}
	for i := range specs {
		spec := specs[i]
		slider := widget.NewSlider(spec.min, spec.max)
		slider.Step = spec.step
		slider.SetValue(spec.get())

		value := widget.NewLabel(spec.format(spec.get()))
		value.Alignment = fyne.TextAlignTrailing

		slider.OnChanged = func(v float64) {
			spec.set(v)
			value.SetText(spec.format(v))
			u.requestPreview()
		}
		slider.OnChangeEnded = func(v float64) {
			spec.set(v)
			u.commitWorking()
		}

		u.sliders = append(u.sliders, sliderBinding{slider: slider, value: value, spec: spec})

		header := container.NewBorder(nil, nil,
			widget.NewLabelWithStyle(spec.label, fyne.TextAlignLeading, fyne.TextStyle{}),
			value)
		adjRows = append(adjRows, container.NewVBox(header, slider))
	}

	u.grayCheck = widget.NewCheck("Grayscale", func(b bool) {
		u.working.Grayscale = b
		u.requestPreview()
		u.commitWorking()
	})
	adjRows = append(adjRows, u.grayCheck)

	adjustments := widget.NewCard("Adjustments", "", container.NewVBox(adjRows...))

	// Transform card.
	transform := widget.NewCard("Transform", "", container.NewVBox(
		container.NewGridWithColumns(2,
			widget.NewButtonWithIcon("Rotate L", u.icons.RotateLeft(), func() { u.rotate(-90) }),
			widget.NewButtonWithIcon("Rotate R", u.icons.RotateRight(), func() { u.rotate(90) }),
			widget.NewButtonWithIcon("Flip H", u.icons.FlipH(), func() { u.flip(true, false) }),
			widget.NewButtonWithIcon("Flip V", u.icons.FlipV(), func() { u.flip(false, true) }),
		),
		widget.NewButtonWithIcon("Crop…", u.icons.Crop(), u.showCropDialog),
		widget.NewButtonWithIcon("Resize…", u.icons.Resize(), u.showResizeDialog),
	))

	// Session card.
	resetBtn := widget.NewButton("Reset adjustments", u.resetAdjustments)
	resetBtn.Importance = widget.WarningImportance
	exportBtn := widget.NewButtonWithIcon("Export image", u.icons.Export(), u.exportImage)
	exportBtn.Importance = widget.HighImportance
	session := widget.NewCard("Session", "", container.NewVBox(resetBtn, exportBtn))

	content := container.NewVBox(adjustments, transform, session)
	scroll := container.NewVScroll(container.NewPadded(content))
	scroll.SetMinSize(fyne.NewSize(280, 0))

	return container.NewHBox(widget.NewSeparator(), scroll)
}

// sliderBinding ties a slider+label to its spec so the UI can resync after
// undo/redo or a reset.
type sliderBinding struct {
	slider *widget.Slider
	value  *widget.Label
	spec   sliderSpec
}

// syncControls pushes the current working adjustments back into every widget
// without firing their change handlers' side effects (we suppress rendering).
func (u *UI) syncControls() {
	u.suppress = true
	for _, b := range u.sliders {
		v := b.spec.get()
		b.slider.SetValue(v)
		b.value.SetText(b.spec.format(v))
	}
	u.grayCheck.SetChecked(u.working.Grayscale)
	u.suppress = false
}
