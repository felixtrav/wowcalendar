// Package auth implements Discord sign-in with guild membership checks,
// admin logins, server-side sessions and CSRF protection.
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"github.com/felixtrav/wow-calendar/internal/store"
)

// Identity is what Discord tells us about a verified guild member.
type Identity struct {
	DiscordID string
	Username  string
	Name      string // guild nickname, else display name, else username
	AvatarURL string
	// Recheck marks a background check rather than a sign-in.
	Recheck bool
}

// Provisioner creates or refreshes the local user for an identity.
type Provisioner interface {
	Provision(ctx context.Context, id Identity) (*store.User, error)
	// MemberLeft ends the access of a user who is no longer in the guild.
	MemberLeft(ctx context.Context, userID string) error
}

// ErrLoginRefused is returned by a Provisioner when a guild member may not
// sign in because an admin deactivated them.
var ErrLoginRefused = errors.New("sign-in refused")

// Config configures the auth service.
type Config struct {
	AppURL *url.URL
	// DiscordURL replaces https://discord.com in development and tests.
	DiscordURL   string
	ClientID     string
	ClientSecret string
	// GuildID reads the guild whose members may sign in. Officers can change it
	// at any time; while it is empty nobody can sign in with Discord.
	GuildID func(context.Context) (string, error)
	// InviteURL is offered to people who aren't in the guild yet.
	InviteURL string
	// RecheckInterval is how old a membership check may get.
	RecheckInterval time.Duration
	Secret          []byte
	BattleNet       BattleNetConfig
	// Characters receives what members import from Battle.net.
	Characters CharacterImporter
	// HTTPClient is used for calls to Discord (tests inject one).
	HTTPClient *http.Client
	// ClientIP extracts the caller's address honoring TRUSTED_PROXIES.
	ClientIP func(*http.Request) string
}

// Service signs people in (members with Discord, admins optionally with a
// password) and provides the session/CSRF middleware.
type Service struct {
	cfg      Config
	Sessions *Sessions
	prov     Provisioner
	log      *slog.Logger
	discord  *discord
	// battlenet is nil when the character import isn't configured.
	battlenet *battleNet
	flow      *sealer
	tokens    *sealer
	imports   *sealer
	csrfKey   []byte
	secure    bool
	origin    string
}

const flowTTL = 10 * time.Minute

// New builds the service.
func New(cfg Config, sessions *Sessions, prov Provisioner, log *slog.Logger) (*Service, error) {
	if len(cfg.Secret) < 32 {
		return nil, errors.New("auth: secret must be at least 32 bytes")
	}
	flow, err := newSealer(cfg.Secret, "discord-flow")
	if err != nil {
		return nil, err
	}
	tokens, err := newSealer(cfg.Secret, "discord-token")
	if err != nil {
		return nil, err
	}
	imports, err := newSealer(cfg.Secret, "battlenet-flow")
	if err != nil {
		return nil, err
	}
	mac := hmac.New(sha256.New, cfg.Secret)
	mac.Write([]byte("wowcal:csrf"))
	if cfg.ClientIP == nil {
		cfg.ClientIP = func(r *http.Request) string { return r.RemoteAddr }
	}
	if cfg.RecheckInterval <= 0 {
		cfg.RecheckInterval = 15 * time.Minute
	}
	return &Service{
		cfg:       cfg,
		Sessions:  sessions,
		prov:      prov,
		log:       log,
		discord:   newDiscord(cfg),
		flow:      flow,
		tokens:    tokens,
		imports:   imports,
		battlenet: newBattleNet(cfg),
		csrfKey:   mac.Sum(nil),
		secure:    cfg.AppURL.Scheme == "https",
		origin:    cfg.AppURL.Scheme + "://" + cfg.AppURL.Host,
	}, nil
}

// Cookie names. The __Host- prefix (Secure, Path=/, no Domain) is used when
// the app is served over HTTPS.
func (s *Service) sessionCookie() string { return s.prefixed("wowcal_session") }
func (s *Service) csrfCookie() string    { return s.prefixed("wowcal_csrf") }

const flowCookie = "wowcal_login"

func (s *Service) prefixed(name string) string {
	if s.secure {
		return "__Host-" + name
	}
	return name
}

type flowState struct {
	State    string `json:"s"`
	Verifier string `json:"v"`
	Return   string `json:"r"`
}

// SafeReturn accepts only local absolute paths, so the post-login redirect
// can never leave the app (no scheme, no //host, no backslash tricks).
func SafeReturn(p string) string {
	if p == "" || len(p) > 2048 || p[0] != '/' || strings.HasPrefix(p, "//") || strings.ContainsAny(p, "\\\r\n\t") {
		return "/"
	}
	u, err := url.Parse(p)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil {
		return "/"
	}
	if strings.HasPrefix(u.Path, "/auth/") {
		return "/"
	}
	return p
}

// Login starts Discord's authorization code flow with PKCE.
func (s *Service) Login(w http.ResponseWriter, r *http.Request) {
	fs := flowState{
		State:    randomToken(24),
		Verifier: oauth2.GenerateVerifier(),
		Return:   SafeReturn(r.URL.Query().Get("return")),
	}
	v, err := seal(s.flow, fs, flowTTL)
	if err != nil {
		s.errorPage(w, http.StatusInternalServerError, problemPage{Msg: "Could not start sign-in."})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: flowCookie, Value: v, Path: "/auth/", MaxAge: int(flowTTL.Seconds()),
		HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode,
	})
	// prompt=none skips Discord's consent screen for people who already gave it.
	dest := s.discord.oauth.AuthCodeURL(fs.State, oauth2.S256ChallengeOption(fs.Verifier), oauth2.SetAuthURLParam("prompt", "none"))
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, dest, http.StatusFound)
}

// Callback finishes the flow: checks state, exchanges the code, asks Discord
// whether the user is in the guild, provisions them and creates a fresh
// session. Nobody outside the guild ever gets a session.
func (s *Service) Callback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	c, err := r.Cookie(flowCookie)
	if err != nil {
		s.errorPage(w, http.StatusBadRequest, problemPage{Msg: "Your sign-in attempt expired. Please start again."})
		return
	}
	// One-shot: always clear the flow cookie.
	http.SetCookie(w, &http.Cookie{Name: flowCookie, Value: "", Path: "/auth/", MaxAge: -1, HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode})
	fs, err := open[flowState](s.flow, c.Value)
	if err != nil {
		s.errorPage(w, http.StatusBadRequest, problemPage{Msg: "Your sign-in attempt expired. Please start again."})
		return
	}
	q := r.URL.Query()
	if !macEqual(q.Get("state"), fs.State) {
		s.errorPage(w, http.StatusBadRequest, problemPage{Msg: "Sign-in state did not match. Please start again."})
		return
	}
	if e := q.Get("error"); e != "" {
		s.log.InfoContext(r.Context(), "Discord returned an error", "error", e)
		s.errorPage(w, http.StatusForbidden, problemPage{Msg: "Discord sign-in was cancelled."})
		return
	}
	ctx, cancel := context.WithTimeout(context.WithValue(r.Context(), oauth2.HTTPClient, s.discord.http), 15*time.Second)
	defer cancel()
	tok, err := s.discord.oauth.Exchange(ctx, q.Get("code"), oauth2.VerifierOption(fs.Verifier))
	if err != nil {
		s.log.WarnContext(ctx, "Discord code exchange failed", "err", err)
		s.errorPage(w, http.StatusBadGateway, problemPage{Msg: "Could not complete sign-in with Discord."})
		return
	}
	ident, err := s.discord.identity(ctx, tok.AccessToken)
	switch {
	case errors.Is(err, ErrNoGuild):
		s.errorPage(w, http.StatusForbidden, problemPage{Title: "Discord sign-in isn't set up yet",
			Msg: "An officer has to enter the guild's Discord server ID in the calendar's settings first."})
		return
	case errors.Is(err, ErrNotMember):
		s.errorPage(w, http.StatusForbidden, problemPage{Title: "You're not in our Discord yet",
			Msg: "Signing up is for guild members. Join the guild's Discord server, then sign in again.", Invite: s.cfg.InviteURL})
		return
	case errors.Is(err, ErrNotVerified):
		s.errorPage(w, http.StatusForbidden, problemPage{Title: "Almost there",
			Msg: "Finish the Discord server's membership screening (accept its rules), then sign in again."})
		return
	case err != nil:
		s.log.WarnContext(ctx, "reading the Discord member failed", "err", err)
		s.errorPage(w, http.StatusBadGateway, problemPage{Msg: "Could not check your guild membership with Discord. Please try again in a moment."})
		return
	}
	user, err := s.prov.Provision(r.Context(), ident)
	if errors.Is(err, ErrLoginRefused) {
		s.errorPage(w, http.StatusForbidden, problemPage{Msg: "Your account on this calendar has been deactivated. Ask an officer for access."})
		return
	}
	if err != nil {
		s.log.ErrorContext(ctx, "provisioning user failed", "err", err)
		s.errorPage(w, http.StatusInternalServerError, problemPage{Msg: "Sign-in failed."})
		return
	}
	sealed, err := seal(s.tokens, sealedToken{Token: tok.AccessToken}, tokenTTL)
	if err != nil {
		s.log.ErrorContext(ctx, "sealing the token failed", "err", err)
		s.errorPage(w, http.StatusInternalServerError, problemPage{Msg: "Sign-in failed."})
		return
	}
	// Session rotation: drop any session the browser already had.
	if old, err := r.Cookie(s.sessionCookie()); err == nil && old.Value != "" {
		_ = s.Sessions.Revoke(r.Context(), HashToken(old.Value))
	}
	raw, sess, err := s.Sessions.Create(r.Context(), NewSession{
		UserID: user.ID, IP: s.cfg.ClientIP(r), UserAgent: r.UserAgent(), AccessTokenSealed: sealed, NotAfter: tok.Expiry,
	})
	if err != nil {
		s.log.ErrorContext(ctx, "creating session failed", "err", err)
		s.errorPage(w, http.StatusInternalServerError, problemPage{Msg: "Sign-in failed."})
		return
	}
	s.setSessionCookies(w, raw, sess)
	http.Redirect(w, r, fs.Return, http.StatusFound)
}

func (s *Service) setSessionCookies(w http.ResponseWriter, raw string, sess *store.Session) {
	http.SetCookie(w, &http.Cookie{
		Name: s.sessionCookie(), Value: raw, Path: "/", Expires: sess.ExpiresAt,
		HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name: s.csrfCookie(), Value: s.CSRFToken(sess.ID), Path: "/", Expires: sess.ExpiresAt,
		HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteStrictMode,
	})
}

func (s *Service) clearCookies(w http.ResponseWriter) {
	for _, n := range []string{s.sessionCookie(), s.csrfCookie()} {
		http.SetCookie(w, &http.Cookie{Name: n, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode})
	}
}

// Logout ends the session. It is a POST behind CSRF protection.
func (s *Service) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(s.sessionCookie()); err == nil && c.Value != "" {
		if err := s.Sessions.Revoke(r.Context(), HashToken(c.Value)); err != nil {
			s.log.ErrorContext(r.Context(), "revoking session failed", "err", err)
		}
	}
	s.clearCookies(w)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(struct{}{})
}

// CSRFToken derives the CSRF token bound to a session hash.
func (s *Service) CSRFToken(sessionHash string) string {
	m := hmac.New(sha256.New, s.csrfKey)
	m.Write([]byte(sessionHash))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// problemPage is the plain HTML page shown when signing in fails.
type problemPage struct {
	Title, Msg, Invite string
}

var errorTmpl = template.Must(template.New("e").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Title}}</title>
<style>body{font:16px/1.6 system-ui,sans-serif;margin:0;min-height:100vh;display:grid;place-items:center;color:#e8dcc0;background:#12100d}
main{max-width:30rem;margin:1.5rem;padding:2rem;background:#1d1914;border:1px solid #6b5426;border-radius:6px;box-shadow:inset 0 0 0 3px #12100d,inset 0 0 0 4px #4a3b1d}
h1{font:600 1.5rem/1.3 Georgia,serif;color:#f4c95d;margin:0 0 .75rem}a{color:#f4c95d}
.b{display:inline-block;margin:.5rem .75rem 0 0;padding:.5rem 1rem;border-radius:4px;background:#8a1f11;color:#ffe9a8;border:1px solid #c79a3b;text-decoration:none}</style></head>
<body><main><h1>{{.Title}}</h1><p>{{.Msg}}</p>
{{if .Invite}}<a class="b" href="{{.Invite}}" rel="noreferrer">Join the Discord</a>{{end}}
<a class="b" href="/auth/login">Sign in again</a><p><a href="/">Back to the calendar</a> · <a href="/admin/login">Admin sign-in</a></p></main></body></html>`))

func (s *Service) errorPage(w http.ResponseWriter, status int, p problemPage) {
	if p.Title == "" {
		p.Title = "Sign-in problem"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = errorTmpl.Execute(w, p)
}
