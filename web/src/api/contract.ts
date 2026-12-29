/**
 * Compile-time contract between the hand-written client types and the
 * server's generated OpenAPI schema (`npm run gen:api`). `tsc` fails here if
 * the backend changes a response the UI relies on, or the UI sends a body the
 * server would not accept. This module has no runtime code.
 */
import type { components } from './schema'
import type * as T from './types'

type S = components['schemas']
type Assert<Cond extends true> = Cond
type Extends<A, B> = [A] extends [B] ? true : false

// Responses: what the server sends must satisfy what the UI reads.
export type ResponseContract = [
  Assert<Extends<S['EventDTO'], Omit<T.CalEvent, 'occurrence' | 'overridden' | 'deletedAt'>>>,
  Assert<Extends<S['PublicRun'], T.PublicRun>>,
  // Themes are an open map on the server; themes/compile.ts copes with whatever is in it.
  Assert<Extends<Omit<S['PublicInfo'], 'themes'>, Omit<T.PublicInfo, 'themes'>>>,
  Assert<Extends<S['GuildDayDTO'], T.GuildDay>>,
  Assert<Extends<S['RosterDTO'], T.Roster>>,
  Assert<Extends<S['CharacterDTO'], T.Character>>,
  Assert<Extends<S['Lockouts'], T.Lockouts>>,
  Assert<Extends<S['Settings'], T.Settings>>,
  Assert<Extends<S['AttachmentDTO'], T.Attachment>>,
  Assert<Extends<S['CommentDTO'], T.Comment>>,
  Assert<Extends<S['NotificationDTO'], T.Notification>>,
  Assert<Extends<S['Preferences'], T.Preferences>>,
  Assert<Extends<S['AdminUser'], T.AdminUser>>,
  Assert<Extends<S['SessionInfo'], T.Session>>,
]

// Requests: what the UI sends must be accepted by the server.
export type RequestContract = [
  Assert<Extends<T.EventWrite, S['EventInput']>>,
  Assert<Extends<T.GuildDayWrite, S['GuildDayInput']>>,
  Assert<Extends<T.SignupWrite, S['SignupInput']>>,
  Assert<Extends<T.SignupPatch, S['SignupPatch']>>,
  Assert<Extends<T.CharacterWrite, S['CharacterInput']>>,
  Assert<Extends<T.Preferences, S['Preferences']>>,
]
