// Package authz holds every WoW Calendar permission rule as a pure function.
//
// Handlers must call these functions for every request; the UI only mirrors
// the Permissions objects computed here. Nothing in this package touches the
// database or the network, so the rules can be tested exhaustively.
package authz

// Role is a user's single application role.
type Role string

// The names are kept from the wire format; the UI calls them Member, Raid
// Leader and Officer.
const (
	Viewer Role = "viewer"
	Writer Role = "writer"
	Admin  Role = "admin"
)

// Valid reports whether r is a known role.
func (r Role) Valid() bool { return r == Viewer || r == Writer || r == Admin }

// Rank orders roles so the highest matching group wins during role mapping.
func (r Role) Rank() int {
	switch r {
	case Admin:
		return 3
	case Writer:
		return 2
	case Viewer:
		return 1
	}
	return 0
}

// Actor is the authenticated user making a request.
type Actor struct {
	ID     string
	Role   Role
	Active bool
	// Local marks an admin login. It ranks above officers, but says nothing
	// about guild membership, so it can't join runs.
	Local bool
}

func (a Actor) ok() bool    { return a.ID != "" && a.Active && a.Role.Valid() }
func (a Actor) admin() bool { return a.ok() && a.Role == Admin }
func (a Actor) writer() bool {
	return a.ok() && (a.Role == Writer || a.Role == Admin)
}

// Event is the subset of an event the rules need.
type Event struct {
	OwnerID string
	Deleted bool
}

// Comment is the subset of a comment the rules need.
type Comment struct {
	AuthorID string
	Deleted  bool
}

// Attachment is the subset of an attachment the rules need.
type Attachment struct {
	UploaderID string
	// EventOwnerID is the owner of the event the attachment belongs to.
	EventOwnerID string
	// Pending is true while a virus scan has not yet cleared the file.
	Pending bool
	// Infected files are never served to anyone.
	Infected bool
	Deleted  bool
}

func owns(a Actor, ownerID string) bool { return ownerID != "" && a.ID == ownerID }

// CanView: every active signed-in user can view everything about a run.
// Visitors get domain.PublicRun instead, which needs no permission.
func CanView(a Actor) bool { return a.ok() }

// CanCreateEvent: writers and admins.
func CanCreateEvent(a Actor) bool { return a.writer() }

// CanEditEvent: the raid leader who owns the run, or an admin.
func CanEditEvent(a Actor, e Event) bool {
	return a.writer() && !e.Deleted && (a.admin() || owns(a, e.OwnerID))
}

// CanViewSignups: every active member. Visitors who aren't signed in never
// see rosters, not even how full a run is.
func CanViewSignups(a Actor) bool { return a.ok() }

// CanSignUp: every active guild member, on any non-deleted run.
func CanSignUp(a Actor, e Event) bool { return CanHaveCharacters(a) && !e.Deleted }

// CanHaveCharacters: guild members, so everyone who came through Discord.
func CanHaveCharacters(a Actor) bool { return a.ok() && !a.Local }

// CanMarkKills: record which bosses a run defeated.
func CanMarkKills(a Actor, e Event) bool { return CanEditEvent(a, e) }

// CanManageSignups: change or remove other people's sign-ups.
func CanManageSignups(a Actor, e Event) bool { return CanEditEvent(a, e) }

// CanDeleteEvent: owner (writer+) or admin.
func CanDeleteEvent(a Actor, e Event) bool { return CanEditEvent(a, e) }

// CanRestoreEvent: admins restore from trash. Owners additionally get the
// short "Undo" window, which the caller enforces with UndoWindow.
func CanRestoreEvent(a Actor, e Event, withinUndoWindow bool) bool {
	if !e.Deleted || !a.ok() {
		return false
	}
	if a.admin() {
		return true
	}
	return withinUndoWindow && a.writer() && owns(a, e.OwnerID)
}

// CanTransferOwnership: give a run another raid leader. Admins only.
func CanTransferOwnership(a Actor) bool { return a.admin() }

// CanManageEventAttachments: add/remove attachments on an event. Writers on
// their own events, admins on any.
func CanManageEventAttachments(a Actor, e Event) bool { return CanEditEvent(a, e) }

// CatalogRequest is the subset of a tag request the rules need.
type CatalogRequest struct {
	AuthorID string
	Open     bool
}

// CanRequestCatalogItem: non-admins ask for new tags; admins create them
// directly.
func CanRequestCatalogItem(a Actor) bool { return a.ok() && !a.admin() }

// CanReviewCatalogRequest: admins decide open requests.
func CanReviewCatalogRequest(a Actor, r CatalogRequest) bool { return r.Open && a.admin() }

// CanWithdrawCatalogRequest: only the author, only while open.
func CanWithdrawCatalogRequest(a Actor, r CatalogRequest) bool {
	return r.Open && a.ok() && owns(a, r.AuthorID)
}

// CanComment: every active user, on any non-deleted event.
func CanComment(a Actor, e Event) bool { return a.ok() && !e.Deleted }

// CanEditComment: the author only (admins may delete but not rewrite).
func CanEditComment(a Actor, c Comment) bool {
	return a.ok() && !c.Deleted && owns(a, c.AuthorID)
}

// CanDeleteComment: the author or an admin.
func CanDeleteComment(a Actor, c Comment) bool {
	if !a.ok() || c.Deleted {
		return false
	}
	return a.admin() || owns(a, c.AuthorID)
}

// CanAttachToComment: writers and admins, and only to their own comments.
func CanAttachToComment(a Actor, c Comment) bool {
	return a.writer() && !c.Deleted && owns(a, c.AuthorID)
}

// CanSeeAttachment: everyone sees clean (or unscanned) files; pending files
// only their uploader; infected files no one.
func CanSeeAttachment(a Actor, at Attachment) bool {
	if !a.ok() || at.Deleted || at.Infected {
		return false
	}
	if at.Pending {
		return owns(a, at.UploaderID)
	}
	return true
}

// CanDeleteAttachment: admin; the event owner (writer+); or the uploader
// while they are still a writer.
func CanDeleteAttachment(a Actor, at Attachment) bool {
	if !a.writer() || at.Deleted {
		return false
	}
	return a.admin() || owns(a, at.EventOwnerID) || owns(a, at.UploaderID)
}

// CanAttachFilesToComments: writers and admins may attach files to the
// comments they write (checked before the comment exists).
func CanAttachFilesToComments(a Actor) bool { return a.writer() }

// CanRestoreAttachment: admins only.
func CanRestoreAttachment(a Actor) bool { return a.admin() }

// CanAdminister: users, roles, tags, themes, settings, global activity, trash.
func CanAdminister(a Actor) bool { return a.admin() }

// CanManageAdminLogins: admin logins only. Officers, who are admins with a
// Discord account, rank below them. Nobody can set another login's password:
// that takes access to the server (`wowcal admin`).
func CanManageAdminLogins(a Actor) bool { return a.admin() && a.Local }

// Account is the subset of a user the rules need.
type Account struct {
	ID    string
	Role  Role
	Local bool
}

// CanManageUser: change an account's role or active flag, see or end its
// sessions, hand on all its runs. Officers manage members and raid leaders;
// other officers and the admin logins are left to the admin logins.
func CanManageUser(a Actor, u Account) bool {
	if u.Role != Admin && !u.Local || owns(a, u.ID) {
		return a.admin()
	}
	return CanManageAdminLogins(a)
}

// CanEraseUser: like CanManageUser, but never your own account (that would
// also remove the admin doing it).
func CanEraseUser(a Actor, u Account) bool { return CanManageUser(a, u) && !owns(a, u.ID) }

// ActivityScope says which audit-log rows an actor may read.
type ActivityScope int

const (
	ActivityNone ActivityScope = iota
	ActivityOwn
	ActivityAll
)

// ActivityAccess: admins see everything; everyone else their own activity.
func ActivityAccess(a Actor) ActivityScope {
	switch {
	case a.admin():
		return ActivityAll
	case a.ok():
		return ActivityOwn
	}
	return ActivityNone
}

// CanViewEventHistory: event history is part of viewing the event.
func CanViewEventHistory(a Actor) bool { return a.ok() }

// Permissions is the per-request object sent with each event so the UI can
// hide controls without re-implementing the rules.
type Permissions struct {
	Edit    bool `json:"edit"`
	Delete  bool `json:"delete"`
	Comment bool `json:"comment"`
	Attach  bool `json:"attach"`
}

// EventPermissions computes the Permissions object for an actor and event.
func EventPermissions(a Actor, e Event) Permissions {
	return Permissions{
		Edit:    CanEditEvent(a, e),
		Delete:  CanDeleteEvent(a, e),
		Comment: CanComment(a, e),
		Attach:  CanManageEventAttachments(a, e),
	}
}

// CommentPermissions is sent with each comment.
type CommentPermissions struct {
	Edit   bool `json:"edit"`
	Delete bool `json:"delete"`
	Attach bool `json:"attach"`
}

// CommentPerms computes CommentPermissions.
func CommentPerms(a Actor, c Comment) CommentPermissions {
	return CommentPermissions{
		Edit:   CanEditComment(a, c),
		Delete: CanDeleteComment(a, c),
		Attach: CanAttachToComment(a, c),
	}
}

// CatalogRequestPermissions is sent with each tag request.
type CatalogRequestPermissions struct {
	Review   bool `json:"review"`
	Withdraw bool `json:"withdraw"`
}

// CatalogRequestPerms computes CatalogRequestPermissions.
func CatalogRequestPerms(a Actor, r CatalogRequest) CatalogRequestPermissions {
	return CatalogRequestPermissions{
		Review:   CanReviewCatalogRequest(a, r),
		Withdraw: CanWithdrawCatalogRequest(a, r),
	}
}
