package discordbot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Error codes of Discord's API the bot reacts to.
const (
	codeUnknownChannel = 10003
	codeUnknownMessage = 10008
)

// apiError is an error Discord answered with.
type apiError struct {
	Status  int
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *apiError) Error() string {
	return fmt.Sprintf("discord answered %d: %s (code %d)", e.Status, e.Message, e.Code)
}

func hasCode(err error, codes ...int) bool {
	var e *apiError
	return errors.As(err, &e) && slices.Contains(codes, e.Code)
}

func hasStatus(err error, status int) bool {
	var e *apiError
	return errors.As(err, &e) && e.Status == status
}

// client calls Discord's REST API as the bot.
type client struct {
	base, token string
	http        *http.Client
}

// maxWait is the longest rate limit worth waiting out; the next pass tries again.
const maxWait = 30 * time.Second

func (c *client) do(ctx context.Context, method, path string, in, out any) error {
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
	}
	for try := 0; ; try++ {
		wait, err := c.once(ctx, method, path, body, out)
		if wait == 0 || wait > maxWait || try == 3 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

// once sends one request. wait is set when Discord asks to slow down.
func (c *client) once(ctx context.Context, method, path string, body []byte, out any) (wait time.Duration, err error) {
	r, err := http.NewRequestWithContext(ctx, method, c.base+"/api/v10"+path, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	r.Header.Set("Authorization", "Bot "+c.token)
	// Discord's required format; it blocks clients without one.
	r.Header.Set("User-Agent", "DiscordBot (self-hosted, 1.0)")
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(r)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return 0, err
	}
	if resp.StatusCode < 300 {
		if out == nil {
			return 0, nil
		}
		return 0, json.Unmarshal(data, out)
	}
	e := &apiError{Status: resp.StatusCode}
	_ = json.Unmarshal(data, e) // proxies in between don't answer with JSON
	if resp.StatusCode == http.StatusTooManyRequests {
		wait = 5 * time.Second
		if s, err := strconv.ParseFloat(resp.Header.Get("Retry-After"), 64); err == nil && s >= 0 {
			wait = time.Duration(s*float64(time.Second)) + 100*time.Millisecond
		}
	}
	return wait, e
}

// application is the bot's own entry in Discord's developer portal.
type application struct {
	ID              string `json:"id"`
	VerifyKey       string `json:"verify_key"`
	InteractionsURL string `json:"interactions_endpoint_url"`
}

type channel struct {
	ID         string      `json:"id"`
	Type       int         `json:"type"`
	Name       string      `json:"name"`
	Position   int         `json:"position"`
	ParentID   string      `json:"parent_id"`
	Overwrites []overwrite `json:"permission_overwrites"`
}

type overwrite struct {
	ID    string     `json:"id"`
	Allow permission `json:"allow"`
	Deny  permission `json:"deny"`
}

// Channel types: https://docs.discord.com/developers/resources/channel
const (
	channelText         = 0
	channelCategory     = 4
	channelAnnouncement = 5
)

// permission is a bit set, which the API writes as a decimal string.
type permission uint64

func (p *permission) UnmarshalJSON(b []byte) error {
	n, err := strconv.ParseUint(strings.Trim(string(b), `"`), 10, 64)
	*p = permission(n)
	return err
}

const (
	permAdministrator permission = 1 << 3
	permViewChannel   permission = 1 << 10
	permSendMessages  permission = 1 << 11
	permEmbedLinks    permission = 1 << 14

	permPost = permViewChannel | permSendMessages | permEmbedLinks
)

// canPost reports whether a member with these roles can post runs in a channel:
// https://docs.discord.com/developers/topics/permissions#permission-overwrites
func canPost(c channel, guildID, userID string, roles []string, granted map[string]permission) bool {
	perms := granted[guildID] // the @everyone role has the server's ID
	for _, r := range roles {
		perms |= granted[r]
	}
	if perms&permAdministrator != 0 {
		return true
	}
	var allow, deny permission
	for _, o := range c.Overwrites {
		if o.ID == guildID {
			perms = perms&^o.Deny | o.Allow
		}
		if slices.Contains(roles, o.ID) {
			allow |= o.Allow
			deny |= o.Deny
		}
	}
	perms = perms&^deny | allow
	for _, o := range c.Overwrites {
		if o.ID == userID {
			perms = perms&^o.Deny | o.Allow
		}
	}
	return perms&permPost == permPost
}
