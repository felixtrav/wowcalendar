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

// Importing characters: a signed-in member approves the calendar on
// Battle.net, which then lists the World of Warcraft: Forever characters of
// their account. The token is used once, right away, and never stored.
//
// Blizzard has not documented Forever's API. The "profile-forever-{region}"
// namespace and the surname field are what players found and what community
// clients such as @blizzard-api/wow-forever use, so this may need adjusting
// if Blizzard changes them.

const battleNetURL = "https://oauth.battle.net"

// BattleNetConfig turns the import on when ClientID is set.
type BattleNetConfig struct {
	ClientID, ClientSecret string
	// URL replaces Blizzard's servers in development and tests.
	URL string
}

// ImportedCharacter is one character of the member's Battle.net account.
type ImportedCharacter struct {
	ExternalID string // region and Blizzard's ID
	Name       string // "First Surname"
	Class      string // one of wow.Classes
	Level      int
	Race       string
	Faction    string // alliance, horde or empty
}

// CharacterImporter stores what a member's account holds.
type CharacterImporter interface {
	// GameRegion is us, eu, kr or tw. Officers can change it at any time.
	GameRegion(ctx context.Context) (string, error)
	// ImportCharacters returns ErrAccountTaken if the Battle.net account is another member's.
	ImportCharacters(ctx context.Context, userID string, from ImportedAccount) (int, error)
}

// ImportedAccount is what Battle.net says about the account that approved the import.
type ImportedAccount struct {
	ID         string // Blizzard's account ID; empty if it didn't say
	Characters []ImportedCharacter
}

// ErrAccountTaken: a Battle.net account can only be used by one member.
var ErrAccountTaken = errors.New("this Battle.net account belongs to another member")

type battleNet struct {
	oauth *oauth2.Config
	url   string // replaces Blizzard's API when set
	http  *http.Client
}

func newBattleNet(cfg Config) *battleNet {
	b := cfg.BattleNet
	if b.ClientID == "" {
		return nil
	}
	login := battleNetURL
	if b.URL != "" {
		login = b.URL
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	return &battleNet{url: b.URL, http: hc, oauth: &oauth2.Config{
		ClientID: b.ClientID, ClientSecret: b.ClientSecret, Scopes: []string{"wow.profile"},
		RedirectURL: cfg.AppURL.String() + "/auth/battlenet/callback",
		Endpoint:    oauth2.Endpoint{AuthURL: login + "/authorize", TokenURL: login + "/token", AuthStyle: oauth2.AuthStyleInHeader},
	}}
}

// classIDs are Blizzard's playable class IDs, the same in every version of
// the game.
var classIDs = map[int]string{1: "warrior", 2: "paladin", 3: "hunter", 4: "rogue", 5: "priest", 7: "shaman", 8: "mage", 9: "warlock", 11: "druid"}

// characters lists the token owner's Forever characters in a region.
func (b *battleNet) characters(ctx context.Context, token, region string) (out ImportedAccount, err error) {
	api := b.url
	if api == "" {
		api = "https://" + region + ".api.blizzard.com"
	}
	q := url.Values{"namespace": {"profile-forever-" + region}, "locale": {"en_US"}}
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, api+"/profile/user/wow?"+q.Encode(), nil)
	if err != nil {
		return out, err
	}
	r.Header.Set("Authorization", "Bearer "+token)
	resp, err := b.http.Do(r)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return out, nil // an account that never played Forever
	}
	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("blizzard answered %d", resp.StatusCode)
	}
	type named struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	var body struct {
		ID       int64 `json:"id"` // of the Battle.net account; those in wow_accounts are its game licenses
		Accounts []struct {
			Characters []struct {
				ID      int64  `json:"id"`
				Name    string `json:"name"`
				Surname string `json:"surname"`
				Level   int    `json:"level"`
				Class   named  `json:"playable_class"`
				Race    named  `json:"playable_race"`
				Faction struct {
					Type string `json:"type"`
				} `json:"faction"`
			} `json:"characters"`
		} `json:"wow_accounts"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&body); err != nil {
		return out, fmt.Errorf("reading Blizzard's answer: %w", err)
	}
	if body.ID != 0 {
		out.ID = strconv.FormatInt(body.ID, 10)
	}
	for _, acc := range body.Accounts {
		for _, c := range acc.Characters {
			class, ok := classIDs[c.Class.ID]
			if !ok || c.ID == 0 {
				continue
			}
			f := strings.ToLower(c.Faction.Type)
			if f != "alliance" && f != "horde" {
				f = ""
			}
			out.Characters = append(out.Characters, ImportedCharacter{
				ExternalID: region + "-" + strconv.FormatInt(c.ID, 10), Name: strings.TrimSpace(c.Name + " " + c.Surname),
				Class: class, Level: c.Level, Race: c.Race.Name, Faction: f,
			})
		}
	}
	return out, nil
}

// ImportsCharacters reports whether Battle.net is configured.
func (s *Service) ImportsCharacters() bool { return s.battlenet != nil }

const importCookie = "wowcal_import"

type importState struct {
	State string `json:"s"`
	// Session ties the flow to the member who started it.
	Session string `json:"u"`
}

func (s *Service) importDone(w http.ResponseWriter, r *http.Request, outcome string) {
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, "/characters?import="+url.QueryEscape(outcome), http.StatusFound)
}

func (s *Service) setImportCookie(w http.ResponseWriter, v string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: importCookie, Value: v, Path: "/auth/battlenet/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode})
}

// BattleNetLogin sends a signed-in member to Battle.net to approve the import.
func (s *Service) BattleNetLogin(w http.ResponseWriter, r *http.Request) {
	p := FromContext(r.Context())
	if s.battlenet == nil || p == nil || p.User.Local() {
		http.Redirect(w, r, "/characters", http.StatusFound)
		return
	}
	st := importState{State: randomToken(24), Session: p.Session.ID}
	v, err := seal(s.imports, st, flowTTL)
	if err != nil {
		s.importDone(w, r, "failed")
		return
	}
	s.setImportCookie(w, v, int(flowTTL.Seconds()))
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, s.battlenet.oauth.AuthCodeURL(st.State), http.StatusFound)
}

// BattleNetCallback finishes the import and returns to the characters page,
// with the number imported or what went wrong in ?import=.
func (s *Service) BattleNetCallback(w http.ResponseWriter, r *http.Request) {
	p := FromContext(r.Context())
	c, err := r.Cookie(importCookie)
	s.setImportCookie(w, "", -1)
	if s.battlenet == nil || p == nil || err != nil {
		s.importDone(w, r, "expired")
		return
	}
	st, err := open[importState](s.imports, c.Value)
	q := r.URL.Query()
	if err != nil || st.Session != p.Session.ID || !macEqual(q.Get("state"), st.State) {
		s.importDone(w, r, "expired")
		return
	}
	if q.Get("error") != "" {
		s.importDone(w, r, "cancelled")
		return
	}
	ctx, cancel := context.WithTimeout(context.WithValue(r.Context(), oauth2.HTTPClient, s.battlenet.http), 20*time.Second)
	defer cancel()
	n, err := s.importCharacters(ctx, p.User.ID, q.Get("code"))
	if errors.Is(err, ErrAccountTaken) {
		s.importDone(w, r, "taken")
		return
	}
	if err != nil {
		s.log.WarnContext(ctx, "importing characters failed", "user", p.User.ID, "err", err)
		s.importDone(w, r, "failed")
		return
	}
	s.importDone(w, r, strconv.Itoa(n))
}

func (s *Service) importCharacters(ctx context.Context, userID, code string) (int, error) {
	if s.cfg.Characters == nil {
		return 0, errors.New("no importer configured")
	}
	region, err := s.cfg.Characters.GameRegion(ctx)
	if err != nil {
		return 0, err
	}
	tok, err := s.battlenet.oauth.Exchange(ctx, code)
	if err != nil {
		return 0, err
	}
	account, err := s.battlenet.characters(ctx, tok.AccessToken, region)
	if err != nil {
		return 0, err
	}
	return s.cfg.Characters.ImportCharacters(ctx, userID, account)
}
