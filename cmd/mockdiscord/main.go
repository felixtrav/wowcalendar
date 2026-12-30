// Command mockdiscord runs the development-only stand-in for Discord used by
// `make dev` and the Playwright tests. Under /bnet/ it also stands in for
// Battle.net, which members import characters from. Never expose it to a network.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/felixtrav/wow-calendar/internal/battlenetmock"
	"github.com/felixtrav/wow-calendar/internal/discordmock"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	addr := env("MOCKDISCORD_ADDR", "127.0.0.1:9999")
	id, secret := env("MOCKDISCORD_CLIENT_ID", "wowcal"), env("MOCKDISCORD_CLIENT_SECRET", "wowcal-dev-secret")
	h := http.NewServeMux()
	discord := discordmock.New(id, secret)
	// The address the bot's application would have in Discord's developer portal.
	discord.SetInteractionsURL(env("MOCKDISCORD_INTERACTIONS_URL", "http://localhost:8080/api/discord/interactions"))
	if file := env("MOCKDISCORD_MESSAGES", ""); file != "" {
		if err := discord.KeepIn(file); err != nil {
			log.Fatalf("mockdiscord: %s: %v", file, err)
		}
	}
	h.Handle("/", discord)
	h.Handle("/bnet/", http.StripPrefix("/bnet", battlenetmock.New(id, secret)))
	log.Printf("mockdiscord: DEVELOPMENT ONLY, listening on %s", addr)
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
