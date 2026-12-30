package icons

import (
	"testing"

	"github.com/felixtrav/wow-calendar/internal/wow"
)

func TestEverythingHasAPicture(t *testing.T) {
	for _, class := range wow.Classes {
		if _, media, err := Read(class, ""); err != nil || media != "image/jpeg" {
			t.Errorf("%s: %q %v", class, media, err)
		}
		for _, spec := range wow.SpecsOf(class) {
			if _, media, err := Read(class, spec); err != nil || media != "image/png" {
				t.Errorf("%s %s: %q %v", spec, class, media, err)
			}
		}
	}
	for _, p := range wow.Professions() {
		if _, media, err := Read("professions", p.ID); err != nil || media != "image/png" {
			t.Errorf("%s: %q %v", p.ID, media, err)
		}
	}
	for group, names := range map[string][]string{"roles": append([]string{"leader"}, wow.Roles...), "ui": {"check", "cross", "question"}} {
		for _, name := range names {
			for _, size := range []string{"", "-large"} {
				// Discord takes emoji of up to 256 KiB.
				if data, media, err := Read(group, name+size); err != nil || media != "image/png" || len(data) > 256<<10 {
					t.Errorf("%s: %q %v", name+size, media, err)
				}
			}
		}
	}
	for _, name := range []string{"need", "lfg"} {
		if _, media, err := Read("ui", name); err != nil || media != "image/png" {
			t.Errorf("%s: %q %v", name, media, err)
		}
	}
	if _, _, err := Read("..", "icons"); err == nil {
		t.Error("read something else")
	}
}
