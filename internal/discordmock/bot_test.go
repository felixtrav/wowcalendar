package discordmock

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestMessagesOutliveARestart(t *testing.T) {
	file := filepath.Join(t.TempDir(), "messages.json")
	start := func() *Server {
		s := New("id", "secret")
		if err := s.KeepIn(file); err != nil {
			t.Fatal(err)
		}
		return s
	}
	call := func(s *Server, method, path, content string) {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v10/channels/"+ChannelRaids+"/messages"+path, strings.NewReader(`{"content":"`+content+`"}`))
		r.Header.Set("Authorization", "Bot "+BotToken)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code >= 300 {
			t.Fatalf("%s: %d %s", method, w.Code, w.Body)
		}
	}
	s := start()
	call(s, http.MethodPost, "", "one")
	call(s, http.MethodPost, "", "two")
	first := s.Messages()[0].ID

	s = start()
	call(s, http.MethodPatch, "/"+first, "edited")
	call(s, http.MethodDelete, "/"+s.Messages()[1].ID, "")
	if got := start().Messages(); len(got) != 1 || got[0].ID != first || !strings.Contains(string(got[0].Body), "edited") {
		t.Fatalf("messages: %+v", got)
	}
}
