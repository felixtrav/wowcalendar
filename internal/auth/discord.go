package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

// DiscordURL is the real Discord. Only development and tests use another.
const DiscordURL = "https://discord.com"

const discordCDN = "https://cdn.discordapp.com"

// discordScopes: who the user is, and their membership of guilds. The latter
// only answers for the one guild we ask about; it cannot read messages, list
// other members or see an email address.
var discordScopes = []string{"identify", "guilds.members.read"}

// Outcomes of asking Discord about a member.
var (
	// ErrNoGuild means no guild has been set, so nobody can be a member of it.
	ErrNoGuild = errors.New("no guild is set")
	// ErrNotMember means the user is not (or no longer) in the guild.
	ErrNotMember = errors.New("not a member of the guild")
	// ErrNotVerified means they joined but haven't passed membership screening.
	ErrNotVerified = errors.New("membership screening not completed")
	// ErrTokenRevoked means Discord no longer honors the user's token.
	ErrTokenRevoked = errors.New("discord access was withdrawn")
)

// rateLimited is Discord's 429 with how long to wait.
type rateLimited struct{ after time.Duration }

func (e rateLimited) Error() string { return "discord rate limit, retry in " + e.after.String() }

// discord talks to the few Discord endpoints sign-in needs.
type discord struct {
	base    string
	guildID func(context.Context) (string, error)
	oauth   *oauth2.Config
	http    *http.Client
}

func newDiscord(cfg Config) *discord {
	base := strings.TrimRight(cfg.DiscordURL, "/")
	if base == "" {
		base = DiscordURL
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	return &discord{base: base, guildID: cfg.GuildID, http: hc, oauth: &oauth2.Config{
		ClientID: cfg.ClientID, ClientSecret: cfg.ClientSecret, Scopes: discordScopes,
		RedirectURL: cfg.AppURL.String() + "/auth/callback",
		Endpoint: oauth2.Endpoint{
			AuthURL: base + "/oauth2/authorize", TokenURL: base + "/api/oauth2/token", AuthStyle: oauth2.AuthStyleInHeader,
		},
	}}
}

type discordUser struct {
	ID         string `json:"id"`
	Username   string `json:"username"`
	GlobalName string `json:"global_name"`
	Avatar     string `json:"avatar"`
}

type discordMember struct {
	User    *discordUser `json:"user"`
	Nick    string       `json:"nick"`
	Avatar  string       `json:"avatar"`
	Pending bool         `json:"pending"`
}

// get fetches an API resource as the user the token belongs to.
func (d *discord) get(ctx context.Context, token, path string, out any) (int, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, d.base+"/api/v10"+path, nil)
	if err != nil {
		return 0, err
	}
	r.Header.Set("Authorization", "Bearer "+token)
	// Discord's required format; it blocks clients without one.
	r.Header.Set("User-Agent", "DiscordBot (self-hosted, 1.0)")
	resp, err := d.http.Do(r)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body := io.LimitReader(resp.Body, 1<<20)
	switch resp.StatusCode {
	case http.StatusOK:
		return resp.StatusCode, json.NewDecoder(body).Decode(out)
	case http.StatusTooManyRequests:
		after := 5 * time.Second
		if s, err := strconv.ParseFloat(resp.Header.Get("Retry-After"), 64); err == nil && s > 0 {
			after = time.Duration(s * float64(time.Second))
		}
		return resp.StatusCode, rateLimited{after}
	case http.StatusUnauthorized:
		return resp.StatusCode, ErrTokenRevoked
	}
	_, _ = io.Copy(io.Discard, body)
	return resp.StatusCode, fmt.Errorf("discord answered %d for %s", resp.StatusCode, path)
}

// identity reads the token owner's membership of the guild.
func (d *discord) identity(ctx context.Context, token string) (Identity, error) {
	guildID, err := d.guildID(ctx)
	if err != nil {
		return Identity{}, err
	}
	if guildID == "" {
		return Identity{}, ErrNoGuild
	}
	var m discordMember
	status, err := d.get(ctx, token, "/users/@me/guilds/"+url.PathEscape(guildID)+"/member", &m)
	// The docs don't say which error a non-member gets, so take both of
	// Discord's "you can't see that guild" answers. Anything else, such as an
	// outage, must not be mistaken for having left.
	if status == http.StatusNotFound || status == http.StatusForbidden {
		return Identity{}, ErrNotMember
	}
	if err != nil {
		return Identity{}, err
	}
	if m.Pending {
		return Identity{}, ErrNotVerified
	}
	if m.User == nil || m.User.ID == "" { // documented as optional
		m.User = &discordUser{}
		if _, err := d.get(ctx, token, "/users/@me", m.User); err != nil {
			return Identity{}, err
		}
	}
	if !isSnowflake(m.User.ID) {
		return Identity{}, errors.New("discord sent no usable user id")
	}
	id := Identity{DiscordID: m.User.ID, Username: m.User.Username, Name: m.User.Username, AvatarURL: d.avatar(guildID, m)}
	if m.User.GlobalName != "" {
		id.Name = m.User.GlobalName
	}
	if m.Nick != "" {
		id.Name = m.Nick
	}
	return id, nil
}

func isSnowflake(s string) bool {
	_, err := strconv.ParseUint(s, 10, 64)
	return err == nil
}

// avatar prefers the guild avatar, then the user's, then Discord's default.
func (d *discord) avatar(guildID string, m discordMember) string {
	esc := url.PathEscape
	switch {
	case m.Avatar != "":
		return discordCDN + "/guilds/" + esc(guildID) + "/users/" + m.User.ID + "/avatars/" + esc(m.Avatar) + ".png?size=64"
	case m.User.Avatar != "":
		return discordCDN + "/avatars/" + m.User.ID + "/" + esc(m.User.Avatar) + ".png?size=64"
	}
	n, _ := strconv.ParseUint(m.User.ID, 10, 64)
	return discordCDN + "/embed/avatars/" + strconv.FormatUint((n>>22)%6, 10) + ".png"
}
