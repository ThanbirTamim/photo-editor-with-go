// Package govips wraps the libvips bindings behind a small, application-focused
// API. The rest of the program never imports the raw vips package directly.
package govips

import (
	"sync"

	"github.com/davidbyttow/govips/v2/vips"
)

var startOnce sync.Once

// Startup boots libvips. It is safe to call more than once; only the first
// call has any effect. Call Shutdown once on program exit.
func Startup() {
	startOnce.Do(func() {
		// Keep libvips quiet unless something actually goes wrong.
		vips.LoggingSettings(nil, vips.LogLevelError)
		vips.Startup(nil)
	})
}

// Shutdown releases all libvips resources. Defer this in main().
func Shutdown() {
	vips.Shutdown()
}
