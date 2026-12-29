package domain

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/felixtrav/wow-calendar/internal/auth"
	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
)

// Admin logins are users with a password instead of a Discord account. They
// are always officers and can run the calendar, but not sign up for runs:
// that needs proof of being in the guild's Discord.

var adminUsername = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{1,31}$`)

// Password length limits. The upper one only bounds the work of hashing.
const (
	minPassword = 12
	maxPassword = 200
)

func checkPassword(field, username, password string) error {
	n := utf8.RuneCountInString(password)
	switch {
	case n < minPassword:
		return invalidField(field, "use at least %d characters", minPassword)
	case n > maxPassword:
		return invalidField(field, "use at most %d characters", maxPassword)
	case strings.Contains(strings.ToLower(password), username):
		return invalidField(field, "the password must not contain the username")
	}
	return nil
}

func normalizeUsername(v string) (string, error) {
	v = strings.ToLower(strings.TrimSpace(v))
	if !adminUsername.MatchString(v) {
		return "", invalidField("username", "use 2–32 letters, digits, dots, dashes or underscores")
	}
	return v, nil
}

// AdminLoginInput creates an admin login.
type AdminLoginInput struct {
	Username string `json:"username" maxLength:"32"`
	Password string `json:"password" maxLength:"800" minLength:"1"`
}

func (t *Tx) createAdminLogin(id, username, hash string) (*store.User, error) {
	u := &store.User{ID: id, DiscordID: store.LocalID(username), Username: username, DisplayName: username,
		Role: string(authz.Admin), RoleSource: store.RoleSourceManual, GroupsJSON: "[]", PasswordHash: hash, Active: true,
		CreatedAt: t.now, UpdatedAt: t.now}
	if err := t.db.Create(u).Error; err != nil {
		return nil, err
	}
	return u, t.record("user.admin_created", "user", u.ID, nil, nil, adminView(u, 0))
}

// CreateAdminLogin lets an admin add another admin login.
func (s *Service) CreateAdminLogin(ctx context.Context, actor authz.Actor, in AdminLoginInput) (*AdminUser, error) {
	if !authz.CanAdminister(actor) {
		return nil, forbidden("admins only")
	}
	name, err := normalizeUsername(in.Username)
	if err != nil {
		return nil, err
	}
	if err := checkPassword("password", name, in.Password); err != nil {
		return nil, err
	}
	hash := auth.HashPassword(in.Password)
	var out AdminUser
	err = s.write(ctx, actor, func(tx *Tx) error {
		var n int64
		if err := tx.db.Model(&store.User{}).Where("discord_id = ?", store.LocalID(name)).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return invalidField("username", "this username is taken")
		}
		u, err := tx.createAdminLogin(store.NewID(), name, hash)
		if err != nil {
			return err
		}
		out = adminView(u, 0)
		return nil
	})
	return &out, err
}

// firstAdminID is fixed, so that the database refuses a second first admin
// even when two servers share it.
const firstAdminID = "00000000-0000-7000-8000-000000000001"

func needsAdmin(db *gorm.DB) (bool, error) {
	var n int64
	err := db.Model(&store.User{}).Where("role = ? OR id = ?", string(authz.Admin), firstAdminID).Count(&n).Error
	return n == 0, err
}

// NeedsAdmin reports whether nobody has ever been an admin here, neither
// a Discord member nor an admin login. Until then anyone can create one.
func (s *Service) NeedsAdmin(ctx context.Context) (bool, error) {
	return needsAdmin(s.DB.R.WithContext(ctx))
}

// CreateFirstAdmin creates an admin login for whoever sets up the calendar.
// It needs no sign-in, so it only works while NeedsAdmin.
func (s *Service) CreateFirstAdmin(ctx context.Context, in AdminLoginInput) error {
	closed := conflict("this calendar already has an admin; sign in instead", nil)
	if open, err := s.NeedsAdmin(ctx); err != nil {
		return err
	} else if !open {
		return closed // before spending time on the password
	}
	name, err := normalizeUsername(in.Username)
	if err != nil {
		return err
	}
	if err := checkPassword("password", name, in.Password); err != nil {
		return err
	}
	hash := auth.HashPassword(in.Password)
	return s.write(ctx, authz.Actor{}, func(tx *Tx) error {
		if open, err := needsAdmin(tx.db); err != nil {
			return err
		} else if !open {
			return closed
		}
		_, err := tx.createAdminLogin(firstAdminID, name, hash)
		return err
	})
}

// PasswordInput sets an admin login's password. Current is required when
// changing your own.
type PasswordInput struct {
	Current  string `json:"current,omitempty" maxLength:"800"`
	Password string `json:"password" maxLength:"800" minLength:"1"`
}

// SetPassword changes the password of an admin login and ends its other
// sessions; keepSession is the caller's own.
func (s *Service) SetPassword(ctx context.Context, actor authz.Actor, id, keepSession string, in PasswordInput) error {
	if !authz.CanChangePassword(actor) {
		return forbidden("admins only")
	}
	u, err := take[store.User](s.DB.R.WithContext(ctx), id, "user")
	if err != nil {
		return err
	}
	if !u.Local() {
		return invalid("this member signs in with Discord and has no password")
	}
	if actor.ID == id && !auth.CheckPassword(u.PasswordHash, in.Current) {
		return invalidField("current", "that is not your current password")
	}
	if err := checkPassword("password", u.Username, in.Password); err != nil {
		return err
	}
	if actor.ID != id {
		keepSession = ""
	}
	return s.savePassword(ctx, actor, id, auth.HashPassword(in.Password), keepSession)
}

func (s *Service) savePassword(ctx context.Context, actor authz.Actor, id, hash, keepSession string) error {
	err := s.write(ctx, actor, func(tx *Tx) error {
		if err := tx.db.Model(&store.User{}).Where("id = ?", id).Updates(map[string]any{"password_hash": hash, "updated_at": tx.now}).Error; err != nil {
			return err
		}
		return tx.record("user.password_changed", "user", id, nil, nil, nil)
	})
	if err != nil {
		return err
	}
	return s.Sessions.RevokeUser(ctx, id, keepSession)
}

// EnsureAdminLogin is `wowcal admin`: it creates the login, or gives an
// existing one a new password and reactivates it, so whoever can run commands
// on the server can always get back in.
func (s *Service) EnsureAdminLogin(ctx context.Context, username, password string) (created bool, err error) {
	name, err := normalizeUsername(username)
	if err != nil {
		return false, err
	}
	if err := checkPassword("password", name, password); err != nil {
		return false, err
	}
	hash := auth.HashPassword(password)
	var u store.User
	err = s.DB.W.WithContext(ctx).Where("discord_id = ?", store.LocalID(name)).Take(&u).Error
	if isNotFound(err) {
		return true, s.write(ctx, authz.Actor{}, func(tx *Tx) error {
			_, err := tx.createAdminLogin(store.NewID(), name, hash)
			return err
		})
	}
	if err != nil {
		return false, err
	}
	if !u.Active {
		if err := s.DB.W.WithContext(ctx).Model(&store.User{}).Where("id = ?", u.ID).Update("active", true).Error; err != nil {
			return false, err
		}
	}
	return false, s.savePassword(ctx, authz.Actor{}, u.ID, hash, "")
}
