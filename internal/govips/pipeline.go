package govips

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/davidbyttow/govips/v2/vips"
)

// Adjustments is a non-destructive description of every edit applied to an
// image. The pipeline rebuilds the result from the source bytes each time, so
// undo/redo is just a matter of restoring an older Adjustments value.
type Adjustments struct {
	Brightness float64 // multiplier, 1.0 = neutral
	Contrast   float64 // multiplier, 1.0 = neutral
	Saturation float64 // multiplier, 1.0 = neutral
	Blur       float64 // gaussian sigma, 0 = off
	Sharpen    float64 // sharpen sigma, 0 = off
	Grayscale  bool
	Rotate     int  // degrees, normalised to 0/90/180/270
	FlipH      bool // mirror horizontally
	FlipV      bool // mirror vertically
}

// NewAdjustments returns a neutral set of adjustments (no visible change).
func NewAdjustments() Adjustments {
	return Adjustments{Brightness: 1, Contrast: 1, Saturation: 1}
}

// IsNeutral reports whether the adjustments would leave the image untouched.
func (a Adjustments) IsNeutral() bool {
	return a == NewAdjustments()
}

// apply mutates the given ImageRef according to the adjustments. Order matters:
// geometry first, then tone/colour, then convolution filters.
func apply(img *vips.ImageRef, a Adjustments) error {
	switch ((a.Rotate % 360) + 360) % 360 {
	case 90:
		if err := img.Rotate(vips.Angle90); err != nil {
			return err
		}
	case 180:
		if err := img.Rotate(vips.Angle180); err != nil {
			return err
		}
	case 270:
		if err := img.Rotate(vips.Angle270); err != nil {
			return err
		}
	}
	if a.FlipH {
		if err := img.Flip(vips.DirectionHorizontal); err != nil {
			return err
		}
	}
	if a.FlipV {
		if err := img.Flip(vips.DirectionVertical); err != nil {
			return err
		}
	}
	// Modulate handles brightness and saturation together in a colour-aware way.
	if a.Brightness != 1 || a.Saturation != 1 {
		if err := img.Modulate(a.Brightness, a.Saturation, 0); err != nil {
			return err
		}
	}
	// Contrast: out = c*in + 128*(1-c), pivoting around mid-grey. The alpha
	// channel (if present) is left untouched.
	if a.Contrast != 1 {
		bands := img.Bands()
		scale := make([]float64, bands)
		offset := make([]float64, bands)
		colourBands := bands
		if bands == 2 || bands == 4 { // last band is alpha
			colourBands = bands - 1
		}
		for i := 0; i < bands; i++ {
			if i < colourBands {
				scale[i] = a.Contrast
				offset[i] = 128 * (1 - a.Contrast)
			} else {
				scale[i] = 1
			}
		}
		if err := img.Linear(scale, offset); err != nil {
			return err
		}
	}
	if a.Grayscale {
		if err := img.ToColorSpace(vips.InterpretationBW); err != nil {
			return err
		}
	}
	if a.Blur > 0 {
		if err := img.GaussianBlur(a.Blur); err != nil {
			return err
		}
	}
	if a.Sharpen > 0 {
		if err := img.Sharpen(a.Sharpen, 1, 2); err != nil {
			return err
		}
	}
	return nil
}

// exportPNG encodes the (already transformed) ref to PNG bytes and closes it.
func exportPNG(img *vips.ImageRef) ([]byte, error) {
	defer img.Close()
	out, _, err := img.ExportPng(vips.NewPngExportParams())
	return out, err
}

// Dimensions reports the pixel width and height of the encoded image in src.
func Dimensions(src []byte) (int, int, error) {
	img, err := vips.NewImageFromBuffer(src)
	if err != nil {
		return 0, 0, err
	}
	defer img.Close()
	return img.Width(), img.Height(), nil
}

// Render applies the adjustments to src and returns a decoded image.Image
// suitable for display in a Fyne canvas.
func Render(src []byte, a Adjustments) (image.Image, error) {
	img, err := vips.NewImageFromBuffer(src)
	if err != nil {
		return nil, err
	}
	if err := apply(img, a); err != nil {
		img.Close()
		return nil, err
	}
	out, err := exportPNG(img)
	if err != nil {
		return nil, err
	}
	return png.Decode(bytes.NewReader(out))
}

// Bake applies the adjustments to src and returns fresh PNG bytes. Use it to
// "flatten" pending edits before a geometry-changing operation such as crop.
func Bake(src []byte, a Adjustments) ([]byte, error) {
	img, err := vips.NewImageFromBuffer(src)
	if err != nil {
		return nil, err
	}
	if err := apply(img, a); err != nil {
		img.Close()
		return nil, err
	}
	return exportPNG(img)
}

// Fit downscales src so its longest edge is at most maxEdge pixels. Images that
// already fit are re-encoded unchanged so callers always get PNG bytes back.
func Fit(src []byte, maxEdge int) ([]byte, error) {
	img, err := vips.NewImageFromBuffer(src)
	if err != nil {
		return nil, err
	}
	longest := img.Width()
	if img.Height() > longest {
		longest = img.Height()
	}
	if longest > maxEdge {
		scale := float64(maxEdge) / float64(longest)
		if err := img.Resize(scale, vips.KernelLanczos3); err != nil {
			img.Close()
			return nil, err
		}
	}
	return exportPNG(img)
}

// Crop extracts a rectangle (in pixels) from src and returns PNG bytes.
func Crop(src []byte, left, top, width, height int) ([]byte, error) {
	img, err := vips.NewImageFromBuffer(src)
	if err != nil {
		return nil, err
	}
	if err := img.ExtractArea(left, top, width, height); err != nil {
		img.Close()
		return nil, err
	}
	return exportPNG(img)
}

// Resize scales src to exactly width x height pixels and returns PNG bytes.
func Resize(src []byte, width, height int) ([]byte, error) {
	img, err := vips.NewImageFromBuffer(src)
	if err != nil {
		return nil, err
	}
	hScale := float64(width) / float64(img.Width())
	vScale := float64(height) / float64(img.Height())
	if err := img.ResizeWithVScale(hScale, vScale, vips.KernelLanczos3); err != nil {
		img.Close()
		return nil, err
	}
	return exportPNG(img)
}

// Export applies the adjustments to src and writes the result to path. The
// output format is chosen from the file extension; quality applies to lossy
// formats (JPEG, WebP).
func Export(src []byte, a Adjustments, path string, quality int) error {
	img, err := vips.NewImageFromBuffer(src)
	if err != nil {
		return err
	}
	defer img.Close()
	if err := apply(img, a); err != nil {
		return err
	}

	var out []byte
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg":
		p := vips.NewJpegExportParams()
		p.Quality = quality
		out, _, err = img.ExportJpeg(p)
	case ".webp":
		p := vips.NewWebpExportParams()
		p.Quality = quality
		out, _, err = img.ExportWebp(p)
	case ".tiff", ".tif":
		out, _, err = img.ExportTiff(vips.NewTiffExportParams())
	default: // .png and everything else
		out, _, err = img.ExportPng(vips.NewPngExportParams())
	}
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}
