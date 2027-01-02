package domain

import (
	"context"
	"time"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
)

// Member is someone in the guild, as every other member sees them.
type Member struct {
	UserRef
	Username string `json:"username" doc:"Discord username"`
	Role     string `json:"role" enum:"viewer,writer,admin"`
}

// MemberDetail is a member with their characters.
type MemberDetail struct {
	Member
	JoinedAt   time.Time         `json:"joinedAt" doc:"First sign-in"`
	Characters []PublicCharacter `json:"characters" doc:"Main first, without the ones they hide"`
}

func memberOf(u *store.User) Member {
	return Member{UserRef: refOf(u), Username: u.Username, Role: u.Role}
}

// Admin logins aren't players, and nobody is listed once an officer has
// deactivated them.
const listedMembers = "active = ? AND password_hash = ''"

// Members lists everyone who signed in with Discord.
func (s *Service) Members(ctx context.Context, actor authz.Actor) ([]Member, error) {
	if !authz.CanView(actor) {
		return nil, forbidden("not allowed")
	}
	var users []store.User
	if err := s.DB.R.WithContext(ctx).Where(listedMembers, true).Order("display_name, id").Limit(5000).Find(&users).Error; err != nil {
		return nil, err
	}
	out := make([]Member, len(users))
	for i := range users {
		out[i] = memberOf(&users[i])
	}
	return out, nil
}

// Member is one of Members with their characters. Hidden ones are left out for
// everyone, officers and their owner included.
func (s *Service) Member(ctx context.Context, actor authz.Actor, id string) (*MemberDetail, error) {
	if !authz.CanView(actor) {
		return nil, forbidden("not allowed")
	}
	db := s.DB.R.WithContext(ctx)
	var u store.User
	if err := db.Where("id = ?", id).Where(listedMembers, true).Take(&u).Error; err != nil {
		if isNotFound(err) {
			return nil, notFound("member")
		}
		return nil, err
	}
	rows, err := ownCharacters(db, u.ID)
	if err != nil {
		return nil, err
	}
	out := &MemberDetail{Member: memberOf(&u), JoinedAt: u.CreatedAt, Characters: []PublicCharacter{}}
	for i := range rows {
		if !rows[i].Hidden {
			out.Characters = append(out.Characters, publicCharacter(&rows[i]))
		}
	}
	return out, nil
}
