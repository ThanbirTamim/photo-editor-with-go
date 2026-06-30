package ui

import (
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// IconSet loads the PNG toolbar icons from disk. When an icon file is missing
// it falls back to a built-in Fyne theme icon, so the app always runs even
// before the assets are in place.
type IconSet struct {
	dir   string
	cache map[string]fyne.Resource
}

// NewIconSet creates a loader rooted at dir (e.g. "assets/icons").
func NewIconSet(dir string) *IconSet {
	return &IconSet{dir: dir, cache: map[string]fyne.Resource{}}
}

func (s *IconSet) get(name string, fallback fyne.Resource) fyne.Resource {
	if r, ok := s.cache[name]; ok {
		return r
	}
	var res fyne.Resource = fallback
	if b, err := os.ReadFile(filepath.Join(s.dir, name+".png")); err == nil {
		res = fyne.NewStaticResource(name+".png", b)
	}
	s.cache[name] = res
	return res
}

// Each accessor maps one scaffolded PNG to a theme fallback.
func (s *IconSet) App() fyne.Resource    { return s.get("app", theme.MediaPhotoIcon()) }
func (s *IconSet) Open() fyne.Resource   { return s.get("open", theme.FolderOpenIcon()) }
func (s *IconSet) Save() fyne.Resource   { return s.get("save", theme.DocumentSaveIcon()) }
func (s *IconSet) Export() fyne.Resource { return s.get("export", theme.DownloadIcon()) }
func (s *IconSet) Undo() fyne.Resource   { return s.get("undo", theme.ContentUndoIcon()) }
func (s *IconSet) Redo() fyne.Resource   { return s.get("redo", theme.ContentRedoIcon()) }
func (s *IconSet) Crop() fyne.Resource   { return s.get("crop", theme.ContentCutIcon()) }
func (s *IconSet) RoundCrop() fyne.Resource {
	return s.get("round_crop", theme.RadioButtonCheckedIcon())
}
func (s *IconSet) Resize() fyne.Resource     { return s.get("resize", theme.ViewFullScreenIcon()) }
func (s *IconSet) RotateLeft() fyne.Resource { return s.get("rotate_left", theme.HistoryIcon()) }
func (s *IconSet) RotateRight() fyne.Resource {
	return s.get("rotate_right", theme.ViewRefreshIcon())
}
func (s *IconSet) FlipH() fyne.Resource   { return s.get("flip_horizontal", theme.ViewRestoreIcon()) }
func (s *IconSet) FlipV() fyne.Resource   { return s.get("flip_vertical", theme.ViewRestoreIcon()) }
func (s *IconSet) ZoomIn() fyne.Resource  { return s.get("zoom_in", theme.ZoomInIcon()) }
func (s *IconSet) ZoomOut() fyne.Resource { return s.get("zoom_out", theme.ZoomOutIcon()) }
func (s *IconSet) BackgroundRemove() fyne.Resource {
	return s.get("background_remove", theme.VisibilityOffIcon())
}
func (s *IconSet) Enhance() fyne.Resource { return s.get("enhance", theme.ColorPaletteIcon()) }
