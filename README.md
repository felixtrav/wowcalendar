# WoW Calendar

**A run calendar for a World of Warcraft: Forever guild. Anyone can see what is
planned; members of the guild's Discord sign up and see who is going.**

WoW Calendar is self-hosted and ships as one small container image (a static Go
binary with the React app embedded). It runs on SQLite by default, and
PostgreSQL or MySQL/MariaDB work as drop-in alternatives. MIT licensed.

- **Five kinds of run:** dungeons for 5 and 10 players, raids for 10, 20 and 40,
  each with the dungeons and raids that can be run that way. A run is named
  after its destination unless you give it a name.
- **Public schedule, private roster.** Someone who stumbles across the calendar
  sees "Onyxia's Lair, Sunday 6 PM server time" and a sign-in button. Sign-ups,
  raid notes, comments and files are for guild members.
- **Discord sign-in.** Only members of your Discord server get in. Officers decide
  on the calendar who is a Raid Leader or an Officer.
- **Admin logins** with a username and password, for running the calendar
  without Discord.
- **Dungeons, raids and lockouts.** One page lists every dungeon and raid with
  levels, bosses and what you need to get in, when raids reset, and which
  characters are already saved. Dungeons can be searched and filtered, and
  bosses behind a locked door are marked. The form for a new run shows the same.
- **Weekly guild runs.** Officers set up one default run per raid, which
  goes on the calendar every week. Raid leaders can still plan their own.
- **Holidays.** In-game events such as the Darkmoon Faire, Winter Veil and the
  Sunday fishing contest are on the calendar already; officers add the guild's own days, like a raid break.
  The two look different, and anyone can hide either.
- **Region, ruleset and faction** set by officers, shown under the guild's name
  and above the calendar.
- **Loot systems.** MS > OS, soft reserve, DKP, EPGP, loot council or need before
  greed, chosen per run, with a guild default for new ones.
- **Characters.** Members import theirs from Battle.net or add them by hand, and
  pick one when they sign up.
- **Members.** Look someone up by Discord name to see what they play. Everyone
  can hide characters from that page.
- **Rosters.** Going, late, maybe or can't, with character, class, spec and a
  note. Full runs keep a standby list that moves up by itself. Raid leaders can
  bench, change specs and remove people. Every night of a weekly raid has its
  own roster.
- **Raid comps.** Raid leaders can plan who goes in which raid group ahead of
  time, and members see the plan on the run's page.
- **Server time first**, with a switch to your own time, also when planning a run.
- **Live.** Changes show up in every open browser within about a second.
- **Around the run:** comments with @mentions, attachments, watching, an inbox,
  tags, drag to reschedule, repeating raids.
- **Three themes** (Guild Hall, Alliance, Horde), each light and dark, plus your
  own. WCAG 2.2 AA.

An optional [Discord bot](#discord-bot) posts runs to a channel, where members
sign up with a button.

World of Warcraft is a trademark of Blizzard Entertainment. This is a fan
project, not affiliated with or endorsed by Blizzard.

## Contents

- [Quick start](#quick-start)
- [Setting up Discord](#setting-up-discord)
- [Admin logins](#admin-logins)
- [Importing characters from Battle.net](#importing-characters-from-battlenet)
- [Configuration](#configuration)
- [Roles](#roles)
- [Dungeons and raids](#dungeons-and-raids)
- [Discord bot](#discord-bot)
- [Reverse proxy](#reverse-proxy)
- [Databases](#databases)
- [S3-compatible storage](#s3-compatible-storage)
- [Backups, export and import](#backups-export-and-import)
- [Upgrading](#upgrading)
- [Security model](#security-model)
- [Development](#development)
- [License](#license)

## Quick start

You need a domain with HTTPS (via a [reverse proxy](#reverse-proxy)) and a
[Discord application](#setting-up-discord).

The container runs as uid **65532**, so the data directory must be writable by
that user:

```sh
mkdir -p data && sudo chown 65532:65532 data
```

[`deploy/compose.yaml`](deploy/compose.yaml):

```yaml
services:
  wowcal:
    image: ghcr.io/felixtrav/wowcalendar:v0
    restart: unless-stopped
    ports: ["8080:8080"]
    volumes: ["./data:/data"]
    environment:
      APP_URL: https://cal.example.com
      DISCORD_CLIENT_ID: ${DISCORD_CLIENT_ID}
      DISCORD_CLIENT_SECRET: ${DISCORD_CLIENT_SECRET}
      DISCORD_GUILD_ID: ${DISCORD_GUILD_ID:-}
      DISCORD_INVITE_URL: ${DISCORD_INVITE_URL:-}
      DISCORD_BOT_TOKEN: ${DISCORD_BOT_TOKEN:-}
      SERVER_TIME_ZONE: America/Los_Angeles
      GAME_REGION: us
      BLIZZARD_CLIENT_ID: ${BLIZZARD_CLIENT_ID:-}
      BLIZZARD_CLIENT_SECRET: ${BLIZZARD_CLIENT_SECRET:-}
```

Put the values in a `.env` file next to it:

```sh
DISCORD_CLIENT_ID=…
DISCORD_CLIENT_SECRET=…
DISCORD_GUILD_ID=…
DISCORD_INVITE_URL=https://discord.gg/…
```

Then run `docker compose up -d` and open your `APP_URL`. More examples:
[`compose.postgres.yaml`](deploy/compose.postgres.yaml) (PostgreSQL) and
[`compose.clamav.yaml`](deploy/compose.clamav.yaml) (virus scanning).

To try it without Discord, run `make dev`: it starts a mock Discord with test
users. See [Development](#development).

## Setting up Discord

1. Open the [Discord Developer Portal](https://discord.com/developers/applications)
   and create a **New Application**.
2. Under **OAuth2**, copy the **Client ID** and **Client Secret**, and add the
   redirect `https://<your calendar>/auth/callback` (exactly `APP_URL` plus
   `/auth/callback`). No bot and no intents are needed for sign-in.
3. In Discord, turn on **Settings → Advanced → Developer Mode**. Then right-click
   your server and choose **Copy Server ID**. Set it as
   `DISCORD_GUILD_ID`, or sign in with an [admin login](#admin-logins) and enter it
   under **Settings → Discord sign-in**.

Everyone who signs in starts as a Member; see [Roles](#roles). Create an
[admin login](#admin-logins) to change that, or put your own Discord user ID in
`DISCORD_ADMIN_USERS`.

## Admin logins

An admin login is an account with a username and password that ranks above
officers: they can't change, deactivate or sign it out. It doesn't need Discord,
so it also works while Discord is down.

While the calendar has no admin at all, neither a login nor an officer,
`https://<your calendar>/admin/login` lets you create the first one.
**Do this right after starting it: until then, anyone who can open the calendar
could.** To close that gap, create the login on the server before you expose the
calendar; the command asks for a password of at least 12 characters:

```sh
docker compose exec wowcal /wowcal admin yourname
```

Sign in on the same page. Nothing in the calendar links to it, so give the
address to the people who need it. Running the command again for
the same name sets a new password, reactivates the login and ends its sessions,
so that is also how to recover a forgotten one. There is no other way to reset a
password; an admin login can only change its own under **Preferences**, with the
current one. Admin logins, but not officers, can add more of them on the
**Manage members** page.

Admin logins can manage everything but can't sign up for runs or keep
characters: that needs a Discord account in the guild's server.

## Importing characters from Battle.net

Optional. Without it, members add characters by hand, and characters used in a
sign-up are remembered anyway.

1. Create a client in the [Battle.net Developer Portal](https://develop.battle.net/access/clients).
2. Add the redirect URL `https://<your calendar>/auth/battlenet/callback`
   (exactly `APP_URL` plus that path).
3. Set `BLIZZARD_CLIENT_ID` and `BLIZZARD_CLIENT_SECRET`, and `GAME_REGION`.

Members then get an **Import from Battle.net** button under **My characters**.
They approve it on Battle.net each time; the calendar reads the list of their
Forever characters once and doesn't keep the access token.

A Battle.net account belongs to the first member who imports from it, and nobody
else can import from it or use its imported characters. One member can import from
several accounts. To move an account to someone's new Discord account, an
officer erases the old member on the **Manage members** page.

Blizzard hasn't documented its API for Forever. The calendar uses the
`profile-forever-{region}` namespace that
[players found](https://us.forums.blizzard.com/en/blizzard/t/world-of-warcraft-forever-api-namespace/59774),
so an import could stop working if Blizzard changes it.

## Configuration

All configuration is environment variables. Anything an officer changes at
runtime (calendar name, Discord server ID, server time zone, branding, themes, attachment limits)
lives on the in-app **Settings** page instead. Invalid values stop the server at
startup with a message listing every problem.

**Secrets from files:** `APP_URL`, `DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET`,
`DISCORD_GUILD_ID`, `DISCORD_BOT_TOKEN`, `BLIZZARD_CLIENT_SECRET`, `DB_DSN`, `SESSION_SECRET` and `S3_SECRET_ACCESS_KEY` also
accept a `_FILE` suffix (e.g. `DISCORD_CLIENT_SECRET_FILE=/run/secrets/discord`).
Setting both forms is an error.

| Variable | Default | Purpose |
| --- | --- | --- |
| `APP_URL` | **required** | Public base URL, e.g. `https://raids.example.com`. Used for the redirect URI and cookies (`Secure` when https). |
| `DISCORD_CLIENT_ID` | **required** | The Discord application's client ID. |
| `DISCORD_CLIENT_SECRET` | **required** | Its client secret. |
| `DISCORD_GUILD_ID` | empty | ID of the Discord server whose members may sign in. Only the starting value: officers can change it under **Settings**, and what they save there wins. While there is none, nobody can sign in with Discord. |
| `DISCORD_INVITE_URL` | empty | `https://` invite shown to visitors who aren't in the server yet. It is public. |
| `DISCORD_BOT_TOKEN` | empty | Turns on the [Discord bot](#discord-bot). |
| `DISCORD_ADMIN_USERS` | empty | Comma-separated Discord user IDs that are always Officers, whatever the Manage members page says. |
| `DISCORD_RECHECK_INTERVAL` | `15m` | How often the server membership of signed-in people is checked again (at least `1m`). |
| `SERVER_TIME_ZONE` | `UTC` | The realm's time zone, e.g. `America/Los_Angeles`. Runs are planned and shown in it. Initial value; change it later on the Settings page. |
| `GAME_REGION` | `us` | Where the guild plays: `us`, `eu`, `kr` or `tw`. Decides when raids reset and where characters are imported from. Only the starting value: officers can change it under **Settings**, and what they save there wins. |
| `BLIZZARD_CLIENT_ID`, `BLIZZARD_CLIENT_SECRET` | empty | Battle.net API client for [importing characters](#importing-characters-from-battlenet). Set both or neither. |
| `LISTEN_ADDR` | `:8080` | HTTP bind address. |
| `DATA_DIR` | `/data` | SQLite database, attachments and logo (with `BLOB_STORE=fs`), drop-in theme files, generated session secret, upload temp files. See [Running without a data volume](#running-without-a-data-volume). |
| `DB_DRIVER` | `sqlite` | `sqlite`, `postgres` or `mysql` (also for MariaDB). |
| `DB_DSN` | `$DATA_DIR/wowcal.db` | Connection string. Required for `postgres`/`mysql`. See [Databases](#databases). |
| `SESSION_SECRET` | generated into `$DATA_DIR/session_secret` | At least 32 characters. Signs short-lived auth cookies and encrypts stored Discord tokens; changing it signs everyone out. Set it explicitly when running several replicas. |
| `SESSION_IDLE_TTL` | `168h` | Session ends after this much inactivity. |
| `SESSION_MAX_TTL` | `720h` | Absolute session lifetime. Must be ≥ `SESSION_IDLE_TTL`. |
| `TRUSTED_PROXIES` | empty | Comma-separated IPs/CIDRs whose `X-Forwarded-*` headers are trusted (your reverse proxy). |
| `CSP_IMG_SOURCES` | empty | Extra `https://` origins allowed to serve images (e.g. for a custom theme). Discord's avatar CDN is always allowed. |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error`. |
| `LOG_FORMAT` | `json` | `json` or `text`. |
| `METRICS_ADDR` | empty (off) | `host:port` for Prometheus `/metrics`, e.g. `127.0.0.1:9090`. Keep it private. |
| `ATTACHMENT_MAX_SIZE` | `25MB` | Per-file upload limit (`KB`/`MB`/`GB`, binary units). |
| `ATTACHMENT_MAX_PER_EVENT` | `10` | Files per run. |
| `ATTACHMENT_MAX_PER_COMMENT` | `5` | Files per comment. |
| `ATTACHMENT_QUOTA` | `2GB` | Total attachment storage. Uploads beyond it are refused. |
| `CLAMAV_ADDR` | empty (off) | `host:port` of clamd, e.g. `clamav:3310`. Uploads stay pending until they scan clean. |
| `BLOB_STORE` | `fs` | Where attachments, thumbnails and the logo are stored: `fs` (`$DATA_DIR/attachments`) or `s3`. See [S3-compatible storage](#s3-compatible-storage). |
| `S3_ENDPOINT` | — | `BLOB_STORE=s3`: endpoint URL with only scheme and host, e.g. `https://s3.eu-central-1.amazonaws.com` or `http://minio:9000`. |
| `S3_BUCKET` | — | `BLOB_STORE=s3`: an existing bucket. |
| `S3_REGION` | empty (discovered) | Bucket region, e.g. `eu-central-1`. Some providers need it (R2: `auto`). |
| `S3_PREFIX` | empty | Optional key prefix, e.g. `wowcal`, to share a bucket. |
| `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY` | empty | Static credentials (the secret also accepts `_FILE`). Leave both empty to use the standard AWS environment variables, credentials file or an IAM role. |
| `S3_FORCE_PATH_STYLE` | `false` | `true` for servers that don't support bucket subdomains (MinIO, Garage and most self-hosted ones). |
| `BACKUP_SCHEDULE` | empty (off) | Cron schedule for in-container backups, e.g. `0 3 * * *` or `@daily`. |
| `BACKUP_KEEP` | `7` | Number of scheduled backups to keep (`0` keeps all). |

The settings on the Settings page start from these defaults and are then stored
in the database.

## Roles

| | Visitor | Member | Raid Leader | Officer |
| --- | --- | --- | --- | --- |
| See planned runs: type, destination, name, time | ✓ | ✓ | ✓ | ✓ |
| See rosters, raid notes, comments and files | | ✓ | ✓ | ✓ |
| Sign up, comment, suggest a tag | | ✓ | ✓ | ✓ |
| Schedule runs, manage **own** runs and their rosters | | | ✓ | ✓ |
| Manage anyone's runs and rosters | | | | ✓ |
| Set up weekly guild runs and the default loot system | | | | ✓ |
| Manage members, tags, themes, settings; full audit log | | | | ✓ |

- The API and database call these `viewer`, `writer` and `admin`.
- Discord only decides who may sign in: anyone in your server can. Everyone starts
  as a Member, and officers change that on the **Manage members** page. Roles in Discord
  have no effect here.
- [Admin logins](#admin-logins) can do all that officers can and rank above them,
  but can't sign up.
- Officers manage members and raid leaders, but not each other: demoting,
  deactivating or erasing an officer, seeing their sessions or transferring their
  runs takes an admin login. Officers can promote others to officer.
- The last active officer can't be demoted or deactivated.
- Someone who leaves the Discord server loses access at the next check, or
  right away when an officer deactivates them.

## Dungeons and raids

The catalog is code, in [`internal/wow/wow.go`](internal/wow/wow.go), because it
only changes with game patches. To add an instance, append it there and ship a new
version. **Never rename an ID**: runs refer to it.

Instances, zones and level ranges follow
[Warcraft Wiki](https://warcraft.wiki.gg/wiki/World_of_Warcraft:_Forever) as of
December 2026. The wiki doesn't list group sizes for dungeons; Upper Blackrock
Spire is a 10-player dungeon only.

Bosses, attunements and reset times are there too (`details` in `wow.go`, and
`reset.go`). Raids reset weekly at the
[times Blizzard announced](https://worldofwarcraft.blizzard.com/en-us/news/24320506/world-of-warcraft-forever-raids-go-live-december-9):

| Region | Reset (UTC) |
| --- | --- |
| `us` | Tuesday 15:00 |
| `eu` | Wednesday 04:00 |
| `kr` | Wednesday 23:00 |
| `tw` | Wednesday 23:00 |

The Brooch of the Wardens, which one person needs to open the way to the last
bosses of the Barrow Deeps, is the `Key` of those bosses. Which ones it covers comes from
player guides ([1](https://wow.gg/guides/wow-forever-barrow-deeps-final-bosses),
[2](https://www.warcrafttavern.com/forever/guides/barrow-deeps/)). Loot systems
are in the same file.

**Raid pages** (`/raids/<id>`) list what bosses and trash drop. That data is in
[`web/src/data/raids/`](web/src/data/raids), a file per raid, by boss ID, with
the game's item and NPC IDs. The fields of an item are described in
[`raidLoot.ts`](web/src/lib/raidLoot.ts), and a test rejects unknown ones. Items are as in the
game in December 2026; who drops them follows Warcraft Wiki, and
[Method](https://www.method.gg/wow-forever/all-wow-forever-phase-1-raid-loot-hyjal-summit-the-barrow-deeps-and-onyxias-lair)
for trash gear and Wowhead for its recipes. Item icons are in `web/src/data/icons/`; items without one get a
plain symbol, and `web/src/data/icon-review.md` lists those still to check. Bosses and items use the
game's font, `web/src/fonts/wow-font.otf`; delete the file to use Philosopher instead. A new raid or boss in `wow.go` needs an entry there too.
Every link on these pages goes to Wowhead's Forever section.

**Weekly guild runs** are set up by officers under **Dungeons & raids**, on the
card of each raid. A raid has one at a time; any other run there is ad hoc. They
are ordinary repeating runs, so a single night can be moved or cancelled on the
calendar. Changing or removing the weekly run starts with its next night; earlier
nights and their rosters stay. A new day stays in that night's raid week, so
nobody raids twice in one lockout; a run that hasn't begun yet starts this week
if it still can.

**Soft reserves:** with that loot system chosen, the run form has a field for the
sheet's link and a button that opens softres.it to create one. Every week of a
repeating run has a link of its own: edit that week's run to add it.

**Planned bosses:** the form for a raid has a checkbox per boss. The run then
lists the ones it goes for, with the rest folded away. For the Barrow Deeps, the
form also asks which entrance to use.

**Run pages:** the button next to a run's name opens it in a new tab as a full
page, at `/events/{id}`, which can be shared.

**Raid comps** are optional. **Raid comp** on a raid's page opens a planner for
its raid leader: everyone who may come on the side, by role, and a group for
every five spots. Drag players into place, or click one and then a slot. Once
saved, members find the groups below the roster, folded up at first, and the
Discord post links to a page with just the groups. Only the raid leader and
officers can change them. A slot frees up by itself when its player drops out,
and the planner tells the raid leader who that was until the comp is saved
again.

**Starting a run** locks its roster: with **Start run** next to the run's name the
raid leader keeps members from joining, changing their answer or leaving, on the
calendar and on Discord. The raid leader can still manage sign-ups, and **Unlock
roster** lifts the lock at any time.

**Cancelling a run** calls it off without deleting it: with **Cancel run** the
raid leader can give a reason, and the run stays on the calendar, crossed out,
with its reason for members. On Discord the post shrinks to say so; deleting a
run removes its post. A cancelled run takes no sign-ups and saves nobody to its
bosses. **Restore run** brings it back with its roster.

**Closing a run** is up to its raid leader: **Close run** on the **Roster** tab
ends sign-ups, and **Reopen run** brings it back. A run nobody closes does so a
day after its scheduled end.

**Lockouts:** once a raid has started, its raid leader
or an officer ticks off the bosses it defeats on the **Bosses** tab, which saves everyone who
had a spot; people who didn't come can be marked as no-shows, also after the run.
The calendar only warns about lockouts and never refuses a sign-up.

**Attunements and keys:** members set for each character under **My
characters** whether it has the Drakefire Amulet, the Brooch of the Wardens or the Seal of Ascension.
Rosters show a key next to characters that have it.

**Members** lists everyone who has signed in with Discord; a member's page shows
their characters with specs, professions, attunements and keys. To keep a
character off it, press the eye on its card under **My characters**. Hidden
characters still show on the rosters they are signed up for.

## Discord bot

Optional. The bot posts every run to a channel, with its roster, and members
sign up right there. It is part of the calendar: there is nothing else to run.

**Setting it up**, with the Discord application you already use for sign-in:

1. In the [developer portal](https://discord.com/developers/applications), open
   **Bot**, choose **Reset Token** and copy the token into `DISCORD_BOT_TOKEN`.
   Treat it like a password. No privileged intents are needed.
2. Invite the bot with this link, with your client ID filled in. It asks for
   View Channels, Send Messages and Embed Links:
   `https://discord.com/oauth2/authorize?client_id=YOUR_CLIENT_ID&scope=bot&permissions=19456`
   For a private channel, also add the bot to that channel's permissions.
3. Recreate the container (`docker compose up -d`), so that it gets the token.
4. Back in the portal, under **General Information**, set the **Interactions
   Endpoint URL** to `https://cal.example.com/api/discord/interactions`, with
   your own address. Discord checks it when you save, so the calendar must be
   running and reachable from the internet over https.
5. On the calendar, choose a channel under **Settings → Discord bot**. That page
   also says what is still missing.

**Posts:** runs that don't repeat are posted right away, each night of a
repeating run six days ahead (change that under **Settings**). There is one
message per night, which the bot edits as the run or its roster changes. Its title
is the raid or dungeon, or the run's own name when none is chosen. Links at the
bottom lead to the run's page and, for raids, to the drops. Icons
on the roster show everyone's spec; the bot uploads them to your application
itself. To replace one later, delete it under **Emojis** in the Developer Portal
and restart the calendar. Raid leaders can pick another channel for their run or
leave it out, in the run's form. If someone deletes a message on Discord, the bot
doesn't post it again until the run is left out and put back in.

**Signing up:** members press **Tank**, **DPS** or **Healer**, then choose the
character and spec from dropdowns that only they see. The same rules apply as on
the calendar. Anyone who hasn't signed in to the calendar yet gets a private
answer with a link to do so, and can sign up from Discord afterwards.

## Reverse proxy

TLS terminates at your proxy. Ready-made snippets:
[Caddy](deploy/proxy/Caddyfile), [Traefik](deploy/proxy/traefik.yml),
[nginx](deploy/proxy/nginx.conf). Each one:

- forwards `X-Forwarded-For`, `X-Forwarded-Proto` and `X-Forwarded-Host`. Set
  `TRUSTED_PROXIES` to the proxy's address so WoW Calendar believes them
  (client IPs for rate limits and the session list, and the https scheme);
- raises the request body limit to at least `ATTACHMENT_MAX_SIZE` (the
  snippets use 30 MB for the 25 MB default plus multipart overhead);
- **disables response buffering for `/api/stream`.** This is the one setting
  that matters. Live updates are a long-lived Server-Sent Events response. A
  proxy that buffers it delivers changes in bursts, or not at all. In nginx
  that means `proxy_buffering off;` plus a long `proxy_read_timeout` on
  `location = /api/stream`. Caddy and Traefik stream `text/event-stream`
  correctly by default. The server also sends a heartbeat every 25 seconds so
  idle connections are not closed.

Serve WoW Calendar on its own (sub)domain, not under a path prefix.

## Databases

| | `DB_DRIVER` | Example `DB_DSN` |
| --- | --- | --- |
| SQLite (default) | `sqlite` | `/data/wowcal.db` |
| PostgreSQL 14+ | `postgres` | `postgres://wowcal:secret@db:5432/wowcal?sslmode=disable` |
| MySQL 8+ / MariaDB 10.11+ | `mysql` | `wowcal:secret@tcp(db:3306)/wowcal` |

- **SQLite** runs in WAL mode with one writer connection and a read pool. It
  is comfortable for a guild's worth of concurrent users.
- For MySQL, WoW Calendar adds `parseTime=true`, UTC and `utf8mb4` to the DSN
  itself.
- Migrations run automatically at startup under a lock, so concurrent starts
  are safe. `wowcal migrate` applies them without starting the server.
- **Attachments live on the `/data` volume** unless you use
  [S3-compatible storage](#s3-compatible-storage), so mount it in every
  other setup.
- **Switching databases** is two commands, see
  [export and import](#backups-export-and-import).

## S3-compatible storage

Attachments, thumbnails and the logo can live in a bucket on AWS S3 or any
S3-compatible server (MinIO, Garage, Cloudflare R2, Backblaze B2, Wasabi…)
instead of `$DATA_DIR/attachments`:

```yaml
    environment:
      BLOB_STORE: s3
      S3_ENDPOINT: https://s3.eu-central-1.amazonaws.com
      S3_REGION: eu-central-1
      S3_BUCKET: wowcal-files
      S3_ACCESS_KEY_ID: ${S3_ACCESS_KEY_ID}
      S3_SECRET_ACCESS_KEY: ${S3_SECRET_ACCESS_KEY}
```

- **Downloads still go through WoW Calendar**, with the same session check and
  safe-serving headers, so the bucket stays private. Grant the credentials
  `s3:GetObject`, `s3:PutObject`, `s3:DeleteObject` and `s3:ListBucket` on
  the bucket only.
- **The bucket must already exist.** At startup WoW Calendar waits up to about a
  minute for it to answer, then fails with a clear error.
- **Backups:** `wowcal backup` leaves attachments out (its `backup.json`
  says so). Protect them with the bucket's own versioning, object lock or
  replication. Blobs are content-addressed and never overwritten, so
  versioning costs nothing extra. `wowcal export` still includes every
  referenced blob, read from the bucket.
- **Moving existing files** needs no WoW Calendar command: objects use the same
  `<ab>/<sha256>` layout as `$DATA_DIR/attachments`. Stop the server, copy the
  directory into the bucket, then switch `BLOB_STORE`:

  ```sh
  mc mirror ./data/attachments myminio/wowcal-files/   # or: rclone copy, aws s3 sync
  ```

  Leave out the hidden `.tmp` directory, and add your `S3_PREFIX` to the
  target if you set one.

### Running without a data volume

With PostgreSQL or MySQL, `BLOB_STORE=s3` and an explicit `SESSION_SECRET`,
nothing WoW Calendar needs to keep is in `DATA_DIR`. It must still be writable,
because uploads are checked in a temp file there before they go to the
bucket, but it can be the container's own filesystem, an `emptyDir` or a
`tmpfs` sized for a few concurrent uploads. Uploaded themes are stored in the
database. Theme files dropped into `$DATA_DIR/themes/` are copied into the
database at startup, so they only need to be there once.

## Backups, export and import

The `wowcal` binary has these subcommands. In Docker, run them with
`docker exec wowcal /wowcal <command>`, or as a one-off container with
the same volume and environment.

| Command | What it does |
| --- | --- |
| `wowcal serve` | Run the server (the image's default command). |
| `wowcal migrate` | Apply pending database migrations and exit. |
| `wowcal backup --out DIR` | Write a backup directory `DIR/wowcal-<UTC timestamp>/`. |
| `wowcal export --out FILE` | Write a portable archive (zip) of the database and files. |
| `wowcal import --in FILE` | Restore an archive into an **empty** database. |
| `wowcal healthcheck` | Exit 0 if `/healthz` answers (used by the image's `HEALTHCHECK`). |
| `wowcal openapi` | Print the OpenAPI 3.1 document. |

### Backups

```sh
docker exec wowcal /wowcal backup --out /data/backups
```

- **SQLite:** the database is copied with `VACUUM INTO`, a consistent online
  snapshot taken while the app keeps running.
- **PostgreSQL / MySQL:** the command backs up files only. Dump the database
  with its native tool, which handles consistency and permissions better than
  the app could:
  `pg_dump -Fc -d "$DB_DSN" > wowcal.dump`, or
  `mysqldump --single-transaction --routines wowcal > wowcal.sql`.
- Attachments, the logo and drop-in theme files are included. Blobs that
  were already in the previous backup are **hard-linked**, not copied, so
  daily backups cost little space, and each backup directory is still complete
  by itself. With `BLOB_STORE=s3` attachments and the logo are left out (see
  [S3-compatible storage](#s3-compatible-storage)).
- **Scheduled:** set `BACKUP_SCHEDULE="0 3 * * *"`, and `BACKUP_KEEP=7` keeps
  the newest seven. Scheduled backups go to `$DATA_DIR/backups`. Copy them
  off the host too, because a backup on the same disk doesn't protect against
  losing the disk.

To restore a SQLite backup, stop the container, then copy `wowcal.db` and
the `attachments/`, `themes/` and `branding/` directories back into the data
directory, and remove any stale `wowcal.db-wal` and `wowcal.db-shm`. See
[docs/operations.md](docs/operations.md) for the full runbook.

### Export and import (switching databases)

```sh
# 1. On the old instance (can stay running; the export is a consistent snapshot)
docker exec wowcal /wowcal export --out /data/export.zip

# 2. Point the instance at the new database and create the schema
#    (DB_DRIVER/DB_DSN set to the new database)
docker compose run --rm wowcal migrate

# 3. Import into the new, empty database
docker compose run --rm wowcal import --in /data/export.zip
```

The archive holds one JSON-lines file per table, the attachment blobs, themes
and logo, and a manifest with row counts and SHA-256 checksums. It does
**not** include `sessions` (everyone signs in again, which is the safe thing
after a move) or `change_log` (the 24-hour live-update replay buffer; its
sequence number carries over so open browsers resync cleanly). Import refuses
a non-empty database, checks every file's checksum and rejects unsafe paths,
and inserts all rows in one transaction, so a failed import leaves nothing
half-done.

## Upgrading

1. Read the release notes, especially for major versions.
2. Take a backup (`wowcal backup`, plus `pg_dump`/`mysqldump` if you use
   them).
3. Pull the new image and restart: `docker compose pull && docker compose up -d`.
   Migrations apply automatically at startup, and `/readyz` turns green when
   they are done.

The `:v0` tag follows the latest 0.x release, and `:v0.1` follows patch releases
of 0.1. Downgrades are not supported once a newer migration has run, so restore
the backup instead. Release images are signed. See [SECURITY.md](SECURITY.md)
for how to verify them.

## Security model

- **Authentication** is Discord's OAuth2 (Authorization Code + PKCE). The app
  asks for `identify` and `guilds.members.read` only: it learns who you are and
  your membership of the one configured server, not your email, your other
  servers or your messages.
- **Admin logins** are the exception: a username and password, stored as an
  argon2id hash. None exists until you create one; anyone can create the first
  while the calendar has no admin. Sign-in attempts are limited
  per IP address, answers don't reveal whether a username exists, and sessions
  end after 7 days. Officers can't manage them, and resetting a password takes
  access to the server.
- **Battle.net tokens** are used once to read the character list and not stored.
- **Membership is checked again** every `DISCORD_RECHECK_INTERVAL`, so leaving
  the server ends access. The Discord token this needs is stored encrypted.
- **Visitors get their own endpoints** (`/api/public/*`) that return a separate,
  narrow type: run type, destination, name and time. Rosters, notes, meeting
  points, comments, files, tags and the raid leader's name are not in it.
- **Sessions** are server-side, with a random 256-bit ID stored only as a
  SHA-256 hash, sent in an `HttpOnly`, `Secure`, `SameSite=Lax` cookie. Admins
  can revoke them instantly.
- **Authorization** lives in one package (`internal/authz`) as pure functions,
  called by every handler and tested over every role × ownership × action
  combination on every supported database. The UI only hides what the
  server's `permissions` object denies.
- **CSRF:** a double-submit token on every non-GET request, plus an `Origin`
  check.
- **Headers:** a strict CSP (`script-src 'self'`, `frame-ancestors 'none'`),
  HSTS on https, `nosniff`, `Referrer-Policy: same-origin`.
- **Attachments:** size capped while streaming, type detected from magic bytes
  and checked against an allow-list, images re-encoded with metadata stripped,
  and everything served with `Content-Security-Policy: sandbox` and as a
  download, except re-encoded images. Optional ClamAV scanning.
- **Rate limits** apply to writes, uploads `/auth/*` and the public
  endpoints.
- **Supply chain:** pinned dependencies and actions, `govulncheck` and
  `npm audit` in CI, Renovate, and signed multi-arch images with an SBOM and
  provenance.
- **Privacy:** no telemetry. WoW Calendar stores only what Discord sends (ID,
  names, avatar, mapped roles) and what members enter.

Please report vulnerabilities privately. See [SECURITY.md](SECURITY.md).

## Development

Requirements: Go (version in `go.mod`), Node.js 22+, and Docker for the
PostgreSQL/MySQL tests.

```sh
make dev            # mock Discord (its channels: localhost:9999/channels) + Go server (:8080) + Vite (:5173), hot reload
                    # open http://localhost:5173 and sign in as a test user;
                    # Alice is an officer and can change the others' roles
make test           # Go tests on SQLite with -race, plus web unit tests
make test-all-dbs   # Go tests on SQLite, PostgreSQL and MySQL (testcontainers)
make lint           # gofmt, go vet, staticcheck, eslint, tsc
make vuln           # govulncheck + npm audit
make build          # web app, then bin/wowcal with the app embedded
make image          # multi-arch container image via docker buildx
```

The Playwright end-to-end tests (`cd web && npm run test:e2e`) start the mock
Discord and the server themselves. API details for frontend work are in
[docs/api.md](docs/api.md), operations in
[docs/operations.md](docs/operations.md), and design decisions in
[docs/decisions.md](docs/decisions.md). To contribute, start with
[CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE) © 2026 WoW Calendar contributors.

The simple talent spec and profession icons (`web/src/lib/specs.ts` and
`web/src/lib/professions.ts`) are by Lorc, Delapouite and
contributors of [game-icons.net](https://game-icons.net), under
[CC BY 3.0](https://creativecommons.org/licenses/by/3.0/).

The pictures in `icons/` and `web/src/data/icons/` are artwork from World of Warcraft,
© Blizzard Entertainment, and aren't covered by the MIT license.

The font Friz Quadrata (`web/src/fonts/wow-font.otf`) is © Adobe Systems
Incorporated. It is licensed for this project and isn't covered by the MIT
license: to run your own site with it, get a license or delete the file.
