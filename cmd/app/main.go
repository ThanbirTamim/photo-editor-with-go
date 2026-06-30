// Command app is the entry point for the Aperture photo editor.
package main

import (
	"photoeditor/configs"
	"photoeditor/internal/govips"
	"photoeditor/internal/ui"
)

func main() {
	// libvips must be started before any image work and shut down on exit.
	govips.Startup()
	defer govips.Shutdown()

	ui.Run(configs.Default())
}
