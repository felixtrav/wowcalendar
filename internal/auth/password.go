package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
	"gorm.io/gorm"

	"github.com/felixtrav/wow-calendar/internal/store"
)

// Admin logins are username and password accounts for running the calendar
// without Discord: to give the first members their roles, or while Discord is
// down. The first one is created on the sign-in page or with `wowcal admin`.

// adminSessionTTL is how long an admin login lasts at most, like Discord's tokens.
const adminSessionTTL = 7 * 24 * time.Hour

// Argon2id parameters, the first of OWASP's recommendations that fits small
// servers: 19 MiB and two passes.
const (
	argonTime    = 2
	argonMemory  = 19 * 1024
	argonThreads = 1
	argonKeyLen  = 32
	argonSaltLen = 16
)

// hashing bounds how many password checks run at once, so a flood of
// sign-ins can't take all memory.
var hashing = make(chan struct{}, 4)

func derive(password string, salt []byte, time, memory uint32, threads uint8, n uint32) []byte {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	return argon2.IDKey([]byte(password), salt, time, memory, threads, n)
}

// HashPassword returns a salted argon2id hash in the usual PHC format.
func HashPassword(password string) string {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		panic("crypto/rand failed: " + err.Error())
	}
	key := derive(password, salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	b64 := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime, argonThreads, b64(salt), b64(key))
}

// CheckPassword reports whether the password matches a hash from HashPassword.
func CheckPassword(hash, password string) bool {
	p := strings.Split(hash, "$")
	if len(p) != 6 || p[1] != "argon2id" {
		return false
	}
	var version int
	var memory, passes uint32
	var threads uint8
	if _, err := fmt.Sscanf(p[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false
	}
	if _, err := fmt.Sscanf(p[3], "m=%d,t=%d,p=%d", &memory, &passes, &threads); err != nil || passes < 1 || threads < 1 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(p[4])
	want, err2 := base64.RawStdEncoding.DecodeString(p[5])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	got := derive(password, salt, passes, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// noSuchUser is checked when the username is unknown, so that takes as long
// as a wrong password and doesn't reveal which usernames exist.
var noSuchUser = HashPassword(randomToken(16))

// errBadLogin covers every reason a password sign-in fails.
var errBadLogin = errors.New("wrong username or password")

func (s *Service) checkAdminLogin(ctx context.Context, username, password string) (*store.User, error) {
	var u store.User
	err := s.Sessions.DB.R.WithContext(ctx).
		Where("discord_id = ?", store.LocalID(strings.ToLower(strings.TrimSpace(username)))).Take(&u).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	hash := u.PasswordHash
	if hash == "" {
		hash = noSuchUser
	}
	if !CheckPassword(hash, password) || !u.Local() || !u.Active {
		return nil, errBadLogin
	}
	return &u, nil
}

// AdminLogin signs in with a username and password (JSON). It answers 401
// for every kind of mismatch.
func (s *Service) AdminLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	fail := func(status int, detail string) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": status, "title": http.StatusText(status), "detail": detail})
	}
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&in); err != nil {
		fail(http.StatusBadRequest, "send a username and password as JSON")
		return
	}
	user, err := s.checkAdminLogin(r.Context(), in.Username, in.Password)
	if errors.Is(err, errBadLogin) {
		// Not the username: people sometimes type their password there.
		s.log.WarnContext(r.Context(), "admin sign-in failed", "ip", s.cfg.ClientIP(r))
		fail(http.StatusUnauthorized, err.Error())
		return
	}
	if err != nil {
		s.log.ErrorContext(r.Context(), "admin sign-in failed", "err", err)
		fail(http.StatusInternalServerError, "sign-in failed")
		return
	}
	if old, err := r.Cookie(s.sessionCookie()); err == nil && old.Value != "" {
		_ = s.Sessions.Revoke(r.Context(), HashToken(old.Value))
	}
	now := s.Sessions.now()
	raw, sess, err := s.Sessions.Create(r.Context(), NewSession{
		UserID: user.ID, IP: s.cfg.ClientIP(r), UserAgent: r.UserAgent(), NotAfter: now.Add(adminSessionTTL),
	})
	if err != nil {
		s.log.ErrorContext(r.Context(), "creating session failed", "err", err)
		fail(http.StatusInternalServerError, "sign-in failed")
		return
	}
	if err := s.Sessions.DB.W.WithContext(r.Context()).Model(&store.User{}).Where("id = ?", user.ID).Update("last_login_at", now).Error; err != nil {
		s.log.WarnContext(r.Context(), "recording the sign-in failed", "err", err)
	}
	s.log.InfoContext(r.Context(), "admin signed in", "user", user.ID, "ip", s.cfg.ClientIP(r))
	s.setSessionCookies(w, raw, sess)
	w.WriteHeader(http.StatusNoContent)
}
