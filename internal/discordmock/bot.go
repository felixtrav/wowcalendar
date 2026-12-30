package discordmock

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// BotToken is what the mock's bot authenticates with.
const BotToken = "mock-bot"

// Channels of the mock guild. The bot can't see ChannelOfficers.
const (
	ChannelRaids    = "500000000000000002"
	ChannelDungeons = "500000000000000003"
	ChannelOfficers = "500000000000000004"

	botID = "400000000000000001"
)

// Message is one the bot posted, as Discord has it now.
type Message struct {
	ID        string          `json:"id"`
	ChannelID string          `json:"channel_id"`
	Edits     int             `json:"edits"`
	Body      json.RawMessage `json:"body"`
}

type bot struct {
	interactions string
	messages     []Message
	sent         map[string]Message // by nonce, also ones deleted since
	file         string
	lastID       int64
	emoji        map[string]mockEmoji // by ID
}

type mockEmoji struct {
	name  string
	image []byte
}

// key signs interactions; anyone may know it, as with everything here.
var key = ed25519.NewKeyFromSeed(func() []byte { s := sha256.Sum256([]byte("mock discord")); return s[:] }())

//go:embed channels.html
var channelsPage []byte

func (s *Server) botRoutes() {
	s.mux.HandleFunc("GET /api/v10/applications/@me", s.asBot(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, 200, map[string]any{"id": s.clientID, "verify_key": hex.EncodeToString(key.Public().(ed25519.PublicKey)), "interactions_endpoint_url": s.bot.interactions})
	}))
	s.mux.HandleFunc("GET /api/v10/guilds/{guild}/members/{user}", s.asBot(s.inGuild(func() any {
		return map[string]any{"roles": []string{}}
	})))
	s.mux.HandleFunc("GET /api/v10/guilds/{guild}/roles", s.asBot(s.inGuild(func() any {
		return []any{map[string]any{"id": GuildID, "name": "@everyone", "permissions": strconv.Itoa(1<<10 | 1<<11 | 1<<14)}}
	})))
	s.mux.HandleFunc("GET /api/v10/guilds/{guild}/channels", s.asBot(s.inGuild(func() any {
		ch := func(id, name string, typ, position int, parent any, overwrites ...any) any {
			if overwrites == nil {
				overwrites = []any{}
			}
			return map[string]any{"id": id, "name": name, "type": typ, "position": position, "parent_id": parent, "permission_overwrites": overwrites}
		}
		const category = "500000000000000001"
		return []any{
			ch(ChannelDungeons, "dungeons", 0, 2, category),
			ch(category, "Runs", 4, 0, nil),
			ch(ChannelRaids, "raids", 0, 1, category),
			ch(ChannelOfficers, "officers", 0, 0, nil, map[string]any{"id": GuildID, "type": 0, "allow": "0", "deny": "1024"}),
			ch("500000000000000005", "Raid voice", 2, 3, category),
		}
	})))
	s.mux.HandleFunc("GET /api/v10/applications/{app}/emojis", s.asBot(func(w http.ResponseWriter, _ *http.Request) {
		items := []any{}
		for id, e := range s.bot.emoji {
			items = append(items, map[string]any{"id": id, "name": e.name})
		}
		writeJSON(w, 200, map[string]any{"items": items})
	}))
	s.mux.HandleFunc("POST /api/v10/applications/{app}/emojis", s.asBot(s.addEmoji))
	s.mux.HandleFunc("GET /emojis/{id}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		image := s.bot.emoji[r.PathValue("id")].image
		w.Header().Set("Content-Type", http.DetectContentType(image))
		_, _ = w.Write(image)
	})
	s.mux.HandleFunc("POST /api/v10/channels/{channel}/messages", s.asBot(s.post))
	s.mux.HandleFunc("PATCH /api/v10/channels/{channel}/messages/{message}", s.asBot(s.edit))
	s.mux.HandleFunc("DELETE /api/v10/channels/{channel}/messages/{message}", s.asBot(func(w http.ResponseWriter, r *http.Request) {
		if i := s.find(w, r); i >= 0 {
			s.bot.messages = slices.Delete(s.bot.messages, i, i+1)
			s.save()
			w.WriteHeader(http.StatusNoContent)
		}
	}))

	// What Discord's app would do: show the channels and press buttons.
	s.mux.HandleFunc("GET /channels", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(channelsPage)
	})
	s.mux.HandleFunc("GET /mock/messages", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, s.Messages()) })
	s.mux.HandleFunc("POST /mock/press", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			User, Message, ID string
			Values            []string
		}
		// Only this page may press buttons, not any site open in the browser.
		if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(r.Body).Decode(&in) != nil {
			http.Error(w, "send JSON", http.StatusBadRequest)
			return
		}
		status, body, err := s.Press(r.Context(), in.User, in.Message, in.ID, in.Values...)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
	})
}

// SetInteractionsURL sets where button presses are sent.
func (s *Server) SetInteractionsURL(url string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bot.interactions = url
}

// KeepIn saves messages to a file and loads what is in it, so that they
// outlive a restart as they do on Discord.
func (s *Server) KeepIn(file string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(data, &s.bot.messages)
	} else if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	s.bot.file = file
	return err
}

func (s *Server) save() {
	if s.bot.file == "" {
		return
	}
	data, err := json.Marshal(s.bot.messages)
	if err == nil {
		err = os.WriteFile(s.bot.file, data, 0o600)
	}
	if err != nil {
		log.Printf("mockdiscord: saving messages: %v", err)
	}
}

// Messages lists what is in the channels.
func (s *Server) Messages() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Message{}, s.bot.messages...)
}

// DeleteMessage deletes a message, as a moderator would.
func (s *Server) DeleteMessage(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bot.messages = slices.DeleteFunc(s.bot.messages, func(m Message) bool { return m.ID == id })
}

// Press presses a button or, with values, chooses from a dropdown of a message.
func (s *Server) Press(ctx context.Context, user, message, customID string, values ...string) (int, []byte, error) {
	s.mu.Lock()
	m, ok := s.members[user]
	s.mu.Unlock()
	if !ok {
		return 0, nil, fmt.Errorf("no user %q", user)
	}
	component := 2
	if len(values) > 0 {
		component = 3
	}
	body, err := json.Marshal(map[string]any{
		"type": 3, "id": "1", "token": "mock", "guild_id": GuildID, "member": map[string]any{"user": userJSON(m)},
		"data": map[string]any{"custom_id": customID, "component_type": component, "values": values}, "message": map[string]any{"id": message},
	})
	if err != nil {
		return 0, nil, err
	}
	return s.Interact(ctx, body, func(sig []byte) []byte { return sig })
}

// Interact sends a signed interaction; tamper can break the signature.
func (s *Server) Interact(ctx context.Context, body []byte, tamper func(sig []byte) []byte) (int, []byte, error) {
	s.mu.Lock()
	to := s.bot.interactions
	s.mu.Unlock()
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, to, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Signature-Timestamp", ts)
	r.Header.Set("X-Signature-Ed25519", hex.EncodeToString(tamper(ed25519.Sign(key, append([]byte(ts), body...)))))
	// Discord gives up after three seconds.
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(r)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	return resp.StatusCode, out, err
}

// asBot answers only requests with the bot's token.
func (s *Server) asBot(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		switch {
		case s.down:
			writeJSON(w, 503, map[string]any{"message": "Service Unavailable", "code": 0})
		case r.Header.Get("Authorization") != "Bot "+BotToken:
			writeJSON(w, 401, map[string]any{"message": "401: Unauthorized", "code": 0})
		default:
			next(w, r)
		}
	}
}

func (s *Server) inGuild(answer func() any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("guild") != GuildID {
			writeJSON(w, 404, map[string]any{"message": "Unknown Guild", "code": 10004})
			return
		}
		writeJSON(w, 200, answer())
	}
}

func (s *Server) post(w http.ResponseWriter, r *http.Request) {
	channel := r.PathValue("channel")
	if channel != ChannelRaids && channel != ChannelDungeons {
		writeJSON(w, 403, map[string]any{"message": "Missing Access", "code": 50001})
		return
	}
	body, nonce, ok := readMessage(w, r)
	if !ok {
		return
	}
	if m, again := s.bot.sent[nonce]; again && nonce != "" {
		writeJSON(w, 200, m)
		return
	}
	// By the clock, so that IDs aren't used again after a restart.
	s.bot.lastID = max(s.bot.lastID+1, time.Now().UnixMilli())
	m := Message{ID: strconv.FormatInt(600000000000000000+s.bot.lastID, 10), ChannelID: channel, Body: body}
	s.bot.messages = append(s.bot.messages, m)
	if s.bot.sent == nil {
		s.bot.sent = map[string]Message{}
	}
	s.bot.sent[nonce] = m
	s.save()
	writeJSON(w, 200, m)
}

func (s *Server) addEmoji(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Image string }
	err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in)
	mediaType, data, isImage := strings.Cut(strings.TrimPrefix(in.Image, "data:"), ";base64,")
	isImage = isImage && (mediaType == "image/png" || mediaType == "image/jpeg")
	image, notBase64 := base64.StdEncoding.DecodeString(data)
	if err != nil || !isImage || notBase64 != nil || len(image) > 256<<10 || len(in.Name) < 2 || len(in.Name) > 32 {
		writeJSON(w, 400, map[string]any{"message": "Invalid Form Body", "code": 50035})
		return
	}
	// The same name gets the same ID, so saved messages still fit after a restart.
	h := fnv.New32a()
	_, _ = h.Write([]byte(in.Name))
	id := strconv.FormatInt(700000000000000000+int64(h.Sum32()), 10)
	if s.bot.emoji == nil {
		s.bot.emoji = map[string]mockEmoji{}
	}
	s.bot.emoji[id] = mockEmoji{in.Name, image}
	writeJSON(w, 201, map[string]any{"id": id, "name": in.Name})
}

func (s *Server) edit(w http.ResponseWriter, r *http.Request) {
	i := s.find(w, r)
	if i < 0 {
		return
	}
	if body, _, ok := readMessage(w, r); ok {
		s.bot.messages[i].Body = body
		s.bot.messages[i].Edits++
		s.save()
		writeJSON(w, 200, s.bot.messages[i])
	}
}

func (s *Server) find(w http.ResponseWriter, r *http.Request) int {
	i := slices.IndexFunc(s.bot.messages, func(m Message) bool {
		return m.ID == r.PathValue("message") && m.ChannelID == r.PathValue("channel")
	})
	if i < 0 {
		writeJSON(w, 404, map[string]any{"message": "Unknown Message", "code": 10008})
	}
	return i
}

// readMessage reads a message and refuses ones over the limits of
// https://docs.discord.com/developers/resources/message#embed-object-embed-limits
func readMessage(w http.ResponseWriter, r *http.Request) (json.RawMessage, string, bool) {
	data, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	var m struct {
		Nonce string `json:"nonce"`
	}
	problem := CheckMessage(data)
	if err := json.Unmarshal(data, &m); err != nil {
		problem = err.Error()
	}
	if len(m.Nonce) > 25 {
		problem = "nonce is too long"
	}
	if problem != "" {
		writeJSON(w, 400, map[string]any{"message": "Invalid Form Body: " + problem, "code": 50035})
		return nil, "", false
	}
	return data, m.Nonce, true
}

// CheckMessage applies Discord's limits to a message or the data of a
// response; it returns "" when all is well.
func CheckMessage(data []byte) string {
	type part struct {
		Type       int
		Label, URL string
		CustomID   string `json:"custom_id"`
		Components []part
		Options    []struct{ Label, Value, Description string }
	}
	var m struct {
		Content string
		Embeds  []struct {
			Title, Description string
			Fields             []struct{ Name, Value string }
		}
		Components []part
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return err.Error()
	}
	size := func(s string) int { return len([]rune(s)) }
	if size(m.Content) > 2000 || (m.Content == "" && len(m.Embeds) == 0) {
		return "content"
	}
	total := 0
	for _, e := range m.Embeds {
		total += size(e.Title) + size(e.Description)
		if size(e.Title) > 256 || size(e.Description) > 4096 || len(e.Fields) > 25 {
			return "embed"
		}
		for _, f := range e.Fields {
			total += size(f.Name) + size(f.Value)
			if f.Name == "" || size(f.Name) > 256 || f.Value == "" || size(f.Value) > 1024 {
				return "embed field"
			}
		}
	}
	if total > 6000 {
		return "embeds are too long"
	}
	ids := map[string]bool{}
	if len(m.Components) > 5 {
		return "too many rows"
	}
	for _, row := range m.Components {
		if row.Type != 1 || len(row.Components) == 0 || len(row.Components) > 5 {
			return "action row"
		}
		for _, c := range row.Components {
			switch {
			case c.URL != "" && (c.CustomID != "" || size(c.URL) > 512), c.URL == "" && (c.CustomID == "" || size(c.CustomID) > 100 || ids[c.CustomID]):
				return "custom_id " + c.CustomID
			case c.Type == 2 && (c.Label == "" || size(c.Label) > 80):
				return "button label"
			case c.Type == 3 && (len(row.Components) > 1 || len(c.Options) == 0 || len(c.Options) > 25):
				return "select options"
			}
			ids[c.CustomID] = c.URL == ""
			for _, o := range c.Options {
				if o.Label == "" || size(o.Label) > 100 || o.Value == "" || size(o.Value) > 100 || size(o.Description) > 100 {
					return "select option"
				}
			}
		}
	}
	return ""
}
