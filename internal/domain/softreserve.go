package domain

import (
	"net/url"
	"strings"
)

const maxSheetLink = 500

// sheetLink cleans up a link to a soft reserve sheet and reports whether it
// is one. Any site will do. On softres.it, whoever has the address with its
// admin token controls the sheet, and that is the address its creator sees,
// so only the page itself is kept: members get to read this link.
func sheetLink(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", true
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || !strings.Contains(u.Hostname(), ".") {
		return "", false
	}
	if h := strings.ToLower(u.Hostname()); h == "softres.it" || strings.HasSuffix(h, ".softres.it") {
		u = &url.URL{Scheme: "https", Host: h, Path: u.Path}
	}
	s = u.String()
	return s, len(s) <= maxSheetLink
}
