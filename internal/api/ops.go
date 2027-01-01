package api

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/felixtrav/wow-calendar/internal/auth"
	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/discordbot"
	"github.com/felixtrav/wow-calendar/internal/domain"
	"github.com/felixtrav/wow-calendar/internal/realtime"
)

// register adds an operation with WoW Calendar defaults (body cap, error mapping).
func register[I, O any](s *Server, op huma.Operation, h func(context.Context, *I) (*O, error)) {
	if op.MaxBodyBytes == 0 {
		op.MaxBodyBytes = maxJSONBody
	}
	if op.Security == nil {
		op.Security = []map[string][]string{{"session": {}}}
	}
	huma.Register(s.api, op, func(ctx context.Context, in *I) (*O, error) {
		out, err := h(ctx, in)
		if err != nil {
			return nil, toProblem(ctx, s.Log, err)
		}
		return out, nil
	})
}

// withActor wraps a handler that needs a signed-in actor.
func withActor[I, O any](h func(context.Context, authz.Actor, *I) (*O, error)) func(context.Context, *I) (*O, error) {
	return func(ctx context.Context, in *I) (*O, error) {
		a, err := actorFrom(ctx)
		if err != nil {
			return nil, err
		}
		return h(ctx, a, in)
	}
}

// Shared I/O shapes.
type (
	guildDaysBody struct {
		GuildDays []domain.GuildDayDTO `json:"guildDays"`
	}
	idPath struct {
		ID string `path:"id" maxLength:"36"`
	}
	body[T any] struct {
		Body T
	}
	empty struct{}
)

func ok[T any](v T) *body[T] { return &body[T]{Body: v} }

// MeBody is GET /api/me.
type MeBody struct {
	User struct {
		domain.UserRef
		Username string `json:"username"`
		Role     string `json:"role" enum:"viewer,writer,admin"`
		Local    bool   `json:"local" doc:"Signed in with an admin login instead of Discord"`
	} `json:"user"`
	Preferences domain.Preferences `json:"preferences"`
	CSRFToken   string             `json:"csrfToken"`
	Permissions struct {
		CreateEvent      bool `json:"createEvent"`
		AttachToComments bool `json:"attachToComments"`
		Admin            bool `json:"admin"`
		SignUp           bool `json:"signUp" doc:"Join runs and keep characters"`
	} `json:"permissions"`
	Instance domain.PublicSettings `json:"instance"`
}

type eventsQuery struct {
	From  time.Time `query:"from" required:"true" doc:"Range start (inclusive), RFC 3339"`
	To    time.Time `query:"to" required:"true" doc:"Range end (exclusive), RFC 3339"`
	Tag   []string  `query:"tag,explode" maxItems:"50"`
	Type  []string  `query:"type,explode" maxItems:"50" doc:"Run types"`
	Owner []string  `query:"owner,explode" maxItems:"50"`
	Q     string    `query:"q" maxLength:"200"`
}

type ScopeParams struct {
	ID         string `path:"id" maxLength:"36"`
	IfMatch    string `header:"If-Match" maxLength:"40" doc:"Event version, e.g. 4 or \"4\""`
	Scope      string `query:"scope" enum:"this,following,all" doc:"For recurring events"`
	Occurrence string `query:"occurrence" maxLength:"40" doc:"Original start (RECURRENCE-ID) of the occurrence, RFC 3339"`
}

func (p *ScopeParams) version() (*int64, error) {
	v := strings.TrimSpace(p.IfMatch)
	if v == "" {
		return nil, nil
	}
	v = strings.Trim(strings.TrimPrefix(v, "W/"), `"`)
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 1 {
		return nil, newProblem(http.StatusBadRequest, "If-Match must be the event version")
	}
	return &n, nil
}

func (p *ScopeParams) occurrence() (*time.Time, error) { return parseOccurrence(p.Occurrence) }

func parseOccurrence(v string) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil, newProblem(http.StatusUnprocessableEntity, "occurrence must be an RFC 3339 instant")
	}
	return &t, nil
}

type patchEventIn struct {
	ScopeParams
	Body domain.EventInput
}

type eventsBody struct {
	Events []domain.EventDTO `json:"events"`
}

func (s *Server) registerOperations() {
	s.api.OpenAPI().Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"session": {Type: "apiKey", In: "cookie", Name: "wowcal_session", Description: "Session cookie (prefixed __Host- over HTTPS)."},
	}
	s.registerMe()
	s.registerEvents()
	s.registerCollaboration()
	s.registerAdmin()
	s.registerCatalog()
	s.registerSignups()
	s.registerCharacters()
	s.registerMembers()
	s.registerLockouts()
	s.registerAdminLogins()
	s.registerPublic()
}

func (s *Server) registerMe() {
	d := s.Domain
	register(s, huma.Operation{OperationID: "getMe", Method: http.MethodGet, Path: "/api/me", Tags: []string{"me"}, Summary: "Current user, preferences and CSRF token"},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*body[MeBody], error) {
			u, prefs, err := d.Me(ctx, a)
			if err != nil {
				return nil, err
			}
			inst, err := d.Public(ctx)
			if err != nil {
				return nil, err
			}
			var b MeBody
			b.User.UserRef = domain.UserRef{ID: u.ID, Name: u.DisplayName, AvatarURL: u.AvatarURL}
			if b.User.Name == "" {
				b.User.Name = u.Username
			}
			b.User.Username, b.User.Role, b.User.Local = u.Username, u.Role, u.Local()
			b.Preferences = prefs
			b.CSRFToken = auth.FromContext(ctx).CSRF
			b.Permissions.CreateEvent = authz.CanCreateEvent(a)
			b.Permissions.AttachToComments = authz.CanAttachFilesToComments(a)
			b.Permissions.Admin = authz.CanAdminister(a)
			b.Permissions.SignUp = authz.CanHaveCharacters(a)
			b.Instance = inst
			return ok(b), nil
		}))
	register(s, huma.Operation{OperationID: "putPreferences", Method: http.MethodPut, Path: "/api/me/preferences", Tags: []string{"me"}, Summary: "Update preferences"},
		withActor(func(ctx context.Context, a authz.Actor, in *body[domain.Preferences]) (*body[domain.Preferences], error) {
			p, err := d.SavePreferences(ctx, a, in.Body)
			return ok(p), err
		}))
}

func (s *Server) registerEvents() {
	d := s.Domain
	tags := []string{"events"}
	register(s, huma.Operation{OperationID: "listEvents", Method: http.MethodGet, Path: "/api/events", Tags: tags, Summary: "Occurrences in a range, recurrences expanded"},
		withActor(func(ctx context.Context, a authz.Actor, in *eventsQuery) (*body[eventsBody], error) {
			evs, err := d.ListEvents(ctx, a, domain.ListQuery{From: in.From, To: in.To, Tags: in.Tag, Types: in.Type, Owners: in.Owner, Q: in.Q})
			return ok(eventsBody{Events: evs}), err
		}))
	register(s, huma.Operation{OperationID: "getEvent", Method: http.MethodGet, Path: "/api/events/{id}", Tags: tags, Summary: "One event with overrides and attachments"},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*body[domain.EventDetail], error) {
			e, err := d.GetEvent(ctx, a, in.ID)
			if err != nil {
				return nil, err
			}
			return ok(*e), nil
		}))
	register(s, huma.Operation{OperationID: "createEvent", Method: http.MethodPost, Path: "/api/events", Tags: tags, Summary: "Create an event", DefaultStatus: http.StatusCreated},
		withActor(func(ctx context.Context, a authz.Actor, in *body[domain.EventInput]) (*body[domain.EventDTO], error) {
			e, err := d.CreateEvent(ctx, a, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*e), nil
		}))
	register(s, huma.Operation{OperationID: "updateEvent", Method: http.MethodPatch, Path: "/api/events/{id}", Tags: tags, Summary: "Update an event (requires If-Match)"},
		withActor(func(ctx context.Context, a authz.Actor, in *patchEventIn) (*body[domain.EventDTO], error) {
			v, err := in.version()
			if err != nil {
				return nil, err
			}
			occ, err := in.occurrence()
			if err != nil {
				return nil, err
			}
			e, err := d.UpdateEvent(ctx, a, in.ID, v, in.Scope, occ, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*e), nil
		}))
	register(s, huma.Operation{OperationID: "deleteEvent", Method: http.MethodDelete, Path: "/api/events/{id}", Tags: tags, Summary: "Soft-delete an event or occurrences", DefaultStatus: http.StatusNoContent},
		withActor(func(ctx context.Context, a authz.Actor, in *ScopeParams) (*empty, error) {
			v, err := in.version()
			if err != nil {
				return nil, err
			}
			occ, err := in.occurrence()
			if err != nil {
				return nil, err
			}
			return &empty{}, d.DeleteEvent(ctx, a, in.ID, v, in.Scope, occ)
		}))
	register(s, huma.Operation{OperationID: "restoreEvent", Method: http.MethodPost, Path: "/api/events/{id}/restore", Tags: tags, Summary: "Restore from trash"},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*body[domain.EventDTO], error) {
			e, err := d.RestoreEvent(ctx, a, in.ID)
			if err != nil {
				return nil, err
			}
			return ok(*e), nil
		}))
	register(s, huma.Operation{OperationID: "watchEvent", Method: http.MethodPut, Path: "/api/events/{id}/watch", Tags: tags, Summary: "Get inbox items when the event changes", DefaultStatus: http.StatusNoContent},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*empty, error) {
			return &empty{}, d.Watch(ctx, a, in.ID)
		}))
	register(s, huma.Operation{OperationID: "unwatchEvent", Method: http.MethodDelete, Path: "/api/events/{id}/watch", Tags: tags, Summary: "Stop getting inbox items for the event", DefaultStatus: http.StatusNoContent},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*empty, error) {
			return &empty{}, d.Unwatch(ctx, a, in.ID)
		}))
	register(s, huma.Operation{OperationID: "listTrash", Method: http.MethodGet, Path: "/api/trash", Tags: tags, Summary: "Deleted events (admins)"},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*body[eventsBody], error) {
			evs, err := d.Trash(ctx, a)
			return ok(eventsBody{Events: evs}), err
		}))
	type attachmentTrashBody struct {
		Attachments []domain.TrashedAttachment `json:"attachments"`
	}
	register(s, huma.Operation{OperationID: "listAttachmentTrash", Method: http.MethodGet, Path: "/api/trash/attachments", Tags: []string{"attachments"}, Summary: "Removed attachments that can still be restored (admins)"},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*body[attachmentTrashBody], error) {
			list, err := d.AttachmentTrash(ctx, a)
			return ok(attachmentTrashBody{Attachments: list}), err
		}))
	type historyBody struct {
		Items []domain.ActivityDTO `json:"items"`
	}
	register(s, huma.Operation{OperationID: "eventHistory", Method: http.MethodGet, Path: "/api/events/{id}/history", Tags: tags, Summary: "Activity for one event"},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*body[historyBody], error) {
			items, err := d.EventHistory(ctx, a, in.ID)
			return ok(historyBody{Items: items}), err
		}))
}

func (s *Server) registerCollaboration() {
	d := s.Domain
	type commentsBody struct {
		Comments []domain.CommentDTO `json:"comments"`
	}
	type commentIn struct {
		ID   string `path:"id" maxLength:"36"`
		Body domain.CommentInput
	}
	ct := []string{"comments"}
	register(s, huma.Operation{OperationID: "listComments", Method: http.MethodGet, Path: "/api/events/{id}/comments", Tags: ct, Summary: "Comments on an event"},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*body[commentsBody], error) {
			cs, err := d.ListComments(ctx, a, in.ID)
			return ok(commentsBody{Comments: cs}), err
		}))
	register(s, huma.Operation{OperationID: "createComment", Method: http.MethodPost, Path: "/api/events/{id}/comments", Tags: ct, Summary: "Add a comment or reply", DefaultStatus: http.StatusCreated},
		withActor(func(ctx context.Context, a authz.Actor, in *commentIn) (*body[domain.CommentDTO], error) {
			c, err := d.CreateComment(ctx, a, in.ID, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*c), nil
		}))
	register(s, huma.Operation{OperationID: "updateComment", Method: http.MethodPatch, Path: "/api/comments/{id}", Tags: ct, Summary: "Edit own comment"},
		withActor(func(ctx context.Context, a authz.Actor, in *commentIn) (*body[domain.CommentDTO], error) {
			c, err := d.UpdateComment(ctx, a, in.ID, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*c), nil
		}))
	register(s, huma.Operation{OperationID: "deleteComment", Method: http.MethodDelete, Path: "/api/comments/{id}", Tags: ct, Summary: "Delete a comment", DefaultStatus: http.StatusNoContent},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*empty, error) {
			return &empty{}, d.DeleteComment(ctx, a, in.ID)
		}))

	at := []string{"attachments"}
	register(s, huma.Operation{OperationID: "deleteAttachment", Method: http.MethodDelete, Path: "/api/attachments/{id}", Tags: at, Summary: "Remove an attachment", DefaultStatus: http.StatusNoContent},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*empty, error) {
			return &empty{}, d.DeleteAttachment(ctx, a, in.ID)
		}))
	register(s, huma.Operation{OperationID: "restoreAttachment", Method: http.MethodPost, Path: "/api/attachments/{id}/restore", Tags: at, Summary: "Restore a removed attachment (admins)"},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*body[domain.AttachmentDTO], error) {
			att, err := d.RestoreAttachment(ctx, a, in.ID)
			if err != nil {
				return nil, err
			}
			return ok(*att), nil
		}))

	it := []string{"inbox"}
	type inboxIn struct {
		Unread bool   `query:"unread"`
		Before string `query:"before" maxLength:"36"`
		Limit  int    `query:"limit" minimum:"1" maximum:"200" default:"50"`
	}
	type inboxBody struct {
		Items  []domain.NotificationDTO `json:"items"`
		Unread int64                    `json:"unread"`
	}
	register(s, huma.Operation{OperationID: "listInbox", Method: http.MethodGet, Path: "/api/inbox", Tags: it, Summary: "Inbox items, newest first"},
		withActor(func(ctx context.Context, a authz.Actor, in *inboxIn) (*body[inboxBody], error) {
			items, unread, err := d.Inbox(ctx, a, in.Unread, in.Before, in.Limit)
			return ok(inboxBody{Items: items, Unread: unread}), err
		}))
	type readIn struct {
		Body struct {
			IDs []string `json:"ids,omitempty" maxItems:"500"`
			All bool     `json:"all,omitempty"`
		}
	}
	type unreadBody struct {
		Unread int64 `json:"unread"`
	}
	register(s, huma.Operation{OperationID: "markInboxRead", Method: http.MethodPost, Path: "/api/inbox/read", Tags: it, Summary: "Mark items read"},
		withActor(func(ctx context.Context, a authz.Actor, in *readIn) (*body[unreadBody], error) {
			n, err := d.MarkRead(ctx, a, in.Body.IDs, in.Body.All)
			return ok(unreadBody{Unread: n}), err
		}))

	type presenceIn struct {
		Body struct {
			EventID string `json:"eventId" maxLength:"36"`
			State   string `json:"state" enum:"viewing,editing,left"`
		}
	}
	register(s, huma.Operation{OperationID: "presence", Method: http.MethodPost, Path: "/api/presence", Tags: []string{"realtime"}, Summary: "Viewing/editing heartbeat", DefaultStatus: http.StatusNoContent, MaxBodyBytes: 1024},
		withActor(func(ctx context.Context, a authz.Actor, in *presenceIn) (*empty, error) {
			if !authz.CanView(a) {
				return nil, newProblem(http.StatusForbidden, "not allowed")
			}
			if in.Body.State != realtime.PresenceLeft && !d.EventExists(ctx, in.Body.EventID) {
				return nil, newProblem(http.StatusNotFound, "event not found")
			}
			u := auth.FromContext(ctx).User
			name := u.DisplayName
			if name == "" {
				name = u.Username
			}
			s.Presence.Update(in.Body.EventID, realtime.Viewer{ID: u.ID, Name: name, AvatarURL: u.AvatarURL, State: in.Body.State})
			return &empty{}, nil
		}))
}

func (s *Server) registerAdmin() {
	d := s.Domain
	tt := []string{"tags"}
	type tagsBody struct {
		Tags []domain.TagDTO `json:"tags"`
	}
	type tagIn struct {
		ID   string `path:"id" maxLength:"36"`
		Body domain.TagInput
	}
	register(s, huma.Operation{OperationID: "listTags", Method: http.MethodGet, Path: "/api/tags", Tags: tt, Summary: "All tags"},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*body[tagsBody], error) {
			t, err := d.ListTags(ctx, a)
			return ok(tagsBody{Tags: t}), err
		}))
	register(s, huma.Operation{OperationID: "createTag", Method: http.MethodPost, Path: "/api/tags", Tags: tt, Summary: "Create a tag", DefaultStatus: http.StatusCreated},
		withActor(func(ctx context.Context, a authz.Actor, in *body[domain.TagInput]) (*body[domain.TagDTO], error) {
			t, err := d.CreateTag(ctx, a, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*t), nil
		}))
	register(s, huma.Operation{OperationID: "updateTag", Method: http.MethodPatch, Path: "/api/tags/{id}", Tags: tt, Summary: "Rename or recolor"},
		withActor(func(ctx context.Context, a authz.Actor, in *tagIn) (*body[domain.TagDTO], error) {
			t, err := d.UpdateTag(ctx, a, in.ID, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*t), nil
		}))
	register(s, huma.Operation{OperationID: "deleteTag", Method: http.MethodDelete, Path: "/api/tags/{id}", Tags: tt, Summary: "Delete a tag", DefaultStatus: http.StatusNoContent},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*empty, error) {
			return &empty{}, d.DeleteTag(ctx, a, in.ID)
		}))
	type reorderIn struct {
		Body struct {
			IDs []string `json:"ids" maxItems:"200"`
		}
	}
	register(s, huma.Operation{OperationID: "reorderTags", Method: http.MethodPost, Path: "/api/tags/reorder", Tags: tt, Summary: "Set tag order"},
		withActor(func(ctx context.Context, a authz.Actor, in *reorderIn) (*body[tagsBody], error) {
			t, err := d.ReorderTags(ctx, a, in.Body.IDs)
			return ok(tagsBody{Tags: t}), err
		}))

	gt := []string{"guild days"}
	type guildDayIn struct {
		ID   string `path:"id" maxLength:"36"`
		Body domain.GuildDayInput
	}
	register(s, huma.Operation{OperationID: "createGuildDay", Method: http.MethodPost, Path: "/api/guild-days", Tags: gt, Summary: "Mark days on the calendar", DefaultStatus: http.StatusCreated},
		withActor(func(ctx context.Context, a authz.Actor, in *body[domain.GuildDayInput]) (*body[domain.GuildDayDTO], error) {
			day, err := d.CreateGuildDay(ctx, a, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*day), nil
		}))
	register(s, huma.Operation{OperationID: "updateGuildDay", Method: http.MethodPut, Path: "/api/guild-days/{id}", Tags: gt, Summary: "Replace a guild day"},
		withActor(func(ctx context.Context, a authz.Actor, in *guildDayIn) (*body[domain.GuildDayDTO], error) {
			day, err := d.UpdateGuildDay(ctx, a, in.ID, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*day), nil
		}))
	register(s, huma.Operation{OperationID: "deleteGuildDay", Method: http.MethodDelete, Path: "/api/guild-days/{id}", Tags: gt, Summary: "Delete a guild day", DefaultStatus: http.StatusNoContent},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*empty, error) {
			return &empty{}, d.DeleteGuildDay(ctx, a, in.ID)
		}))

	ut := []string{"users"}
	type directoryBody struct {
		Users []domain.UserRef `json:"users"`
	}
	register(s, huma.Operation{OperationID: "userDirectory", Method: http.MethodGet, Path: "/api/users/directory", Tags: ut, Summary: "Active users (for mentions and filters)"},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*body[directoryBody], error) {
			u, err := d.Directory(ctx, a)
			return ok(directoryBody{Users: u}), err
		}))
	type usersBody struct {
		Users []domain.AdminUser `json:"users"`
	}
	register(s, huma.Operation{OperationID: "listUsers", Method: http.MethodGet, Path: "/api/users", Tags: ut, Summary: "All users (admins)"},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*body[usersBody], error) {
			u, err := d.ListUsers(ctx, a)
			return ok(usersBody{Users: u}), err
		}))
	type userPatchIn struct {
		ID   string `path:"id" maxLength:"36"`
		Body domain.UserPatch
	}
	register(s, huma.Operation{OperationID: "updateUser", Method: http.MethodPatch, Path: "/api/users/{id}", Tags: ut, Summary: "Change role, role source or active"},
		withActor(func(ctx context.Context, a authz.Actor, in *userPatchIn) (*body[domain.AdminUser], error) {
			u, err := d.UpdateUser(ctx, a, in.ID, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*u), nil
		}))
	type eraseIn struct {
		ID         string `path:"id" maxLength:"36"`
		TransferTo string `query:"transferTo" maxLength:"36" doc:"Required when the user owns live events: who receives them"`
	}
	register(s, huma.Operation{OperationID: "eraseUser", Method: http.MethodDelete, Path: "/api/users/{id}", Tags: ut, Summary: "Erase a user's personal data (admins)"},
		withActor(func(ctx context.Context, a authz.Actor, in *eraseIn) (*body[domain.EraseResult], error) {
			r, err := d.EraseUser(ctx, a, in.ID, in.TransferTo)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
	type sessionsBody struct {
		Sessions []domain.SessionInfo `json:"sessions"`
	}
	register(s, huma.Operation{OperationID: "listSessions", Method: http.MethodGet, Path: "/api/users/{id}/sessions", Tags: ut, Summary: "A user's sessions"},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*body[sessionsBody], error) {
			list, err := d.ListSessions(ctx, a, in.ID, auth.FromContext(ctx).Session.ID)
			return ok(sessionsBody{Sessions: list}), err
		}))
	type revokeIn struct {
		ID        string `path:"id" maxLength:"36"`
		SessionID string `query:"id" maxLength:"16"`
	}
	register(s, huma.Operation{OperationID: "revokeSessions", Method: http.MethodDelete, Path: "/api/users/{id}/sessions", Tags: ut, Summary: "Revoke one or all sessions", DefaultStatus: http.StatusNoContent},
		withActor(func(ctx context.Context, a authz.Actor, in *revokeIn) (*empty, error) {
			return &empty{}, d.RevokeSessions(ctx, a, in.ID, in.SessionID)
		}))
	type transferIn struct {
		ID   string `path:"id" maxLength:"36"`
		Body struct {
			ToUserID string `json:"toUserId" maxLength:"36"`
		}
	}
	type movedBody struct {
		Moved int64 `json:"moved"`
	}
	register(s, huma.Operation{OperationID: "transferOwnership", Method: http.MethodPost, Path: "/api/users/{id}/transfer", Tags: ut, Summary: "Move all of a user's events to another user"},
		withActor(func(ctx context.Context, a authz.Actor, in *transferIn) (*body[movedBody], error) {
			n, err := d.TransferOwnership(ctx, a, in.ID, in.Body.ToUserID)
			return ok(movedBody{Moved: n}), err
		}))

	type activityIn struct {
		Actor       string `query:"actor" maxLength:"36"`
		Action      string `query:"action" maxLength:"64"`
		SubjectType string `query:"subjectType" maxLength:"32"`
		EventID     string `query:"eventId" maxLength:"36"`
		Before      string `query:"before" maxLength:"36"`
		Limit       int    `query:"limit" minimum:"1" maximum:"200" default:"50"`
	}
	type activityBody struct {
		Items []domain.ActivityDTO `json:"items"`
	}
	register(s, huma.Operation{OperationID: "listActivity", Method: http.MethodGet, Path: "/api/activity", Tags: []string{"activity"}, Summary: "Audit log (own activity unless admin)"},
		withActor(func(ctx context.Context, a authz.Actor, in *activityIn) (*body[activityBody], error) {
			items, err := d.ListActivity(ctx, a, domain.ActivityFilter{ActorID: in.Actor, Action: in.Action, SubjectType: in.SubjectType, EventID: in.EventID, Before: in.Before, Limit: in.Limit})
			return ok(activityBody{Items: items}), err
		}))

	sett := []string{"settings"}
	register(s, huma.Operation{OperationID: "getSettings", Method: http.MethodGet, Path: "/api/settings", Tags: sett, Summary: "Instance settings (admins)"},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*body[domain.Settings], error) {
			st, err := d.GetSettings(ctx, a)
			if err != nil {
				return nil, err
			}
			return ok(*st), nil
		}))
	register(s, huma.Operation{OperationID: "putSettings", Method: http.MethodPut, Path: "/api/settings", Tags: sett, Summary: "Update instance settings"},
		withActor(func(ctx context.Context, a authz.Actor, in *body[domain.Settings]) (*body[domain.Settings], error) {
			st, err := d.UpdateSettings(ctx, a, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*st), nil
		}))
	register(s, huma.Operation{OperationID: "getDiscordBot", Method: http.MethodGet, Path: "/api/discord/channels", Tags: sett, Summary: "Channels the Discord bot can post runs in (raid leaders); admins also get what keeps it from working"},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*body[discordbot.Status], error) {
			if !authz.CanCreateEvent(a) {
				return nil, newProblem(http.StatusForbidden, "raid leaders only")
			}
			if s.Bot == nil {
				return nil, newProblem(http.StatusNotFound, "there is no Discord bot")
			}
			return ok(s.Bot.Status(ctx, authz.CanAdminister(a))), nil
		}))
	register(s, huma.Operation{OperationID: "deleteLogo", Method: http.MethodDelete, Path: "/api/settings/logo", Tags: sett, Summary: "Remove the logo", DefaultStatus: http.StatusNoContent},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*empty, error) {
			return &empty{}, d.RemoveLogo(ctx, a)
		}))

	tht := []string{"themes"}
	type themesIn struct {
		All bool `query:"all"`
	}
	type themesBody struct {
		Themes []domain.Theme `json:"themes"`
	}
	register(s, huma.Operation{OperationID: "listThemes", Method: http.MethodGet, Path: "/api/themes", Tags: tht, Summary: "Enabled themes (all installed for admins with all=true)"},
		withActor(func(ctx context.Context, a authz.Actor, in *themesIn) (*body[themesBody], error) {
			t, err := d.ListThemes(ctx, a, in.All)
			return ok(themesBody{Themes: t}), err
		}))
	register(s, huma.Operation{OperationID: "installTheme", Method: http.MethodPost, Path: "/api/themes", Tags: tht, Summary: "Upload a theme", DefaultStatus: http.StatusCreated, MaxBodyBytes: 64 << 10},
		withActor(func(ctx context.Context, a authz.Actor, in *body[domain.Theme]) (*body[domain.Theme], error) {
			t, err := d.InstallTheme(ctx, a, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*t), nil
		}))
	type themeIDIn struct {
		ID string `path:"id" maxLength:"64"`
	}
	register(s, huma.Operation{OperationID: "removeTheme", Method: http.MethodDelete, Path: "/api/themes/{id}", Tags: tht, Summary: "Remove an uploaded theme", DefaultStatus: http.StatusNoContent},
		withActor(func(ctx context.Context, a authz.Actor, in *themeIDIn) (*empty, error) {
			return &empty{}, d.RemoveTheme(ctx, a, in.ID)
		}))
}

func (s *Server) registerCatalog() {
	d := s.Domain
	ct := []string{"catalog requests"}
	type requestsBody struct {
		Requests []domain.CatalogRequestDTO `json:"requests"`
	}
	type listIn struct {
		Status string `query:"status" enum:"open,all" default:"open"`
	}
	register(s, huma.Operation{OperationID: "listCatalogRequests", Method: http.MethodGet, Path: "/api/catalog-requests", Tags: ct, Summary: "Tag requests (admins see everyone's, others their own)"},
		withActor(func(ctx context.Context, a authz.Actor, in *listIn) (*body[requestsBody], error) {
			list, err := d.ListCatalogRequests(ctx, a, in.Status == "all")
			return ok(requestsBody{Requests: list}), err
		}))
	type countBody struct {
		Open int64 `json:"open"`
	}
	register(s, huma.Operation{OperationID: "countCatalogRequests", Method: http.MethodGet, Path: "/api/catalog-requests/count", Tags: ct, Summary: "Open requests waiting for review (admins)"},
		withActor(func(ctx context.Context, a authz.Actor, _ *empty) (*body[countBody], error) {
			n, err := d.CountOpenCatalogRequests(ctx, a)
			return ok(countBody{Open: n}), err
		}))
	register(s, huma.Operation{OperationID: "createCatalogRequest", Method: http.MethodPost, Path: "/api/catalog-requests", Tags: ct, Summary: "Ask for a new tag (non-admins)", DefaultStatus: http.StatusCreated},
		withActor(func(ctx context.Context, a authz.Actor, in *body[domain.CatalogRequestInput]) (*body[domain.CatalogRequestDTO], error) {
			r, err := d.CreateCatalogRequest(ctx, a, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
	type approveIn struct {
		ID   string `path:"id" maxLength:"36"`
		Body domain.CatalogApproveInput
	}
	register(s, huma.Operation{OperationID: "approveCatalogRequest", Method: http.MethodPost, Path: "/api/catalog-requests/{id}/approve", Tags: ct, Summary: "Create the requested tag (admins)"},
		withActor(func(ctx context.Context, a authz.Actor, in *approveIn) (*body[domain.CatalogRequestDTO], error) {
			r, err := d.ApproveCatalogRequest(ctx, a, in.ID, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
	type rejectIn struct {
		ID   string `path:"id" maxLength:"36"`
		Body struct {
			Note string `json:"note,omitempty" maxLength:"2000"`
		}
	}
	register(s, huma.Operation{OperationID: "rejectCatalogRequest", Method: http.MethodPost, Path: "/api/catalog-requests/{id}/reject", Tags: ct, Summary: "Reject with an optional note (admins)"},
		withActor(func(ctx context.Context, a authz.Actor, in *rejectIn) (*body[domain.CatalogRequestDTO], error) {
			r, err := d.RejectCatalogRequest(ctx, a, in.ID, in.Body.Note)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
	register(s, huma.Operation{OperationID: "withdrawCatalogRequest", Method: http.MethodPost, Path: "/api/catalog-requests/{id}/withdraw", Tags: ct, Summary: "Retract your own open request"},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*body[domain.CatalogRequestDTO], error) {
			r, err := d.WithdrawCatalogRequest(ctx, a, in.ID)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
}

func (s *Server) registerSignups() {
	d := s.Domain
	tags := []string{"sign-ups"}
	// Exported because huma only fills embedded structs it can set.
	type SlotIn struct {
		ID         string `path:"id" maxLength:"36"`
		Occurrence string `query:"occurrence" maxLength:"40" doc:"Original start of the occurrence, RFC 3339. Required when the run repeats."`
	}
	type signupIn struct {
		SlotIn
		Body domain.SignupInput
	}
	register(s, huma.Operation{OperationID: "getRoster", Method: http.MethodGet, Path: "/api/events/{id}/signups", Tags: tags, Summary: "Who signed up (members only)"},
		withActor(func(ctx context.Context, a authz.Actor, in *SlotIn) (*body[domain.RosterDTO], error) {
			occ, err := parseOccurrence(in.Occurrence)
			if err != nil {
				return nil, err
			}
			r, err := d.Roster(ctx, a, in.ID, occ)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
	register(s, huma.Operation{OperationID: "signUp", Method: http.MethodPut, Path: "/api/events/{id}/signups/me", Tags: tags, Summary: "Sign up, or change your own sign-up"},
		withActor(func(ctx context.Context, a authz.Actor, in *signupIn) (*body[domain.RosterDTO], error) {
			occ, err := parseOccurrence(in.Occurrence)
			if err != nil {
				return nil, err
			}
			r, err := d.SignUp(ctx, a, in.ID, occ, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
	register(s, huma.Operation{OperationID: "withdrawSignup", Method: http.MethodDelete, Path: "/api/events/{id}/signups/me", Tags: tags, Summary: "Withdraw your own sign-up"},
		withActor(func(ctx context.Context, a authz.Actor, in *SlotIn) (*body[domain.RosterDTO], error) {
			occ, err := parseOccurrence(in.Occurrence)
			if err != nil {
				return nil, err
			}
			r, err := d.Withdraw(ctx, a, in.ID, occ)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
	type manageIn struct {
		ID   string `path:"id" maxLength:"36"`
		Body domain.SignupPatch
	}
	register(s, huma.Operation{OperationID: "updateSignup", Method: http.MethodPatch, Path: "/api/signups/{id}", Tags: tags, Summary: "Change someone's role or status (raid leader or admin)"},
		withActor(func(ctx context.Context, a authz.Actor, in *manageIn) (*body[domain.RosterDTO], error) {
			r, err := d.UpdateSignup(ctx, a, in.ID, in.Body)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
	register(s, huma.Operation{OperationID: "removeSignup", Method: http.MethodDelete, Path: "/api/signups/{id}", Tags: tags, Summary: "Take someone off the roster (raid leader or admin)"},
		withActor(func(ctx context.Context, a authz.Actor, in *idPath) (*body[domain.RosterDTO], error) {
			r, err := d.RemoveSignup(ctx, a, in.ID)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		}))
}

// registerPublic adds the only operations that work without signing in. They
// return the narrow types in domain/public.go and nothing else.
func (s *Server) registerPublic() {
	d := s.Domain
	tags := []string{"public"}
	anyone := []map[string][]string{}
	register(s, huma.Operation{OperationID: "publicInfo", Method: http.MethodGet, Path: "/api/public/info", Tags: tags, Security: anyone, Summary: "Calendar name, server time, game catalog and themes"},
		func(ctx context.Context, _ *empty) (*body[domain.PublicInfo], error) {
			i, err := d.PublicInfo(ctx)
			if err != nil {
				return nil, err
			}
			return ok(*i), nil
		})
	type runsIn struct {
		From time.Time `query:"from" required:"true" doc:"Range start (inclusive), RFC 3339"`
		To   time.Time `query:"to" required:"true" doc:"Range end (exclusive), RFC 3339"`
		Type []string  `query:"type,explode" maxItems:"10" doc:"Run types"`
	}
	type runsBody struct {
		Runs []domain.PublicRun `json:"runs"`
	}
	register(s, huma.Operation{OperationID: "publicRuns", Method: http.MethodGet, Path: "/api/public/runs", Tags: tags, Security: anyone, Summary: "Planned runs in a range: what and when, never who"},
		func(ctx context.Context, in *runsIn) (*body[runsBody], error) {
			runs, err := d.PublicRuns(ctx, in.From, in.To, in.Type)
			return ok(runsBody{Runs: runs}), err
		})
	register(s, huma.Operation{OperationID: "publicGuildDays", Method: http.MethodGet, Path: "/api/public/guild-days", Tags: tags, Security: anyone, Summary: "All guild days"},
		func(ctx context.Context, _ *empty) (*body[guildDaysBody], error) {
			days, err := d.GuildDays(ctx)
			return ok(guildDaysBody{GuildDays: days}), err
		})
	register(s, huma.Operation{OperationID: "publicRun", Method: http.MethodGet, Path: "/api/public/runs/{id}", Tags: tags, Security: anyone, Summary: "One planned run"},
		func(ctx context.Context, in *idPath) (*body[domain.PublicRun], error) {
			r, err := d.PublicRun(ctx, in.ID)
			if err != nil {
				return nil, err
			}
			return ok(*r), nil
		})
}
