// Package discordmock imitates the parts of Discord that sign-in uses, for
// local development and tests. It is NOT for production: anyone who can reach
// it can sign in as any of its fixed users.
//
// Users (login_hint): alice, bob, carol and dave are in the guild, eve is not. Without login_hint, authorize
// shows a picker page.
package discordmock

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// GuildID is the mock guild; the app must be configured with the same one.
const GuildID = "100000000000000001"

// Member is a user as the mock guild knows them.
type Member struct {
	ID, Username, Name, Nick string
	InGuild                  bool
	Pending                  bool
}

var order = []string{"alice", "bob", "carol", "dave", "eve"}

func defaults() map[string]*Member {
	return map[string]*Member{
		"alice": {ID: "300000000000000001", Username: "alice", Name: "Alice", Nick: "Alice Officer", InGuild: true},
		"bob":   {ID: "300000000000000002", Username: "bob", Name: "Bob", Nick: "Bob Leader", InGuild: true},
		"carol": {ID: "300000000000000003", Username: "carol", Name: "Carol Member", InGuild: true},
		"dave":  {ID: "300000000000000004", Username: "dave", Name: "Dave", Nick: "Dave Leader", InGuild: true},
		"eve":   {ID: "300000000000000005", Username: "eve", Name: "Eve Outsider"},
	}
}

type grant struct {
	user, challenge, redirect string
	expires                   time.Time
}

// Server is the mock. Tests change members through Update.
type Server struct {
	clientID, secret string
	mux              *http.ServeMux

	mu      sync.Mutex
	members map[string]*Member
	codes   map[string]grant
	tokens  map[string]string
	down    bool
	bot     bot
}

// New returns a mock that accepts one OAuth2 client.
func New(clientID, secret string) *Server {
	s := &Server{clientID: clientID, secret: secret, members: defaults(), codes: map[string]grant{}, tokens: map[string]string{}, mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	s.mux.HandleFunc("GET /oauth2/authorize", s.authorize)
	s.mux.HandleFunc("POST /api/oauth2/token", s.token)
	s.mux.HandleFunc("GET /api/v10/users/@me", s.me)
	s.mux.HandleFunc("GET /api/v10/users/@me/guilds/{guild}/member", s.member)
	s.botRoutes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

// Update changes a user, for example to take them out of the guild.
func (s *Server) Update(user string, fn func(*Member)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(s.members[user])
}

// SetDown makes the API answer 503, as during a Discord outage.
func (s *Server) SetDown(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.down = v
}

// RevokeTokens forgets every issued token, as when users deauthorize the app.
func (s *Server) RevokeTokens() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens = map[string]string{}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// allowedRedirect accepts only loopback callbacks: this server must never
// hand codes to arbitrary hosts.
func allowedRedirect(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Path != "/auth/callback" {
		return false
	}
	h := u.Hostname()
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}

var picker = template.Must(template.New("p").Parse(`<!doctype html><meta charset="utf-8"><title>Mock Discord</title>
<body style="font:16px system-ui;max-width:28rem;margin:10vh auto"><h1>Mock Discord</h1>
<p>Development only. Choose a user:</p><ul>{{range .}}<li><a href="{{.URL}}">{{.Label}}</a></li>{{end}}</ul></body>`))

func (s *Server) label(name string) string {
	m := s.members[name]
	if !m.InGuild {
		return m.Name + " (not in the guild)"
	}
	return m.Name
}

func (s *Server) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("client_id") != s.clientID || q.Get("response_type") != "code" || !allowedRedirect(q.Get("redirect_uri")) {
		http.Error(w, "invalid client_id, response_type or redirect_uri", http.StatusBadRequest)
		return
	}
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
		http.Error(w, "PKCE (S256) is required", http.StatusBadRequest)
		return
	}
	if scopes := strings.Fields(q.Get("scope")); len(scopes) != 2 || scopes[0] != "identify" || scopes[1] != "guilds.members.read" {
		http.Error(w, "unexpected scopes", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	name := q.Get("login_hint")
	if _, ok := s.members[name]; !ok {
		type item struct{ URL, Label string }
		var items []item
		for _, n := range order {
			q.Set("login_hint", n)
			items = append(items, item{URL: "/oauth2/authorize?" + q.Encode(), Label: s.label(n)})
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = picker.Execute(w, items)
		return
	}
	code := random()
	s.codes[code] = grant{user: name, challenge: q.Get("code_challenge"), redirect: q.Get("redirect_uri"), expires: time.Now().Add(time.Minute)}
	dest, _ := url.Parse(q.Get("redirect_uri"))
	dest.RawQuery = url.Values{"code": {code}, "state": {q.Get("state")}}.Encode()
	http.Redirect(w, r, dest.String(), http.StatusFound)
}

func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_request"})
		return
	}
	id, secret, _ := r.BasicAuth()
	if id != s.clientID || subtle.ConstantTimeCompare([]byte(secret), []byte(s.secret)) != 1 {
		writeJSON(w, 401, map[string]string{"error": "invalid_client"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	code := r.PostForm.Get("code")
	g, found := s.codes[code]
	delete(s.codes, code)
	sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
	if !found || time.Now().After(g.expires) || r.PostForm.Get("redirect_uri") != g.redirect ||
		base64.RawURLEncoding.EncodeToString(sum[:]) != g.challenge {
		writeJSON(w, 400, map[string]string{"error": "invalid_grant"})
		return
	}
	access := random()
	s.tokens[access] = g.user
	writeJSON(w, 200, map[string]any{"access_token": access, "token_type": "Bearer", "expires_in": 604800, "refresh_token": random(), "scope": "identify guilds.members.read"})
}

// caller resolves the bearer token, or answers the request itself.
func (s *Server) caller(w http.ResponseWriter, r *http.Request) *Member {
	if s.down {
		writeJSON(w, 503, map[string]any{"message": "Service Unavailable", "code": 0})
		return nil
	}
	if !strings.HasPrefix(r.UserAgent(), "DiscordBot (") {
		writeJSON(w, 403, map[string]any{"message": "invalid user agent", "code": 40333})
		return nil
	}
	name, ok := s.tokens[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")]
	if !ok {
		writeJSON(w, 401, map[string]any{"message": "401: Unauthorized", "code": 0})
		return nil
	}
	return s.members[name]
}

func userJSON(m *Member) map[string]any {
	return map[string]any{"id": m.ID, "username": m.Username, "global_name": m.Name, "avatar": nil}
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") == "Bot "+BotToken {
		writeJSON(w, 200, map[string]any{"id": botID, "username": "wowcal", "bot": true})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if m := s.caller(w, r); m != nil {
		writeJSON(w, 200, userJSON(m))
	}
}

func (s *Server) member(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.caller(w, r)
	if m == nil {
		return
	}
	if !m.InGuild || r.PathValue("guild") != GuildID {
		writeJSON(w, 404, map[string]any{"message": "Unknown Guild", "code": 10004})
		return
	}
	var nick any
	if m.Nick != "" {
		nick = m.Nick
	}
	writeJSON(w, 200, map[string]any{"user": userJSON(m), "nick": nick, "avatar": nil, "pending": m.Pending})
}

func random() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
