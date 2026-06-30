// Package version holds the application's identity and build metadata.
package version

const (
	// Name is the product name shown in the window title and About dialog.
	Name = "Aperture"
	// Version is the semantic version of the build.
	Version = "0.1.0"
)

// String returns a human-friendly "Name vX.Y.Z" label.
func String() string { return Name + " v" + Version }
