// Package editor holds the editing session: the loaded image, the current set
// of adjustments and the undo/redo history. It is the façade the UI talks to
// and is safe for concurrent use.
package editor

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"sync"

	"photoeditor/internal/govips"
)

// snapshot is one entry on the undo/redo stack. It captures everything needed
// to fully restore an editing state.
type snapshot struct {
	base    []byte // full-resolution source bytes
	preview []byte // downscaled bytes used for fast live rendering
	adj     govips.Adjustments
}

// Editor owns a single image editing session.
type Editor struct {
	mu sync.Mutex

	base        []byte // full-resolution image bytes
	preview     []byte // downscaled image bytes (longest edge = previewMaxEdge)
	committed   govips.Adjustments
	previewEdge int

	path  string // last loaded/saved path
	dirty bool   // unsaved changes since load/export

	undo []snapshot
	redo []snapshot
}

// New creates an empty editor. previewMaxEdge bounds the live-preview size.
func New(previewMaxEdge int) *Editor {
	return &Editor{previewEdge: previewMaxEdge, committed: govips.NewAdjustments()}
}

// Load reads an image from disk and resets the session.
func (e *Editor) Load(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	preview, err := govips.Fit(raw, e.previewEdge)
	if err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.base = raw
	e.preview = preview
	e.committed = govips.NewAdjustments()
	e.path = path
	e.dirty = false
	e.undo, e.redo = nil, nil
	return nil
}

// HasImage reports whether an image is loaded.
func (e *Editor) HasImage() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.base != nil
}

// Path returns the file path of the loaded image.
func (e *Editor) Path() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.path
}

// Name returns the base file name of the loaded image, or "" when empty.
func (e *Editor) Name() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.path == "" {
		return ""
	}
	return filepath.Base(e.path)
}

// Committed returns the last committed adjustments (the history baseline).
func (e *Editor) Committed() govips.Adjustments {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.committed
}

// Dimensions returns the full-resolution width and height.
func (e *Editor) Dimensions() (int, int, error) {
	e.mu.Lock()
	base := e.base
	e.mu.Unlock()
	if base == nil {
		return 0, 0, errors.New("no image loaded")
	}
	return govips.Dimensions(base)
}

// Preview renders the downscaled image with the supplied (possibly uncommitted)
// adjustments. This is what the UI shows while dragging sliders.
func (e *Editor) Preview(a govips.Adjustments) (image.Image, error) {
	e.mu.Lock()
	preview := e.preview
	e.mu.Unlock()
	if preview == nil {
		return nil, errors.New("no image loaded")
	}
	return govips.Render(preview, a)
}

// pushUndoLocked stores the current state so it can be restored later. Caller
// must hold e.mu.
func (e *Editor) pushUndoLocked() {
	e.undo = append(e.undo, snapshot{base: e.base, preview: e.preview, adj: e.committed})
	e.redo = nil
}

// Commit records a new committed adjustments value on the history stack. Call
// it once an interactive change (e.g. a slider drag) settles.
func (e *Editor) Commit(a govips.Adjustments) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if a == e.committed {
		return
	}
	e.pushUndoLocked()
	e.committed = a
	e.dirty = true
}

// bakeLocked flattens working adjustments into fresh full-res bytes. Caller
// must hold e.mu.
func (e *Editor) bakeLocked(working govips.Adjustments) ([]byte, error) {
	return govips.Bake(e.base, working)
}

// Crop flattens the working adjustments, crops the full-resolution image and
// resets adjustments to neutral. Coordinates are in full-resolution pixels.
func (e *Editor) Crop(working govips.Adjustments, left, top, width, height int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	baked, err := e.bakeLocked(working)
	if err != nil {
		return err
	}
	cropped, err := govips.Crop(baked, left, top, width, height)
	if err != nil {
		return err
	}
	preview, err := govips.Fit(cropped, e.previewEdge)
	if err != nil {
		return err
	}
	e.pushUndoLocked()
	e.base, e.preview = cropped, preview
	e.committed = govips.NewAdjustments()
	e.dirty = true
	return nil
}

// ResizeTo flattens the working adjustments and rescales the full image.
func (e *Editor) ResizeTo(working govips.Adjustments, width, height int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	baked, err := e.bakeLocked(working)
	if err != nil {
		return err
	}
	resized, err := govips.Resize(baked, width, height)
	if err != nil {
		return err
	}
	preview, err := govips.Fit(resized, e.previewEdge)
	if err != nil {
		return err
	}
	e.pushUndoLocked()
	e.base, e.preview = resized, preview
	e.committed = govips.NewAdjustments()
	e.dirty = true
	return nil
}

// Export writes the full-resolution image (with working adjustments applied)
// to path. quality applies to lossy formats.
func (e *Editor) Export(path string, working govips.Adjustments, quality int) error {
	e.mu.Lock()
	base := e.base
	e.mu.Unlock()
	if base == nil {
		return errors.New("no image loaded")
	}
	if err := govips.Export(base, working, path, quality); err != nil {
		return err
	}
	e.mu.Lock()
	e.dirty = false
	e.mu.Unlock()
	return nil
}

// CanUndo / CanRedo report stack availability.
func (e *Editor) CanUndo() bool { e.mu.Lock(); defer e.mu.Unlock(); return len(e.undo) > 0 }
func (e *Editor) CanRedo() bool { e.mu.Lock(); defer e.mu.Unlock(); return len(e.redo) > 0 }

// Undo restores the previous state and returns its adjustments so the UI can
// resync its widgets. ok is false when there is nothing to undo.
func (e *Editor) Undo() (a govips.Adjustments, ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.undo) == 0 {
		return e.committed, false
	}
	e.redo = append(e.redo, snapshot{base: e.base, preview: e.preview, adj: e.committed})
	s := e.undo[len(e.undo)-1]
	e.undo = e.undo[:len(e.undo)-1]
	e.base, e.preview, e.committed = s.base, s.preview, s.adj
	e.dirty = true
	return e.committed, true
}

// Redo reapplies the next state. ok is false when there is nothing to redo.
func (e *Editor) Redo() (a govips.Adjustments, ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.redo) == 0 {
		return e.committed, false
	}
	e.undo = append(e.undo, snapshot{base: e.base, preview: e.preview, adj: e.committed})
	s := e.redo[len(e.redo)-1]
	e.redo = e.redo[:len(e.redo)-1]
	e.base, e.preview, e.committed = s.base, s.preview, s.adj
	e.dirty = true
	return e.committed, true
}
