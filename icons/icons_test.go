package icons

import (
	"testing"

	"github.com/felixtrav/wow-calendar/internal/wow"
)

func TestEveryClassAndSpecHasAPicture(t *testing.T) {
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
	if _, _, err := Read("..", "icons"); err == nil {
		t.Error("read something else")
	}
}
