package auth

import (
	"context"
	"errors"
	"time"

	"github.com/felixtrav/wow-calendar/internal/store"
)

// recheckTick is how often the re-checker looks for sessions that are due.
const recheckTick = time.Minute

// tokenTTL only bounds the sealed blob; Discord enforces the token's own life.
const tokenTTL = 10 * 365 * 24 * time.Hour

type sealedToken struct {
	Token string `json:"t"`
}

// RunRechecks keeps asking Discord whether signed-in users are still guild
// members, so leaving (or being kicked) ends their access without waiting for
// the session to expire. It runs until ctx ends.
func (s *Service) RunRechecks(ctx context.Context) {
	t := time.NewTicker(recheckTick)
	defer t.Stop()
	for {
		if err := s.RecheckMembers(ctx); err != nil && ctx.Err() == nil {
			s.log.WarnContext(ctx, "guild membership re-check stopped early", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// RecheckMembers does one pass over the users whose last check is older than
// the configured interval. Admin logins have no token and no membership to
// check. If Discord is unreachable, people keep the access
// they have; it still ends when their token does (a week at most).
func (s *Service) RecheckMembers(ctx context.Context) error {
	now := s.Sessions.now()
	var due []store.Session
	if err := s.Sessions.DB.R.WithContext(ctx).
		Where("access_token_sealed <> '' AND member_checked_at <= ? AND expires_at > ? AND idle_expires_at > ?", now.Add(-s.cfg.RecheckInterval), now, now).
		Order("member_checked_at").Find(&due).Error; err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, sess := range due {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if seen[sess.UserID] {
			continue // the user's other sessions were settled together
		}
		done, err := s.recheck(ctx, sess)
		if err != nil {
			var rl rateLimited
			if errors.As(err, &rl) {
				return err // the next pass picks up where this one stopped
			}
			s.log.WarnContext(ctx, "guild membership re-check failed", "user", sess.UserID, "err", err)
		}
		seen[sess.UserID] = done
	}
	return nil
}

// recheck settles one session. done reports that the user's membership is now
// known, so their other sessions need no check of their own.
func (s *Service) recheck(ctx context.Context, sess store.Session) (done bool, err error) {
	tok, err := open[sealedToken](s.tokens, sess.AccessTokenSealed)
	if err != nil {
		// SESSION_SECRET changed: this session can never be verified again.
		return false, s.Sessions.Revoke(ctx, sess.ID)
	}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	id, err := s.discord.identity(cctx, tok.Token)
	switch {
	case errors.Is(err, ErrTokenRevoked):
		// Only this sign-in is void; the user may have another.
		return false, s.Sessions.Revoke(ctx, sess.ID)
	case errors.Is(err, ErrNotMember), errors.Is(err, ErrNotVerified):
		s.log.InfoContext(ctx, "user is no longer a guild member; ending their access", "user", sess.UserID)
		return true, s.prov.MemberLeft(ctx, sess.UserID)
	case err != nil:
		return false, err
	}
	id.Recheck = true
	if _, err := s.prov.Provision(ctx, id); err != nil {
		if errors.Is(err, ErrLoginRefused) { // lost the required role
			return true, s.prov.MemberLeft(ctx, sess.UserID)
		}
		return false, err
	}
	return true, s.Sessions.DB.W.WithContext(ctx).Model(&store.Session{}).Where("user_id = ?", sess.UserID).
		Update("member_checked_at", s.Sessions.now()).Error
}
