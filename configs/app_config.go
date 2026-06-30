// Package configs centralises runtime configuration for the application.
package configs

// Config holds tunable settings used while wiring up the app.
type Config struct {
	AppID          string  // reverse-DNS id used by Fyne for preferences storage
	WindowWidth    float32 // initial window width
	WindowHeight   float32 // initial window height
	IconsDir       string  // directory that holds the PNG toolbar icons
	PreviewMaxEdge int     // longest edge (px) used for the live editing preview
	DefaultQuality int     // default JPEG/WebP export quality (1-100)
}

// Default returns the standard configuration.
func Default() *Config {
	return &Config{
		AppID:          "com.softzino.aperture",
		WindowWidth:    1320,
		WindowHeight:   840,
		IconsDir:       "assets/icons",
		PreviewMaxEdge: 1600,
		DefaultQuality: 90,
	}
}
