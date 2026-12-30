// Package battlenetmock imitates the parts of Battle.net the character import
// uses, for local development and tests. It approves every request at once.
package battlenetmock

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
)

// Character is one character of the mock account.
type Character struct {
	ID                           int64
	Name, Surname, Race, Faction string
	ClassID, Level               int
}

// Server is the mock.
type Server struct {
	clientID, secret string
	mux              *http.ServeMux

	mu         sync.Mutex
	account    int64
	characters []Character
	codes      map[string]string // code to redirect URI
	tokens     map[string]bool
	namespace  string // of the last profile request
}

// New returns a mock that accepts one OAuth2 client.
func New(clientID, secret string) *Server {
	s := &Server{clientID: clientID, secret: secret, mux: http.NewServeMux(), codes: map[string]string{}, tokens: map[string]bool{}, account: 1,
		characters: []Character{
			{101, "Elowen", "Dawnsong", "Night Elf", "ALLIANCE", 11, 60},
			{102, "Borin", "Emberforge", "Dwarf", "ALLIANCE", 1, 47},
			{103, "Tamsin", "Vale", "Human", "ALLIANCE", 5, 12},
		}}
	s.mux.HandleFunc("GET /authorize", s.authorize)
	s.mux.HandleFunc("POST /token", s.token)
	s.mux.HandleFunc("GET /profile/user/wow", s.profile)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

// SetAccount changes which Battle.net account approves requests.
func (s *Server) SetAccount(id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.account = id
}

// SetCharacters replaces the account's characters.
func (s *Server) SetCharacters(list ...Character) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.characters = list
}

// Namespace is the one the last profile request asked for.
func (s *Server) Namespace() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.namespace
}

func (s *Server) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	u, err := url.Parse(q.Get("redirect_uri"))
	if err != nil || (u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1") || u.Path != "/auth/battlenet/callback" ||
		q.Get("client_id") != s.clientID || q.Get("scope") != "wow.profile" {
		http.Error(w, "invalid client_id, scope or redirect_uri", http.StatusBadRequest)
		return
	}
	code := rand.Text()
	s.mu.Lock()
	s.codes[code] = q.Get("redirect_uri")
	s.mu.Unlock()
	u.RawQuery = url.Values{"code": {code}, "state": {q.Get("state")}}.Encode()
	http.Redirect(w, r, u.String(), http.StatusFound)
}

func answer(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	id, secret, _ := r.BasicAuth()
	if id != s.clientID || secret != s.secret {
		answer(w, 401, map[string]string{"error": "invalid_client"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	code := r.PostFormValue("code")
	redirect, ok := s.codes[code]
	delete(s.codes, code)
	if !ok || redirect != r.PostFormValue("redirect_uri") {
		answer(w, 400, map[string]string{"error": "invalid_grant"})
		return
	}
	t := rand.Text()
	s.tokens[t] = true
	answer(w, 200, map[string]any{"access_token": t, "token_type": "bearer", "expires_in": 86399, "scope": "wow.profile"})
}

func (s *Server) profile(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	const bearer = "Bearer "
	auth := r.Header.Get("Authorization")
	if len(auth) <= len(bearer) || !s.tokens[auth[len(bearer):]] {
		answer(w, 401, map[string]any{"code": 401})
		return
	}
	s.namespace = r.URL.Query().Get("namespace")
	if !slices.Contains([]string{"us", "eu", "kr", "tw"}, strings.TrimPrefix(s.namespace, "profile-forever-")) {
		answer(w, 403, map[string]any{"code": 403})
		return
	}
	chars := []map[string]any{}
	for _, c := range s.characters {
		chars = append(chars, map[string]any{
			"id": c.ID, "name": c.Name, "surname": c.Surname, "level": c.Level,
			"playable_class": map[string]any{"id": c.ClassID}, "playable_race": map[string]any{"id": 1, "name": c.Race},
			"faction": map[string]string{"type": c.Faction},
		})
	}
	answer(w, 200, map[string]any{"id": s.account, "wow_accounts": []any{map[string]any{"id": 1, "characters": chars}}})
}
