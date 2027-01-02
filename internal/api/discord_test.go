package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/felixtrav/wow-calendar/internal/discordmock"
	"github.com/felixtrav/wow-calendar/internal/store"
)

// discordMessage is a message or an answer to a button, as Discord gets it.
type discordMessage struct {
	Content string
	Flags   int
	Embeds  []struct {
		Title, URL, Description string
		Fields                  []struct{ Name, Value string }
	}
	Components []struct {
		Components []struct {
			Type       int
			Label, URL string
			CustomID   string `json:"custom_id"`
			Options    []struct {
				Label, Value, Description string
				Default                   bool
			}
		}
	}
}

// text is everything the message says, for searching.
func (m discordMessage) text() string { b, _ := json.Marshal(m); return string(b) }

// id is the custom ID of the button or dropdown whose label or ID starts with s.
func (m discordMessage) id(t *testing.T, s string) string {
	t.Helper()
	for _, r := range m.Components {
		for _, c := range r.Components {
			if c.Label == s || strings.HasPrefix(c.CustomID, s+":") {
				return c.CustomID
			}
		}
	}
	t.Fatalf("no %q in %s", s, m.text())
	return ""
}

func (m discordMessage) options(t *testing.T, menu string) (values []string, chosen string) {
	t.Helper()
	for _, r := range m.Components {
		for _, c := range r.Components {
			if strings.HasPrefix(c.CustomID, menu+":") {
				for _, o := range c.Options {
					values = append(values, o.Value)
					if o.Default {
						chosen = o.Value
					}
				}
			}
		}
	}
	return values, chosen
}

func parseMessage(t *testing.T, data []byte) discordMessage {
	t.Helper()
	if problem := discordmock.CheckMessage(data); problem != "" {
		t.Fatalf("Discord would refuse this message (%s): %s", problem, data)
	}
	var m discordMessage
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// press answers with what the user sees after pressing something, and whether
// that replaces the message it was on.
func (e *env) press(t *testing.T, user, message, id string, values ...string) (discordMessage, bool) {
	t.Helper()
	status, body, err := e.discord.Press(context.Background(), user, message, id, values...)
	if err != nil || status != 200 {
		t.Fatalf("press %s: %d %s %v", id, status, body, err)
	}
	var out struct {
		Type int
		Data json.RawMessage
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	return parseMessage(t, out.Data), out.Type == 7
}

// posts waits until the channels look right.
func (e *env) posts(t *testing.T, what string, ok func([]discordmock.Message) bool) []discordmock.Message {
	t.Helper()
	var got []discordmock.Message
	for range 250 {
		if got = e.discord.Messages(); ok(got) && e.saved(got) {
			for _, m := range got {
				parseMessage(t, m.Body)
			}
			return got
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("waiting until %s; messages: %+v\n%s", what, got, e.logs.String())
	return nil
}

// saved reports whether the bot has stored all these messages, which it does
// right after sending them.
func (e *env) saved(messages []discordmock.Message) bool {
	for _, m := range messages {
		var n int64
		if err := e.db.R.Model(&store.DiscordPost{}).Where("message_id = ?", m.ID).Count(&n).Error; err != nil || n == 0 {
			return false
		}
	}
	return true
}

func count(n int) func([]discordmock.Message) bool {
	return func(m []discordmock.Message) bool { return len(m) == n }
}

func says(i int, texts ...string) func([]discordmock.Message) bool {
	return func(m []discordmock.Message) bool {
		if len(m) <= i {
			return false
		}
		for _, s := range texts {
			if !strings.Contains(string(m[i].Body), s) {
				return false
			}
		}
		return true
	}
}

// useBot sets the default channel.
func (c *client) useBot(channel string) {
	c.t.Helper()
	c.mustJSON("GET", "/api/discord/channels", nil, 200, nil)
	c.setSettings(map[string]any{"discordChannelId": channel}, 200)
}

func (c *client) setSettings(changes map[string]any, want int) {
	c.t.Helper()
	var st map[string]any
	c.mustJSON("GET", "/api/settings", nil, 200, &st)
	delete(st, "storageUsed")
	for k, v := range changes {
		st[k] = v
	}
	c.mustJSON("PUT", "/api/settings", st, want, nil)
}

// inDays is a run some days from now, at a full hour.
func inDays(days int, extra map[string]any) map[string]any {
	at := time.Now().UTC().Truncate(time.Hour).Add(time.Duration(days) * 24 * time.Hour)
	m := map[string]any{"start": at.Format("2006-01-02T15:04:05"), "end": at.Add(2 * time.Hour).Format("2006-01-02T15:04:05"),
		"runType": "raid-40", "instanceId": "onyxias-lair"}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func (c *client) addCharacter(name, class, spec, off string) {
	c.t.Helper()
	c.mustJSON("POST", "/api/me/characters", map[string]any{"name": name, "class": class, "spec": spec, "offSpec": off}, 200, nil)
}

func TestDiscordChannels(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{bot: true})
	alice, bob, carol := e.login(t, "alice"), e.login(t, "bob"), e.login(t, "carol")
	var st struct {
		Channels []struct{ ID, Name, Category string }
		Problem  string
	}
	alice.mustJSON("GET", "/api/discord/channels", nil, 200, &st)
	if fmt.Sprint(st.Channels) != fmt.Sprintf("[{%s raids Runs} {%s dungeons Runs}]", discordmock.ChannelRaids, discordmock.ChannelDungeons) || st.Problem != "" {
		t.Fatalf("channels: %+v", st)
	}
	bob.mustJSON("GET", "/api/discord/channels", nil, 200, nil)
	if got := carol.status("GET", "/api/discord/channels", nil); got != 403 {
		t.Fatalf("members choose no channels: %d", got)
	}
	// Not one the bot can post in, so nobody can point it there.
	alice.setSettings(map[string]any{"discordChannelId": discordmock.ChannelOfficers}, 422)
	if got := bob.status("POST", "/api/events", inDays(1, map[string]any{"timeZone": "UTC", "discordChannelId": "1"})); got != 422 {
		t.Fatalf("unknown channel: %d", got)
	}
	alice.setSettings(map[string]any{"discordDaysAhead": 0}, 422)

	e.discord.SetInteractionsURL("https://elsewhere.example")
	alice.mustJSON("GET", "/api/discord/channels", nil, 200, &st)
	if st.Problem != "endpoint" {
		t.Fatalf("problem: %+v", st)
	}
	e.discord.SetDown(true)
	alice.mustJSON("GET", "/api/discord/channels", nil, 200, &st)
	if st.Problem != "unreachable" {
		t.Fatalf("problem: %+v", st)
	}
}

func TestWithoutDiscordBot(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	alice := e.login(t, "alice")
	if got := alice.status("GET", "/api/discord/channels", nil); got != 404 {
		t.Fatalf("channels: %d", got)
	}
	if got := mustDo(t, http.DefaultClient, mustReq(t, "POST", e.appURL+"/api/discord/interactions", strings.NewReader("{}"))).StatusCode; got == 200 {
		t.Fatalf("interactions: %d", got)
	}
}

func TestDiscordPosts(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{bot: true})
	alice, bob := e.login(t, "alice"), e.login(t, "bob")

	// Nothing goes anywhere until there is a channel.
	bob.createEvent(inDays(20, map[string]any{"title": "Far *away*", "plannedBosses": []string{"onyxia"}}))
	time.Sleep(100 * time.Millisecond)
	e.posts(t, "nothing is posted", count(0))
	alice.useBot(discordmock.ChannelRaids)
	got := e.posts(t, "the run is posted", count(1))
	m := parseMessage(t, got[0].Body)
	em := m.Embeds[0]
	about := regexp.MustCompile(`<(:\w+:)\d+>`).ReplaceAllString(em.Description, "$1")
	if em.Title != "" || len(em.Fields) != 1 || !strings.Contains(em.Fields[0].Value, "· **[Drops]("+e.appURL+"/raids/onyxias-lair)") || !strings.HasPrefix(about, "### [(40) Onyxia's Lair](http") || !strings.Contains(about, ":D>\n🕒 **<t:") || strings.Contains(about, "away") ||
		!regexp.MustCompile(`\n:RaidLeader: <@300000000000000002>[\x{2003}\x{2005}]+:GroupFinder: \*\*0/40\*\*$`).MatchString(about) {
		t.Fatalf("post: %s", m.text())
	}

	// A series gets one post per night, once it is close enough.
	weekly := bob.createEvent(inDays(2, map[string]any{"rrule": "FREQ=WEEKLY", "title": "Weekly", "discordChannelId": discordmock.ChannelDungeons}))
	got = e.posts(t, "one night is posted", count(2))
	if got[1].ChannelID != discordmock.ChannelDungeons {
		t.Fatalf("channel: %+v", got[1])
	}
	first := weekly.StartUTC
	night := "/events/" + weekly.ID + "?occurrence=" + url.QueryEscape(first.Format(time.RFC3339))
	if m := parseMessage(t, got[1].Body); !strings.Contains(m.Embeds[0].Description, "[(40) Onyxia's Lair]("+e.appURL+night+")") {
		t.Fatalf("link: %s", m.Embeds[0].Description)
	}

	// Changes edit the message.
	bob.signUp(weekly, &first, "Bob Boulder", "going", 200)
	after := e.posts(t, "the sign-up shows", says(1, ":FrostMage:", "@300000000000000002", "1/40"))
	if len(after) != 2 || after[1].ID != got[1].ID {
		t.Fatalf("not edited in place: %+v", after)
	}

	// Moving the series, and splitting it, keeps the post.
	version := func() string {
		var ev Event
		bob.mustJSON("GET", "/api/events/"+weekly.ID, nil, 200, &ev)
		return fmt.Sprint(ev.Version)
	}
	moved := first.Add(time.Hour)
	bob.mustJSON("PATCH", "/api/events/"+weekly.ID+"?scope=all", map[string]any{"start": moved.Format("2006-01-02T15:04:05"), "end": moved.Add(time.Hour).Format("2006-01-02T15:04:05")}, 200, nil, "If-Match", version())
	after = e.posts(t, "the new time shows", says(1, fmt.Sprintf("t:%d:t", moved.Unix()), ":FrostMage:"))
	if len(after) != 2 || after[1].ID != got[1].ID {
		t.Fatalf("moving made another post: %+v", after)
	}
	alice.setSettings(map[string]any{"discordDaysAhead": 10}, 200)
	e.posts(t, "the second night is posted", count(3))
	second := moved.Add(7 * 24 * time.Hour)
	scoped := func(scope string, at time.Time) string {
		return "/api/events/" + weekly.ID + "?scope=" + scope + "&occurrence=" + url.QueryEscape(at.Format(time.RFC3339))
	}
	bob.mustJSON("PATCH", scoped("following", second), map[string]any{"description": "Second half"}, 200, nil, "If-Match", version())
	after = e.posts(t, "the split shows", says(2, "Second half"))
	if len(after) != 3 {
		t.Fatalf("splitting made another post: %+v", after)
	}

	// Where a night is posted is up to the whole run.
	if s := bob.status("PATCH", scoped("this", moved), map[string]any{"discordHidden": true}, "If-Match", version()); s != 422 && s != 400 {
		t.Fatalf("one night: %d", s)
	}

	// A deleted night takes its post with it, and only that.
	bob.mustJSON("DELETE", scoped("this", moved), nil, 204, nil, "If-Match", version())
	after = e.posts(t, "the night's post is gone", count(2))
	if after[0].ID != got[0].ID || !says(1, "Second half")(after) {
		t.Fatalf("removed the wrong post: %+v", after)
	}
}

func TestDiscordPostChoices(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{bot: true})
	alice, bob := e.login(t, "alice"), e.login(t, "bob")
	alice.useBot(discordmock.ChannelRaids)
	hidden := bob.createEvent(inDays(1, map[string]any{"discordHidden": true}))
	shown := bob.createEvent(inDays(2, nil))
	got := e.posts(t, "only one is posted", count(1))
	if !strings.Contains(string(got[0].Body), shown.ID) {
		t.Fatalf("posted the wrong run: %s", got[0].Body)
	}
	patch := func(ev Event, body map[string]any) {
		t.Helper()
		var now Event
		bob.mustJSON("GET", "/api/events/"+ev.ID, nil, 200, &now)
		bob.mustJSON("PATCH", "/api/events/"+ev.ID, body, 200, nil, "If-Match", fmt.Sprint(now.Version))
	}
	patch(shown, map[string]any{"discordHidden": true})
	e.posts(t, "the post is gone", count(0))
	patch(hidden, map[string]any{"discordHidden": false})
	e.posts(t, "the other is posted", count(1))
	patch(hidden, map[string]any{"discordChannelId": discordmock.ChannelDungeons})
	e.posts(t, "the post moves", func(m []discordmock.Message) bool {
		return len(m) == 1 && m[0].ChannelID == discordmock.ChannelDungeons
	})

	// Someone who deletes the post on Discord means it.
	e.discord.DeleteMessage(e.discord.Messages()[0].ID)
	patch(hidden, map[string]any{"description": "Renamed"})
	time.Sleep(200 * time.Millisecond)
	patch(hidden, map[string]any{"description": "Renamed again"})
	time.Sleep(200 * time.Millisecond)
	e.posts(t, "it stays deleted", count(0))
	// Leaving the run out and putting it back in is how to get it back.
	patch(hidden, map[string]any{"discordHidden": true})
	time.Sleep(200 * time.Millisecond)
	patch(hidden, map[string]any{"discordHidden": false})
	e.posts(t, "it is posted again", count(1))

	// Repeating or not, it is the same post.
	id := e.discord.Messages()[0].ID
	patch(hidden, map[string]any{"rrule": "FREQ=WEEKLY", "description": "Every week"})
	e.posts(t, "the series keeps the post", func(m []discordmock.Message) bool { return len(m) == 1 && m[0].ID == id && says(0, "Every week")(m) })
	patch(hidden, map[string]any{"rrule": "", "description": "Just once"})
	e.posts(t, "the single run keeps the post", func(m []discordmock.Message) bool { return len(m) == 1 && m[0].ID == id && says(0, "Just once")(m) })

	bob.mustJSON("DELETE", "/api/events/"+hidden.ID, nil, 204, nil, "If-Match", func() string {
		var ev Event
		bob.mustJSON("GET", "/api/events/"+hidden.ID, nil, 200, &ev)
		return fmt.Sprint(ev.Version)
	}())
	e.posts(t, "the post is gone with the run", count(0))
	bob.mustJSON("POST", "/api/events/"+hidden.ID+"/restore", nil, 200, nil)
	e.posts(t, "the run is back", says(0, "role:tank"))

	// Cancelled or not, a deleted run has no post.
	bob.mustJSON("PUT", "/api/events/"+hidden.ID+"/cancelled", map[string]any{"cancelled": true}, 200, nil)
	e.posts(t, "the run is cancelled", says(0, "was cancelled"))
	bob.mustJSON("DELETE", "/api/events/"+hidden.ID, nil, 204, nil)
	e.posts(t, "the cancelled run's post is gone", count(0))

	// Earlier versions left the posts of deleted runs; they go along with the next change.
	if err := e.svc.SaveDiscordPost(t.Context(), store.DiscordPost{EventID: hidden.ID, OccurrenceAt: store.OneOff, ChannelID: discordmock.ChannelRaids, MessageID: "1"}); err != nil {
		t.Fatal(err)
	}
	bob.createEvent(inDays(3, nil))
	e.posts(t, "another run is posted", count(1))
	for range 100 {
		var left int64
		if err := e.svc.DB.R.Model(&store.DiscordPost{}).Where("event_id = ?", hidden.ID).Count(&left).Error; err != nil {
			t.Fatal(err)
		}
		if left == 0 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("the old post is still there")
}

func TestDiscordSignUp(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{bot: true})
	alice, bob := e.login(t, "alice"), e.login(t, "bob")
	alice.useBot(discordmock.ChannelRaids)
	ev := bob.createEvent(inDays(2, map[string]any{"title": "Dungeon night", "runType": "dungeon-5", "instanceId": ""}))
	post := e.posts(t, "the run is posted", count(1))[0].ID

	// Carol never signed in to the calendar.
	m, replaces := e.press(t, "carol", post, "role:tank")
	if replaces || m.Flags != 64 {
		t.Fatalf("must be a private answer: %s", m.text())
	}
	if !strings.Contains(m.Content, "haven't signed in") || m.Components[0].Components[0].URL != e.appURL+"/auth/login?return=%2Fcharacters" {
		t.Fatalf("unknown user: %s", m.text())
	}
	carol := e.login(t, "carol")
	m, _ = e.press(t, "carol", post, "role:tank")
	if !strings.Contains(m.Content, "any characters") {
		t.Fatalf("no characters: %s", m.text())
	}

	carol.addCharacter("Carol Stone", "warrior", "protection", "fury")
	carol.addCharacter("Leaf Willow", "druid", "feral-tank", "restoration")
	carol.addCharacter("Frost Bite", "mage", "frost", "")
	m, _ = e.press(t, "carol", post, "role:tank")
	chars, chosen := m.options(t, "char")
	specs, spec := m.options(t, "spec")
	if len(chars) != 2 || chosen != chars[0] || fmt.Sprint(specs) != "[protection]" || spec != "protection" {
		t.Fatalf("tank choices: %s", m.text())
	}
	m, replaces = e.press(t, "carol", "", m.id(t, "char"), chars[1])
	if !replaces {
		t.Fatal("choosing must not make another message")
	}
	if specs, _ = m.options(t, "spec"); fmt.Sprint(specs) != "[feral-tank]" {
		t.Fatalf("specs follow the character: %s", m.text())
	}
	m, _ = e.press(t, "carol", "", m.id(t, "Sign up"))
	if !strings.Contains(m.Content, "You're signed up for Dungeon night** with Leaf Willow, <:FeralTankDruid:") {
		t.Fatalf("signed up: %s", m.text())
	}
	r := carol.roster(ev, nil)
	if len(r.Signups) != 1 || r.Signups[0].Spec != "feral-tank" || r.Signups[0].Role != "tank" || r.Signups[0].Status != store.SignupGoing {
		t.Fatalf("roster: %+v", r.Signups)
	}
	e.posts(t, "the roster shows", says(0, "Tanks (1)", "FeralTankDruid"))

	// Changing one's mind, keeping the note from the web.
	carol.mustJSON("PUT", signupPath(ev, nil, "/me"), map[string]any{"characterName": "Leaf Willow", "class": "druid", "spec": "feral-tank", "status": "going", "note": "Bring potions"}, 200, nil)
	m, _ = e.press(t, "carol", post, "role:dps")
	if !strings.Contains(m.Content, "You're signed up with Leaf Willow, <:FeralTankDruid:") {
		t.Fatalf("already signed up: %s", m.text())
	}
	m, _ = e.press(t, "carol", "", m.id(t, "I'll be late"))
	r = carol.roster(ev, nil)
	if s := r.Signups[0]; s.Status != store.SignupLate || s.Role != "dps" || s.Note != "Bring potions" {
		t.Fatalf("late: %+v", s)
	}
	m, _ = e.press(t, "carol", "", m.id(t, "Withdraw"))
	if r = carol.roster(ev, nil); len(r.Signups) != 0 || !strings.Contains(m.Content, "off the roster") {
		t.Fatalf("withdraw: %s %+v", m.text(), r.Signups)
	}

	// Nobody can use a character or spec that isn't theirs.
	bob.addCharacter("Bob Boulder", "warrior", "arms", "")
	m, _ = e.press(t, "bob", "", "going:"+post+":tank:"+chars[0]+":protection")
	if r = carol.roster(ev, nil); len(r.Signups) != 0 || !strings.Contains(m.Content, "None of your characters") {
		t.Fatalf("someone else's character: %s", m.text())
	}

	if err := e.db.W.Model(&store.User{}).Where("username = ?", "carol").Update("active", false).Error; err != nil {
		t.Fatal(err)
	}
	if m, _ = e.press(t, "carol", post, "role:tank"); !strings.Contains(m.Content, "turned off") {
		t.Fatalf("inactive: %s", m.text())
	}
	if m, _ = e.press(t, "bob", "123", "role:dps"); !strings.Contains(m.Content, "isn't on the calendar") {
		t.Fatalf("unknown post: %s", m.text())
	}

	// Nor does a run that was started, until it is unlocked.
	bob.mustJSON("PUT", "/api/events/"+ev.ID+"/started", map[string]any{"started": true}, 200, nil)
	e.posts(t, "the roster is locked", func(m []discordmock.Message) bool {
		return says(0, "Dungeon night](")(m) && says(0, `:D\u003e 🔒\n`)(m) && !says(0, "role:tank")(m) && !says(0, "roster is locked")(m)
	})
	if m, _ = e.press(t, "bob", post, "role:dps"); !strings.Contains(m.Content, "roster is locked") {
		t.Fatalf("started: %s", m.text())
	}
	bob.mustJSON("PUT", "/api/events/"+ev.ID+"/started", map[string]any{"started": false}, 200, nil)
	e.posts(t, "the roster is unlocked", says(0, "role:tank"))

	// A cancelled run shrinks to saying so, and comes back whole.
	bob.mustJSON("PUT", "/api/events/"+ev.ID+"/cancelled", map[string]any{"cancelled": true, "reason": "No *healers*"}, 200, nil)
	after := e.posts(t, "the run is cancelled", says(0, "was cancelled", "healers"))
	if m := parseMessage(t, after[0].Body); len(m.Components) != 0 || len(m.Embeds[0].Fields) != 0 || strings.Contains(m.text(), ":GroupFinder:") || strings.Contains(m.text(), "🕒") {
		t.Fatalf("cancelled post: %s", m.text())
	}
	if m, _ = e.press(t, "bob", post, "role:dps"); !strings.Contains(m.Content, "was cancelled") {
		t.Fatalf("cancelled: %s", m.text())
	}
	bob.mustJSON("PUT", "/api/events/"+ev.ID+"/cancelled", map[string]any{"cancelled": false}, 200, nil)
	e.posts(t, "the run is on again", says(0, "role:tank", ":GroupFinder:"))

	// A closed run takes no more sign-ups and shows no more role buttons.
	if err := e.db.W.Model(&store.Event{}).Where("id = ?", ev.ID).Updates(map[string]any{"start_at": time.Now().UTC().Add(-time.Hour).Truncate(time.Second), "end_at": time.Now().UTC().Add(time.Hour).Truncate(time.Second)}).Error; err != nil {
		t.Fatal(err)
	}
	bob.mustJSON("PUT", "/api/events/"+ev.ID+"/closed", map[string]any{"closed": true}, 200, nil)
	e.posts(t, "sign-ups are closed", func(m []discordmock.Message) bool {
		return says(0, `:D\u003e 🔒\n`)(m) && !says(0, "Sign-ups are closed")(m) && !says(0, "role:tank")(m)
	})
	if m, _ = e.press(t, "bob", post, "role:dps"); !strings.Contains(m.Content, "are closed") {
		t.Fatalf("closed: %s", m.text())
	}
	bob.mustJSON("PUT", "/api/events/"+ev.ID+"/closed", map[string]any{"closed": false}, 200, nil)
	e.posts(t, "sign-ups are open again", says(0, "role:tank"))
}

func TestDiscordInteractionsAreVerified(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{bot: true})
	keep := func(b []byte) []byte { return b }
	send := func(body string, tamper func([]byte) []byte) (int, string) {
		t.Helper()
		status, out, err := e.discord.Interact(context.Background(), []byte(body), tamper)
		if err != nil {
			t.Fatal(err)
		}
		return status, strings.TrimSpace(string(out))
	}
	if status, out := send(`{"type":1}`, keep); status != 200 || out != `{"type":1}` {
		t.Fatalf("ping: %d %s", status, out)
	}
	for name, tamper := range map[string]func([]byte) []byte{
		"wrong": func(b []byte) []byte { b[3] ^= 1; return b },
		"none":  func([]byte) []byte { return nil },
	} {
		if status, _ := send(`{"type":1}`, tamper); status != http.StatusUnauthorized {
			t.Fatalf("%s signature: %d", name, status)
		}
	}
	// The bot may be in other servers, whose members aren't the guild's.
	if _, out := send(`{"type":3,"guild_id":"1","member":{"user":{"id":"300000000000000001"}},"data":{"custom_id":"role:tank"},"message":{"id":"1"}}`, keep); !strings.Contains(out, "own Discord server") {
		t.Fatalf("another server: %s", out)
	}
}
