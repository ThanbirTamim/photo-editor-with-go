package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// editorTheme is a refined dark theme with a single indigo accent. It keeps the
// canvas the visual focus while toolbars and panels recede into the background.
type editorTheme struct{}

var _ fyne.Theme = editorTheme{}

// Palette.
var (
	colBackground = color.NRGBA{R: 0x16, G: 0x18, B: 0x1F, A: 0xFF} // app background
	colSurface    = color.NRGBA{R: 0x1E, G: 0x21, B: 0x2B, A: 0xFF} // panels / cards
	colInput      = color.NRGBA{R: 0x12, G: 0x14, B: 0x1A, A: 0xFF} // input wells
	colButton     = color.NRGBA{R: 0x2A, G: 0x2E, B: 0x3B, A: 0xFF} // idle buttons
	colHover      = color.NRGBA{R: 0x34, G: 0x39, B: 0x49, A: 0xFF}
	colAccent     = color.NRGBA{R: 0x6C, G: 0x8C, B: 0xFF, A: 0xFF} // indigo accent
	colForeground = color.NRGBA{R: 0xE8, G: 0xEA, B: 0xF2, A: 0xFF}
	colMuted      = color.NRGBA{R: 0x8B, G: 0x90, B: 0xA0, A: 0xFF}
	colSeparator  = color.NRGBA{R: 0x2C, G: 0x30, B: 0x3D, A: 0xFF}
)

func (editorTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return colBackground
	case theme.ColorNameForeground:
		return colForeground
	case theme.ColorNameDisabled, theme.ColorNamePlaceHolder:
		return colMuted
	case theme.ColorNamePrimary, theme.ColorNameFocus, theme.ColorNameSelection:
		return colAccent
	case theme.ColorNameHover:
		return colHover
	case theme.ColorNameButton:
		return colButton
	case theme.ColorNameInputBackground:
		return colInput
	case theme.ColorNameInputBorder, theme.ColorNameSeparator:
		return colSeparator
	case theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return colSurface
	case theme.ColorNameShadow:
		return color.NRGBA{A: 0x66}
	case theme.ColorNameScrollBar:
		return color.NRGBA{R: 0x3A, G: 0x40, B: 0x52, A: 0xCC}
	default:
		return theme.DefaultTheme().Color(name, theme.VariantDark)
	}
}

func (editorTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (editorTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (editorTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameText:
		return 13
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return 8
	case theme.SizeNameScrollBar:
		return 10
	default:
		return theme.DefaultTheme().Size(name)
	}
}
