package ui

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

var imageExtensions = []string{".jpg", ".jpeg", ".png", ".webp", ".tif", ".tiff", ".gif"}

// openImage shows a file picker and loads the chosen image.
func (u *UI) openImage() {
	fd := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil {
			u.fail("Open failed", err)
			return
		}
		if r == nil {
			return // cancelled
		}
		path := r.URI().Path()
		_ = r.Close()

		u.status.SetMessage("Loading…")
		if err := u.ed.Load(path); err != nil {
			u.fail("Could not load image", err)
			return
		}
		u.working = u.ed.Committed()
		u.syncControls()
		u.img.ResetZoom()
		u.afterStateChange("Loaded " + filepath.Base(path))
	}, u.win)
	fd.SetFilter(storage.NewExtensionFileFilter(imageExtensions))
	fd.Resize(fyne.NewSize(820, 560))
	fd.Show()
}

// exportImage shows a save picker and writes the edited full-resolution image.
func (u *UI) exportImage() {
	if !u.requireImage() {
		return
	}
	fd := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
		if err != nil {
			u.fail("Export failed", err)
			return
		}
		if w == nil {
			return
		}
		path := w.URI().Path()
		_ = w.Close()
		if filepath.Ext(path) == "" {
			path += ".png"
		}
		u.status.SetMessage("Exporting…")
		if err := u.ed.Export(path, u.working, u.cfg.DefaultQuality); err != nil {
			u.fail("Export failed", err)
			return
		}
		u.status.SetMessage("Exported " + filepath.Base(path))
	}, u.win)

	suggested := "untitled.png"
	if name := u.ed.Name(); name != "" {
		ext := filepath.Ext(name)
		suggested = strings.TrimSuffix(name, ext) + "-edited" + orDefault(ext, ".png")
	}
	fd.SetFileName(suggested)
	fd.Resize(fyne.NewSize(820, 560))
	fd.Show()
}

// showCropDialog asks for a pixel rectangle and crops the full image.
func (u *UI) showCropDialog() {
	if !u.requireImage() {
		return
	}
	w, h, err := u.ed.Dimensions()
	if err != nil {
		u.fail("Crop failed", err)
		return
	}

	x := widget.NewEntry()
	x.SetText("0")
	y := widget.NewEntry()
	y.SetText("0")
	cw := widget.NewEntry()
	cw.SetText(strconv.Itoa(w))
	ch := widget.NewEntry()
	ch.SetText(strconv.Itoa(h))

	form := []*widget.FormItem{
		widget.NewFormItem("X", x),
		widget.NewFormItem("Y", y),
		widget.NewFormItem("Width", cw),
		widget.NewFormItem("Height", ch),
	}

	d := dialog.NewForm("Crop image", "Crop", "Cancel", form, func(ok bool) {
		if !ok {
			return
		}
		px, e1 := atoiClamp(x.Text, 0, w-1)
		py, e2 := atoiClamp(y.Text, 0, h-1)
		pw, e3 := atoiClamp(cw.Text, 1, w-px)
		ph, e4 := atoiClamp(ch.Text, 1, h-py)
		if err := firstErr(e1, e2, e3, e4); err != nil {
			u.fail("Invalid crop values", err)
			return
		}
		if err := u.ed.Crop(u.working, px, py, pw, ph); err != nil {
			u.fail("Crop failed", err)
			return
		}
		u.working = u.ed.Committed()
		u.syncControls()
		u.afterStateChange(fmt.Sprintf("Cropped to %d × %d", pw, ph))
	}, u.win)
	d.Resize(fyne.NewSize(360, 300))
	d.Show()
}

// showResizeDialog asks for a target size and rescales the full image.
func (u *UI) showResizeDialog() {
	if !u.requireImage() {
		return
	}
	w, h, err := u.ed.Dimensions()
	if err != nil {
		u.fail("Resize failed", err)
		return
	}

	we := widget.NewEntry()
	we.SetText(strconv.Itoa(w))
	he := widget.NewEntry()
	he.SetText(strconv.Itoa(h))

	form := []*widget.FormItem{
		widget.NewFormItem("Width", we),
		widget.NewFormItem("Height", he),
	}

	d := dialog.NewForm("Resize image", "Resize", "Cancel", form, func(ok bool) {
		if !ok {
			return
		}
		nw, e1 := atoiClamp(we.Text, 1, 20000)
		nh, e2 := atoiClamp(he.Text, 1, 20000)
		if err := firstErr(e1, e2); err != nil {
			u.fail("Invalid size", err)
			return
		}
		if err := u.ed.ResizeTo(u.working, nw, nh); err != nil {
			u.fail("Resize failed", err)
			return
		}
		u.working = u.ed.Committed()
		u.syncControls()
		u.afterStateChange(fmt.Sprintf("Resized to %d × %d", nw, nh))
	}, u.win)
	d.Resize(fyne.NewSize(360, 220))
	d.Show()
}

// fail reports an error to the user via a dialog and the status bar.
func (u *UI) fail(title string, err error) {
	u.status.SetMessage(title)
	dialog.ShowError(fmt.Errorf("%s: %w", title, err), u.win)
}

// requireImage ensures an image is loaded, warning the user otherwise.
func (u *UI) requireImage() bool {
	if !u.ed.HasImage() {
		dialog.ShowInformation("No image", "Open an image first.", u.win)
		return false
	}
	return true
}

// --- small helpers ---

func atoiClamp(s string, min, max int) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, fmt.Errorf("%q is not a whole number", s)
	}
	if v < min {
		v = min
	}
	if v > max {
		v = max
	}
	return v, nil
}

func firstErr(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
