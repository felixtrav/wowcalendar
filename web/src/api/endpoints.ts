import { api, upload } from './client'
import type {
  ActivityItem,
  AdminUser,
  Attachment,
  CatalogRequest,
  CatalogRequestWrite,
  CalEvent,
  Character,
  Characters,
  CharacterWrite,
  Comment,
  DiscordBot,
  EditScope,
  EraseResult,
  EventDetail,
  EventWrite,
  GuildRun,
  Lockouts,
  Member,
  MemberDetail,
  Me,
  Notification,
  Preferences,
  PublicInfo,
  PublicRun,
  Role,
  Roster,
  Session,
  Settings,
  SignupPatch,
  SignupWrite,
  GuildDay,
  GuildDayWrite,
  Tag,
  TrashedAttachment,
  TagSlot,
  Theme,
  UserRef,
} from './types'

export type RangeParams = {
  from: string
  to: string
  tag?: string[]
  type?: string[]
  owner?: string[]
  q?: string
}

type ScopeParams = { scope?: EditScope; occurrence?: string | null }

const enc = encodeURIComponent

function scopeQuery(s?: ScopeParams) {
  if (!s?.scope) return undefined
  return { scope: s.scope, occurrence: s.occurrence ?? undefined }
}

export const endpoints = {
  /** Rejects with a 401 for visitors, which is an answer rather than an ended session. */
  me: () => api.get<Me>('/api/me', { allowAnonymous: true }),
  logout: () => api.post<void>('/auth/logout'),

  /** Rejects with a 401 for a wrong username or password. */
  adminLogin: (body: { username: string; password: string }) => api.post<void>('/auth/admin', body, { allowAnonymous: true }),
  /** Creates the first admin login; a 409 when there already is an admin. */
  setup: (body: { username: string; password: string }) => api.post<void>('/auth/setup', body, { allowAnonymous: true }),
  createAdminLogin: (body: { username: string; password: string }) => api.post<AdminUser>('/api/admin-logins', body),
  setPassword: (id: string, body: { password: string; current?: string }) => api.put<void>(`/api/admin-logins/${enc(id)}/password`, body),

  publicInfo: () => api.get<PublicInfo>('/api/public/info'),
  publicRuns: (p: Pick<RangeParams, 'from' | 'to' | 'type'>, signal?: AbortSignal) => api.get<{ runs: PublicRun[] }>('/api/public/runs', { query: p, signal }),
  publicRun: (id: string) => api.get<PublicRun>(`/api/public/runs/${enc(id)}`),

  savePreferences: (p: Preferences) => api.put<Preferences>('/api/me/preferences', p),

  events: (p: RangeParams, signal?: AbortSignal) => api.get<{ events: CalEvent[] }>('/api/events', { query: p, signal }),
  event: (id: string) => api.get<EventDetail>(`/api/events/${enc(id)}`),
  createEvent: (body: EventWrite) => api.post<CalEvent>('/api/events', body),
  updateEvent: (id: string, version: number, body: Partial<EventWrite>, scope?: ScopeParams) =>
    api.patch<CalEvent>(`/api/events/${enc(id)}`, body, {
      headers: { 'If-Match': String(version) },
      query: scopeQuery(scope),
    }),
  deleteEvent: (id: string, version?: number, scope?: ScopeParams) =>
    api.del(`/api/events/${enc(id)}`, {
      headers: version !== undefined ? { 'If-Match': String(version) } : undefined,
      query: scopeQuery(scope),
    }),
  watchEvent: (id: string) => api.put<void>(`/api/events/${enc(id)}/watch`),
  unwatchEvent: (id: string) => api.del(`/api/events/${enc(id)}/watch`),
  restoreEvent: (id: string) => api.post<CalEvent>(`/api/events/${enc(id)}/restore`),
  trash: () => api.get<{ events: (CalEvent & { deletedAt: string })[] }>('/api/trash'),
  history: (id: string) => api.get<{ items: ActivityItem[] }>(`/api/events/${enc(id)}/history`),

  comments: (eventId: string) => api.get<{ comments: Comment[] }>(`/api/events/${enc(eventId)}/comments`),
  createComment: (eventId: string, body: { body: string; parentId?: string; mentions?: string[] }) =>
    api.post<Comment>(`/api/events/${enc(eventId)}/comments`, body),
  updateComment: (id: string, body: { body: string; mentions?: string[] }) => api.patch<Comment>(`/api/comments/${enc(id)}`, body),
  deleteComment: (id: string) => api.del(`/api/comments/${enc(id)}`),

  roster: (eventId: string, occurrence: string | null) => api.get<Roster>(`/api/events/${enc(eventId)}/signups`, { query: { occurrence } }),
  signUp: (eventId: string, occurrence: string | null, body: SignupWrite) =>
    api.put<Roster>(`/api/events/${enc(eventId)}/signups/me`, body, { query: { occurrence } }),
  withdrawSignup: (eventId: string, occurrence: string | null) => api.del<Roster>(`/api/events/${enc(eventId)}/signups/me`, { query: { occurrence } }),
  updateSignup: (id: string, body: SignupPatch) => api.patch<Roster>(`/api/signups/${enc(id)}`, body),
  removeSignup: (id: string) => api.del<Roster>(`/api/signups/${enc(id)}`),

  setStarted: (eventId: string, occurrence: string | null, started: boolean) =>
    api.put<Roster>(`/api/events/${enc(eventId)}/started`, { started }, { query: { occurrence } }),
  setCancelled: (eventId: string, occurrence: string | null, cancelled: boolean, reason: string) =>
    api.put<Roster>(`/api/events/${enc(eventId)}/cancelled`, { cancelled, reason }, { query: { occurrence } }),
  setComp: (eventId: string, occurrence: string | null, slots: string[]) =>
    api.put<Roster>(`/api/events/${enc(eventId)}/comp`, { slots }, { query: { occurrence } }),
  setClosed: (eventId: string, occurrence: string | null, closed: boolean) =>
    api.put<Roster>(`/api/events/${enc(eventId)}/closed`, { closed }, { query: { occurrence } }),
  setDefeated: (eventId: string, occurrence: string | null, bosses: string[]) =>
    api.put<Roster>(`/api/events/${enc(eventId)}/defeated`, { bosses }, { query: { occurrence } }),
  guildRuns: () => api.get<{ runs: GuildRun[] }>('/api/guild-runs'),
  lockouts: (at: string) => api.get<Lockouts>('/api/lockouts', { query: { at } }),

  characters: () => api.get<Characters>('/api/me/characters'),
  addCharacter: (body: CharacterWrite) => api.post<Characters>('/api/me/characters', body),
  updateCharacter: (id: string, body: Partial<Pick<Character, 'name' | 'spec' | 'offSpec' | 'main' | 'access' | 'professions' | 'hidden'>>) =>
    api.patch<Characters>(`/api/me/characters/${enc(id)}`, body),
  deleteCharacter: (id: string) => api.del<Characters>(`/api/me/characters/${enc(id)}`),

  uploadEventAttachment: (eventId: string, file: File, onProgress?: (f: number) => void) =>
    upload<Attachment>(`/api/events/${enc(eventId)}/attachments`, file, onProgress),
  uploadCommentAttachment: (commentId: string, file: File, onProgress?: (f: number) => void) =>
    upload<Attachment>(`/api/comments/${enc(commentId)}/attachments`, file, onProgress),
  deleteAttachment: (id: string) => api.del(`/api/attachments/${enc(id)}`),
  restoreAttachment: (id: string) => api.post<Attachment>(`/api/attachments/${enc(id)}/restore`),
  attachmentTrash: () => api.get<{ attachments: TrashedAttachment[] }>('/api/trash/attachments'),

  inbox: (params: { unread?: boolean; before?: string; limit?: number } = {}) =>
    api.get<{ items: Notification[]; unread: number }>('/api/inbox', {
      query: { limit: 50, ...params },
    }),
  markRead: (body: { ids?: string[]; all?: boolean }) => api.post<{ unread: number }>('/api/inbox/read', body),
  presence: (eventId: string, state: 'viewing' | 'editing' | 'left') => api.post<void>('/api/presence', { eventId, state }),

  guildDays: () => api.get<{ guildDays: GuildDay[] }>('/api/public/guild-days'),
  createGuildDay: (body: GuildDayWrite) => api.post<GuildDay>('/api/guild-days', body),
  updateGuildDay: (id: string, body: GuildDayWrite) => api.put<GuildDay>(`/api/guild-days/${enc(id)}`, body),
  deleteGuildDay: (id: string) => api.del(`/api/guild-days/${enc(id)}`),

  tags: () => api.get<{ tags: Tag[] }>('/api/tags'),
  createTag: (body: { name: string; colorSlot: TagSlot }) => api.post<Tag>('/api/tags', body),
  updateTag: (id: string, body: { name?: string; colorSlot?: TagSlot }) => api.patch<Tag>(`/api/tags/${enc(id)}`, body),
  deleteTag: (id: string) => api.del(`/api/tags/${enc(id)}`),
  reorderTags: (ids: string[]) => api.post<{ tags: Tag[] }>('/api/tags/reorder', { ids }),

  catalogRequests: (status: 'open' | 'all' = 'open') => api.get<{ requests: CatalogRequest[] }>('/api/catalog-requests', { query: { status } }),
  catalogRequestCount: () => api.get<{ open: number }>('/api/catalog-requests/count'),
  createCatalogRequest: (body: CatalogRequestWrite) => api.post<CatalogRequest>('/api/catalog-requests', body),
  approveCatalogRequest: (id: string, body: { name?: string; colorSlot?: TagSlot } = {}) =>
    api.post<CatalogRequest>(`/api/catalog-requests/${enc(id)}/approve`, body),
  rejectCatalogRequest: (id: string, note?: string) => api.post<CatalogRequest>(`/api/catalog-requests/${enc(id)}/reject`, note ? { note } : {}),
  withdrawCatalogRequest: (id: string) => api.post<CatalogRequest>(`/api/catalog-requests/${enc(id)}/withdraw`),

  members: () => api.get<{ members: Member[] }>('/api/members'),
  member: (id: string) => api.get<MemberDetail>(`/api/members/${enc(id)}`),
  directory: () => api.get<{ users: UserRef[] }>('/api/users/directory'),
  users: () => api.get<{ users: AdminUser[] }>('/api/users'),
  updateUser: (id: string, body: { role?: Role; active?: boolean }) => api.patch<AdminUser>(`/api/users/${enc(id)}`, body),
  sessions: (userId: string) => api.get<{ sessions: Session[] }>(`/api/users/${enc(userId)}/sessions`),
  revokeSessions: (userId: string, sessionId?: string) => api.del(`/api/users/${enc(userId)}/sessions`, { query: { id: sessionId } }),
  transferOwnership: (userId: string, toUserId: string) =>
    api.post<{ moved: number }>(`/api/users/${enc(userId)}/transfer`, {
      toUserId,
    }),
  eraseUser: (userId: string, transferTo?: string) =>
    api.del<EraseResult>(`/api/users/${enc(userId)}`, {
      query: { transferTo },
    }),

  activity: (params: { actor?: string; action?: string; subjectType?: string; eventId?: string; before?: string; limit?: number }) =>
    api.get<{ items: ActivityItem[] }>('/api/activity', {
      query: { limit: 50, ...params },
    }),

  settings: () => api.get<Settings>('/api/settings'),
  discordBot: () => api.get<DiscordBot>('/api/discord/channels'),
  saveSettings: (s: Settings) => api.put<Settings>('/api/settings', s),
  uploadLogo: (file: File, onProgress?: (f: number) => void) => upload<{ logoUrl: string }>('/api/settings/logo', file, onProgress),
  deleteLogo: () => api.del('/api/settings/logo'),

  themes: (all = false) =>
    api.get<{ themes: Theme[] }>('/api/themes', {
      query: { all: all || undefined },
    }),
  uploadTheme: (theme: Omit<Theme, 'builtin'>) => api.post<Theme>('/api/themes', theme),
  deleteTheme: (id: string) => api.del(`/api/themes/${enc(id)}`),
}
