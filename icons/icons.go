// Package icons has World of Warcraft's pictures of classes, specs, roles,
// answers and professions, for Discord posts and for members who prefer them on
// the calendar.
package icons

import (
	"embed"
	"net/http"
)

//go:embed */*.png */*.jpg
var files embed.FS

// fileNames are the pictures whose files aren't named after what they show.
var fileNames = map[string]string{
	"beast-mastery": "beastmastery",
	"marksmanship":  "marksman",
	"feral-dps":     "feral",
	"feral-tank":    "guardian",

	// In roles and ui: small ones for the calendar, large ones for Discord.
	"tank":           "tank_button_small",
	"healer":         "healer_button_small",
	"dps":            "dps_button_small",
	"leader":         "leader_button_small",
	"check":          "checkmark_glpyh_medium",
	"cross":          "cross_glyph_medium",
	"question":       "question_glyph_medium",
	"tank-large":     "tank_button_large",
	"healer-large":   "healer_button_large",
	"dps-large":      "dps_button_large",
	"leader-large":   "leader_button_large",
	"check-large":    "checkmark_button_large",
	"cross-large":    "cross_button_large",
	"question-large": "question_button_large",
	"need":           "loot_need_glpyh_tiny",
	"lfg":            "lfg_small",
}

// Read returns a picture and its media type: of a class's spec, of the class
// itself without a name, or one from "roles", "ui" or "professions".
func Read(group, name string) (data []byte, mediaType string, err error) {
	file := group + "/" + group + ".jpg"
	if name != "" {
		if f := fileNames[name]; f != "" {
			name = f
		}
		file = group + "/" + name + ".png"
	}
	if data, err = files.ReadFile(file); err != nil {
		return nil, "", err
	}
	return data, http.DetectContentType(data), nil
}
