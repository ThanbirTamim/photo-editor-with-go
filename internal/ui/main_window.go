package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"photoeditor/configs"
	"photoeditor/internal/editor"
	"photoeditor/internal/govips"
	"photoeditor/pkg/version"
)

// UI owns the Fyne application, the window and all wired-up state.
type UI struct {
	app fyne.App
	win fyne.Window
	cfg *configs.Config

	icons *IconSet
	ed    *editor.Editor

	// Live, uncommitted adjustments reflected by the sliders.
	working govips.Adjustments

	// Widgets that need updating from many places.
	img       *imageView
	status    *statusBar
	sliders   []sliderBinding
	grayCheck *widget.Check
	undoBtn   *widget.Button
	redoBtn   *widget.Button

	// suppress is true while we programmatically update controls, so their
	// change handlers don't trigger renders or history writes.
	suppress bool
}

// Run builds the window and blocks until it is closed.
func Run(cfg *configs.Config) {
	a := app.NewWithID(cfg.AppID)
	a.Settings().SetTheme(editorTheme{})

	u := &UI{
		app:     a,
		cfg:     cfg,
		icons:   NewIconSet(cfg.IconsDir),
		ed:      editor.New(cfg.PreviewMaxEdge),
		working: govips.NewAdjustments(),
	}
	u.win = a.NewWindow(version.String())
	u.win.SetIcon(u.icons.App())
	u.win.Resize(fyne.NewSize(cfg.WindowWidth, cfg.WindowHeight))
	u.win.CenterOnScreen()

	u.img = newImageView()
	u.status = newStatusBar()

	toolbar := u.buildToolbar()
	sidebar := u.buildSidebar()

	center := container.NewPadded(u.img.CanvasObject())

	content := container.NewBorder(
		toolbar,                 // top
		u.status.CanvasObject(), // bottom
		nil,                     // left
		sidebar,                 // right
		center,                  // center
	)

	u.win.SetContent(content)
	u.setupShortcuts()
	u.refreshHistoryButtons()
	u.status.SetMessage("Ready — open an image to begin")
	u.win.ShowAndRun()
}

// requestPreview re-renders the live preview from the current working
// adjustments. It runs synchronously on the downscaled preview, which keeps it
// fast enough for slider drags.
func (u *UI) requestPreview() {
	if u.suppress || !u.ed.HasImage() {
		return
	}
	im, err := u.ed.Preview(u.working)
	if err != nil {
		u.status.SetMessage("Render error: " + err.Error())
		return
	}
	u.img.SetImage(im)
	u.status.SetZoom(u.img.ZoomPercent())
}

// commitWorking records the current working adjustments on the history stack.
func (u *UI) commitWorking() {
	if u.suppress || !u.ed.HasImage() {
		return
	}
	u.ed.Commit(u.working)
	u.refreshHistoryButtons()
}

// afterStateChange refreshes everything following a structural change (load,
// crop, resize, undo, redo).
func (u *UI) afterStateChange(msg string) {
	u.requestPreview()
	if w, h, err := u.ed.Dimensions(); err == nil {
		u.status.SetDims(w, h)
	}
	u.status.SetName(u.ed.Name())
	u.status.SetZoom(u.img.ZoomPercent())
	u.status.SetMessage(msg)
	u.refreshHistoryButtons()
}

func (u *UI) refreshHistoryButtons() {
	if u.undoBtn == nil {
		return
	}
	if u.ed.CanUndo() {
		u.undoBtn.Enable()
	} else {
		u.undoBtn.Disable()
	}
	if u.ed.CanRedo() {
		u.redoBtn.Enable()
	} else {
		u.redoBtn.Disable()
	}
}

// --- actions wired to toolbar/sidebar/shortcuts ---

func (u *UI) undo() {
	if a, ok := u.ed.Undo(); ok {
		u.working = a
		u.syncControls()
		u.afterStateChange("Undo")
	}
}

func (u *UI) redo() {
	if a, ok := u.ed.Redo(); ok {
		u.working = a
		u.syncControls()
		u.afterStateChange("Redo")
	}
}

func (u *UI) rotate(delta int) {
	if !u.requireImage() {
		return
	}
	u.working.Rotate = ((u.working.Rotate+delta)%360 + 360) % 360
	u.requestPreview()
	u.commitWorking()
	u.status.SetMessage("Rotated")
}

func (u *UI) flip(h, v bool) {
	if !u.requireImage() {
		return
	}
	if h {
		u.working.FlipH = !u.working.FlipH
	}
	if v {
		u.working.FlipV = !u.working.FlipV
	}
	u.requestPreview()
	u.commitWorking()
	u.status.SetMessage("Flipped")
}

func (u *UI) zoom(factor float32) {
	u.img.Zoom(factor)
	u.status.SetZoom(u.img.ZoomPercent())
}

func (u *UI) resetAdjustments() {
	if !u.requireImage() {
		return
	}
	u.working = govips.NewAdjustments()
	u.syncControls()
	u.requestPreview()
	u.commitWorking()
	u.status.SetMessage("Adjustments reset")
}

// setupShortcuts registers keyboard accelerators.
func (u *UI) setupShortcuts() {
	add := func(key fyne.KeyName, mod fyne.KeyModifier, fn func()) {
		u.win.Canvas().AddShortcut(&desktop.CustomShortcut{KeyName: key, Modifier: mod},
			func(fyne.Shortcut) { fn() })
	}
	add(fyne.KeyO, fyne.KeyModifierShortcutDefault, u.openImage)
	add(fyne.KeyS, fyne.KeyModifierShortcutDefault, u.exportImage)
	add(fyne.KeyZ, fyne.KeyModifierShortcutDefault, u.undo)
	add(fyne.KeyZ, fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift, u.redo)
	add(fyne.KeyEqual, fyne.KeyModifierShortcutDefault, func() { u.zoom(1.25) })
	add(fyne.KeyMinus, fyne.KeyModifierShortcutDefault, func() { u.zoom(0.8) })
	add(fyne.Key0, fyne.KeyModifierShortcutDefault, func() {
		u.img.ResetZoom()
		u.status.SetZoom(u.img.ZoomPercent())
	})
}
