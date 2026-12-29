package domain

import (
	"strings"
	"testing"
)

func TestSheetLink(t *testing.T) {
	for in, want := range map[string]string{
		"":                       "",
		"  ":                     "",
		"softres.it/raid/abc123": "https://softres.it/raid/abc123",
		" https://softres.it/raid/abc123?adminToken=s3cret#x": "https://softres.it/raid/abc123",
		"http://WWW.softres.it/raid/abc123?adminToken=s3cret": "https://www.softres.it/raid/abc123",
		"https://sheets.example.com/a?id=1#gid=2":             "https://sheets.example.com/a?id=1#gid=2",
	} {
		if got, ok := sheetLink(in); !ok || got != want {
			t.Errorf("%q: %q %v", in, got, ok)
		}
	}
	for _, in := range []string{"javascript:alert(1)", "javascript://x.y/%0aalert(1)", "ftp://a.b/c", "abc123", "https://me:pw@a.b/", "two words.it", "https://a.b/" + strings.Repeat("x", 500)} {
		if got, ok := sheetLink(in); ok {
			t.Errorf("%q accepted as %q", in, got)
		}
	}
}
