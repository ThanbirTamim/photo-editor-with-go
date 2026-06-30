# Aperture — Go + govips Photo Editor

A desktop photo editor built with **Fyne** (UI) and **govips** (libvips bindings)
for fast, high-quality image processing.

![Aperture UI](ui.png)

## Features

- Non-destructive live adjustments: brightness, contrast, saturation, blur, sharpen, grayscale
- Geometry: rotate 90°, flip horizontal/vertical, crop, resize
- Full undo / redo history
- Zoom in / out / reset, fast live preview on a downscaled copy, full-resolution export
- Export to PNG / JPEG / WebP / TIFF (quality-aware)
- Polished dark theme; PNG toolbar icons with built-in fallbacks

## Requirements

- Go 1.23+
- libvips (`brew install vips` on macOS — detected: 8.18.3)
- pkg-config

## Run

```bash
go mod tidy      # resolves Fyne + govips and writes go.sum
go run ./cmd/app
```

## Build

```bash
go build -o bin/aperture ./cmd/app
```

## Keyboard shortcuts

| Action      | Shortcut            |
|-------------|---------------------|
| Open        | Cmd/Ctrl + O        |
| Export      | Cmd/Ctrl + S        |
| Undo        | Cmd/Ctrl + Z        |
| Redo        | Cmd/Ctrl + Shift + Z|
| Zoom in/out | Cmd/Ctrl + = / −    |
| Zoom 100%   | Cmd/Ctrl + 0        |

## Layout

```
cmd/app/main.go            entry point (vips startup + UI)
configs/app_config.go      runtime config
internal/govips/           libvips wrapper: init + processing pipeline
internal/editor/           session state, history, undo/redo
internal/ui/               Fyne UI: theme, toolbar, sidebar, canvas, dialogs
pkg/version/               app identity
assets/icons/              PNG toolbar icons (optional; theme fallbacks used if absent)
```

## Notes

Icons are loaded from `assets/icons/*.png` at runtime; any missing icon falls
back to a built-in Fyne theme icon, so the app runs even with an empty icon
folder. AI features (background removal, upscaling) are intentionally left out
of this core build — they need an external model backend and can be added under
`internal/ai/` later.

# Project Saffolding



```
photo-editor-with-go/
│
├── .gitignore
├── README.md
├── go.mod
├── go.sum
│
├── cmd/
│   └── app/
│       └── main.go
│
├── assets/
│   ├── icons/
│   │   ├── app.png
│   │   ├── open.png
│   │   ├── save.png
│   │   ├── undo.png
│   │   ├── redo.png
│   │   ├── crop.png
│   │   ├── round_crop.png
│   │   ├── resize.png
│   │   ├── rotate_left.png
│   │   ├── rotate_right.png
│   │   ├── flip_horizontal.png
│   │   ├── flip_vertical.png
│   │   ├── zoom_in.png
│   │   ├── zoom_out.png
│   │   ├── background_remove.png
│   │   ├── enhance.png
│   │   └── export.png
│   │
│   ├── images/
│   │
│   └── themes/
│       ├── dark.json
│       └── light.json
│
├── configs/
│   └── app_config.go
│
├── internal/
│   │
│   ├── app/
│   │   ├── application.go
│   │   ├── bootstrap.go
│   │   └── dependency.go
│   │
│   ├── ui/
│   │   ├── main_window.go
│   │   ├── menu.go
│   │   ├── toolbar.go
│   │   ├── statusbar.go
│   │   ├── left_sidebar.go
│   │   ├── right_sidebar.go
│   │   ├── image_canvas.go
│   │   ├── property_panel.go
│   │   ├── history_panel.go
│   │   ├── preview_panel.go
│   │   ├── dialogs.go
│   │   ├── shortcuts.go
│   │   └── theme.go
│   │
│   ├── canvas/
│   │   ├── canvas.go
│   │   ├── renderer.go
│   │   ├── viewport.go
│   │   ├── selection.go
│   │   ├── crop_overlay.go
│   │   ├── zoom.go
│   │   ├── pan.go
│   │   └── mouse_events.go
│   │
│   ├── editor/
│   │   ├── editor.go
│   │   ├── pipeline.go
│   │   ├── session.go
│   │   ├── history.go
│   │   ├── undo.go
│   │   ├── redo.go
│   │   └── operation.go
│   │
│   ├── operations/
│   │   ├── resize.go
│   │   ├── crop.go
│   │   ├── round_crop.go
│   │   ├── rotate.go
│   │   ├── flip.go
│   │   ├── background_remove.go
│   │   ├── enhance.go
│   │   ├── sharpen.go
│   │   ├── blur.go
│   │   ├── brightness.go
│   │   ├── contrast.go
│   │   ├── saturation.go
│   │   ├── grayscale.go
│   │   ├── watermark.go
│   │   ├── compress.go
│   │   └── export.go
│   │
│   ├── imaging/
│   │   ├── loader.go
│   │   ├── saver.go
│   │   ├── thumbnail.go
│   │   ├── metadata.go
│   │   ├── format.go
│   │   └── image_info.go
│   │
│   ├── govips/
│   │   ├── init.go
│   │   ├── resize.go
│   │   ├── crop.go
│   │   ├── rotate.go
│   │   ├── flip.go
│   │   ├── sharpen.go
│   │   ├── blur.go
│   │   ├── enhance.go
│   │   ├── export.go
│   │   └── metadata.go
│   │
│   ├── ai/
│   │   ├── background_remove.go
│   │   ├── upscale.go
│   │   ├── auto_enhance.go
│   │   └── face_enhance.go
│   │
│   ├── services/
│   │   ├── file_service.go
│   │   ├── image_service.go
│   │   ├── export_service.go
│   │   ├── history_service.go
│   │   └── settings_service.go
│   │
│   ├── models/
│   │   ├── image.go
│   │   ├── project.go
│   │   ├── history.go
│   │   ├── selection.go
│   │   └── settings.go
│   │
│   ├── commands/
│   │   ├── command.go
│   │   ├── resize_command.go
│   │   ├── crop_command.go
│   │   ├── rotate_command.go
│   │   ├── flip_command.go
│   │   ├── background_remove_command.go
│   │   ├── enhance_command.go
│   │   └── export_command.go
│   │
│   ├── events/
│   │   ├── event_bus.go
│   │   ├── image_events.go
│   │   ├── ui_events.go
│   │   └── history_events.go
│   │
│   ├── shortcuts/
│   │   └── keyboard.go
│   │
│   ├── theme/
│   │   ├── dark.go
│   │   ├── light.go
│   │   └── manager.go
│   │
│   └── utils/
│       ├── file.go
│       ├── image.go
│       ├── math.go
│       ├── color.go
│       ├── logger.go
│       └── validation.go
│
├── pkg/
│   └── version/
│       └── version.go
│
├── scripts/
│   ├── build.sh
│   └── release.sh
│
└── test/
    ├── test_images/
    └── benchmark/
```