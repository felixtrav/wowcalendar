// Package icons has the pictures of World of Warcraft's classes and specs, for
// Discord posts and for members who prefer them on the calendar.
package icons

import (
	"embed"
	"net/http"
)

//go:embed */*.png */*.jpg
var files embed.FS

// specFiles are the pictures not named after the ID of their spec.
var specFiles = map[string]string{
	"beast-mastery":    "beastmastery",
	"marksmanship":     "marksman",
	"feral-dps":        "feral",
	"feral-tank":       "guardian",
	"enhancement-dps":  "enhancement",
	"enhancement-tank": "enhancement",
}

// Read returns the picture of a spec, or of the class itself without one, and
// its media type.
func Read(class, spec string) (data []byte, mediaType string, err error) {
	name := class + "/" + class + ".jpg"
	if spec != "" {
		if f := specFiles[spec]; f != "" {
			spec = f
		}
		name = class + "/" + spec + ".png"
	}
	if data, err = files.ReadFile(name); err != nil {
		return nil, "", err
	}
	return data, http.DetectContentType(data), nil
}
