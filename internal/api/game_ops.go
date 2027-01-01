package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/felixtrav/wow-calendar/internal/auth"
	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/domain"
)

func (s *Server) registerCharacters() {
	d := s.Domain
	tags := []string{"characters"}
	type charactersBody struct {
		Characters []domain.CharacterDTO `json:"characters"`
		CanImport  bool                  `json:"canImport" doc:"Whether /auth/battlenet can import characters"`
	}
	list := func(c []domain.CharacterDTO, err error) (*body[charactersBody], error) {
		return ok(charactersBody{Characters: c, CanImport: s.Auth.ImportsCharacters()}), err
	}
	register(s, huma.Operation{OperationID: "listCharacters", Method: http.MethodGet, Path: "/api/me/characters", Tags: tags, Summary: "Your characters, main first"},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*body[charactersBody], error) {
			return list(d.Characters(ctx, a))
		}))
	register(s, huma.Operation{OperationID: "addCharacter", Method: http.MethodPost, Path: "/api/me/characters", Tags: tags, Summary: "Add a character by hand"},
		withActor(func(ctx context.Context, a authz.Actor, in *body[domain.CharacterInput]) (*body[charactersBody], error) {
			return list(d.AddCharacter(ctx, a, in.Body))
		}))
	type patchIn struct {
		ID   string `path:"id" maxLength:"36"`
		Body domain.CharacterPatch
	}
	register(s, huma.Operation{OperationID: "updateCharacter", Method: http.MethodPatch, Path: "/api/me/characters/{id}", Tags: tags, Summary: "Change the specs or what it has access to, or make it your main"},
		withActor(func(ctx context.Context, a authz.Actor, in *patchIn) (*body[charactersBody], error) {
			return list(d.UpdateCharacter(ctx, a, in.ID, in.Body))
		}))
	register(s, huma.Operation{OperationID: "deleteCharacter", Method: http.MethodDelete, Path: "/api/me/characters/{id}", Tags: tags, Summary: "Remove a character"},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*body[charactersBody], error) {
			return list(d.DeleteCharacter(ctx, a, in.ID))
		}))
}

func (s *Server) registerMembers() {
	d := s.Domain
	tags := []string{"members"}
	type membersBody struct {
		Members []domain.Member `json:"members"`
	}
	register(s, huma.Operation{OperationID: "listMembers", Method: http.MethodGet, Path: "/api/members", Tags: tags, Summary: "Everyone who signed in with Discord"},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*body[membersBody], error) {
			m, err := d.Members(ctx, a)
			return ok(membersBody{Members: m}), err
		}))
	register(s, huma.Operation{OperationID: "getMember", Method: http.MethodGet, Path: "/api/members/{id}", Tags: tags, Summary: "A member with the characters they don't hide"},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*body[domain.MemberDetail], error) {
			m, err := d.Member(ctx, a, in.ID)
			if err != nil {
				return nil, err
			}
			return ok(*m), nil
		}))
}

func (s *Server) registerLockouts() {
	d := s.Domain
	type guildRunsBody struct {
		Runs []domain.GuildRun `json:"runs"`
	}
	register(s, huma.Operation{OperationID: "listGuildRuns", Method: http.MethodGet, Path: "/api/guild-runs", Tags: []string{"events"}, Summary: "The guild's default weekly runs that have nights ahead"},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*body[guildRunsBody], error) {
			runs, err := d.GuildRuns(ctx, a)
			return ok(guildRunsBody{Runs: runs}), err
		}))
	tags := []string{"lockouts"}
	type lockoutsIn struct {
		At time.Time `query:"at" doc:"Any instant of the lockout, RFC 3339; now when omitted"`
	}
	register(s, huma.Operation{OperationID: "getLockouts", Method: http.MethodGet, Path: "/api/lockouts", Tags: tags, Summary: "Raids of one lockout, and which characters are saved to them"},
		withActor(func(ctx context.Context, a authz.Actor, in *lockoutsIn) (*body[domain.Lockouts], error) {
			l, err := d.Lockouts(ctx, a, in.At)
			if err != nil {
				return nil, err
			}
			return ok(*l), nil
		}))
	type defeatedIn struct {
		ID         string `path:"id" maxLength:"36"`
		Occurrence string `query:"occurrence" maxLength:"40" doc:"Original start of the occurrence, RFC 3339. Required when the run repeats."`
		Body       struct {
			Bosses []string `json:"bosses" maxItems:"50"`
		}
	}
	register(s, huma.Operation{OperationID: "setDefeated", Method: http.MethodPut, Path: "/api/events/{id}/defeated", Tags: tags, Summary: "Record the bosses a run defeated (raid leader or admin)"},
		withActor(func(ctx context.Context, a authz.Actor, in *defeatedIn) (*body[domain.RosterDTO], error) {
			occ, err := parseOccurrence(in.Occurrence)
			if err != nil {
				return nil, err
			}
			r, err := d.SetDefeated(ctx, a, in.ID, occ, in.Body.Bosses)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
	type closedIn struct {
		ID         string `path:"id" maxLength:"36"`
		Occurrence string `query:"occurrence" maxLength:"40" doc:"Original start of the occurrence, RFC 3339. Required when the run repeats."`
		Body       struct {
			Closed bool `json:"closed"`
		}
	}
	register(s, huma.Operation{OperationID: "setClosed", Method: http.MethodPut, Path: "/api/events/{id}/closed", Tags: tags, Summary: "Close a run that has started, or reopen it (raid leader or admin)"},
		withActor(func(ctx context.Context, a authz.Actor, in *closedIn) (*body[domain.RosterDTO], error) {
			occ, err := parseOccurrence(in.Occurrence)
			if err != nil {
				return nil, err
			}
			r, err := d.SetClosed(ctx, a, in.ID, occ, in.Body.Closed)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
	type compIn struct {
		ID         string `path:"id" maxLength:"36"`
		Occurrence string `query:"occurrence" maxLength:"40" doc:"Original start of the occurrence, RFC 3339. Required when the run repeats."`
		Body       struct {
			Slots []string `json:"slots" maxItems:"40" nullable:"false" doc:"Sign-up IDs, five per group; empty for a free slot"`
		}
	}
	register(s, huma.Operation{OperationID: "setComp", Method: http.MethodPut, Path: "/api/events/{id}/comp", Tags: tags, Summary: "Plan who goes in which raid group; without anyone, the plan is removed (raid leader or admin)"},
		withActor(func(ctx context.Context, a authz.Actor, in *compIn) (*body[domain.RosterDTO], error) {
			occ, err := parseOccurrence(in.Occurrence)
			if err != nil {
				return nil, err
			}
			r, err := d.SetComp(ctx, a, in.ID, occ, in.Body.Slots)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
	type startedIn struct {
		ID         string `path:"id" maxLength:"36"`
		Occurrence string `query:"occurrence" maxLength:"40" doc:"Original start of the occurrence, RFC 3339. Required when the run repeats."`
		Body       struct {
			Started bool `json:"started"`
		}
	}
	register(s, huma.Operation{OperationID: "setStarted", Method: http.MethodPut, Path: "/api/events/{id}/started", Tags: tags, Summary: "Start a run, which locks its roster for members, or unlock it (raid leader or admin)"},
		withActor(func(ctx context.Context, a authz.Actor, in *startedIn) (*body[domain.RosterDTO], error) {
			occ, err := parseOccurrence(in.Occurrence)
			if err != nil {
				return nil, err
			}
			r, err := d.SetStarted(ctx, a, in.ID, occ, in.Body.Started)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
	type cancelledIn struct {
		ID         string `path:"id" maxLength:"36"`
		Occurrence string `query:"occurrence" maxLength:"40" doc:"Original start of the occurrence, RFC 3339. Required when the run repeats."`
		Body       struct {
			Cancelled bool   `json:"cancelled"`
			Reason    string `json:"reason,omitempty" maxLength:"200" doc:"Shown to members and on Discord"`
		}
	}
	register(s, huma.Operation{OperationID: "setCancelled", Method: http.MethodPut, Path: "/api/events/{id}/cancelled", Tags: tags, Summary: "Cancel a run without deleting it, or restore it (raid leader or admin)"},
		withActor(func(ctx context.Context, a authz.Actor, in *cancelledIn) (*body[domain.RosterDTO], error) {
			occ, err := parseOccurrence(in.Occurrence)
			if err != nil {
				return nil, err
			}
			r, err := d.SetCancelled(ctx, a, in.ID, occ, in.Body.Cancelled, in.Body.Reason)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
}

func (s *Server) registerAdminLogins() {
	d := s.Domain
	tags := []string{"users"}
	register(s, huma.Operation{OperationID: "createAdminLogin", Method: http.MethodPost, Path: "/api/admin-logins", Tags: tags, Summary: "Add an admin login, which doesn't need Discord", DefaultStatus: http.StatusCreated},
		withActor(func(ctx context.Context, a authz.Actor, in *body[domain.AdminLoginInput]) (*body[domain.AdminUser], error) {
			u, err := d.CreateAdminLogin(ctx, a, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*u), nil
		}))
	type passwordIn struct {
		ID   string `path:"id" maxLength:"36"`
		Body domain.PasswordInput
	}
	register(s, huma.Operation{OperationID: "setPassword", Method: http.MethodPut, Path: "/api/admin-logins/{id}/password", Tags: tags, Summary: "Change an admin login's password and end its other sessions", DefaultStatus: http.StatusNoContent},
		withActor(func(ctx context.Context, a authz.Actor, in *passwordIn) (*empty, error) {
			return &empty{}, d.SetPassword(ctx, a, in.ID, auth.FromContext(ctx).Session.ID, in.Body)
		}))
}
