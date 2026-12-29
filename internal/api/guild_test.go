package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/discordmock"
)

// Officers choose the Discord server whose members may sign in.
func TestGuildIDSetting(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	alice, carol := e.login(t, "alice"), e.login(t, "carol")
	var st map[string]any
	alice.mustJSON("GET", "/api/settings", nil, 200, &st)
	if st["discordGuildId"] != discordmock.GuildID {
		t.Fatalf("starts from the environment: %v", st["discordGuildId"])
	}
	for _, bad := range []string{"", "Our Guild", "123", "https://discord.gg/example"} {
		st["discordGuildId"] = bad
		if code := alice.status("PUT", "/api/settings", st); code != 422 {
			t.Errorf("%q: %d", bad, code)
		}
	}
	if code := carol.status("GET", "/api/settings", nil); code != 403 {
		t.Errorf("member reads settings: %d", code)
	}

	st["discordGuildId"] = " 100000000000000002 "
	alice.mustJSON("PUT", "/api/settings", st, 200, &st)
	if st["discordGuildId"] != "100000000000000002" {
		t.Errorf("saved: %v", st["discordGuildId"])
	}
	// Nobody here is in that server: no new sign-ins, and the next check ends
	// the sessions of people already in.
	if resp := e.loginFlow(t, e.newBrowser(), "bob", ""); resp.StatusCode != http.StatusForbidden {
		t.Errorf("member of another server: %d", resp.StatusCode)
	}
	if err := e.auth.RecheckMembers(t.Context()); err != nil {
		t.Fatal(err)
	}
	if code := carol.status("GET", "/api/me", nil); code != 401 {
		t.Errorf("still signed in after the server changed: %d", code)
	}
}

func TestNoSignInWithoutGuildID(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{noGuild: true})
	resp := e.loginFlow(t, e.newBrowser(), "bob", "")
	if page := readAll(resp); resp.StatusCode != http.StatusForbidden || !strings.Contains(page, "set up yet") {
		t.Fatalf("no server set: %d %s", resp.StatusCode, page)
	}
	admin := authz.Actor{ID: "a", Role: authz.Admin, Active: true}
	st, err := e.svc.GetSettings(t.Context(), admin)
	if err != nil {
		t.Fatal(err)
	}
	// The other settings can be saved before there is an ID.
	if _, err := e.svc.UpdateSettings(t.Context(), admin, *st); err != nil {
		t.Fatal(err)
	}
	st.DiscordGuildID = discordmock.GuildID
	if _, err := e.svc.UpdateSettings(t.Context(), admin, *st); err != nil {
		t.Fatal(err)
	}
	e.login(t, "bob")
}
