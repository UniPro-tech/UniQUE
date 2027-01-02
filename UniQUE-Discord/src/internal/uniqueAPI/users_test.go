package uniqueapi

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/UniPro-tech/UniQUE/Discord/internal"
)

func TestLookupRejectsOtherHTTPOrigins(t *testing.T) {
	t.Setenv("DISCORD_LOOKUP_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	for _, base := range []string{"http://example.org", "http://api.example.org", "http://api:8080", "http://api@evil.invalid", "http://api/path", "http://api?x=1", "ftp://api"} {
		ctx := &internal.BotContext{Config: &internal.Config{UniqueAPIBaseURL: base}}
		if _, err := GetUserInfo(ctx, 42); err == nil || !strings.Contains(err.Error(), "requires HTTPS") {
			t.Errorf("expected origin rejection for %s, got %v", base, err)
		}
	}
}

func TestLookupLoopbackNoRedirect(t *testing.T) {
	t.Setenv("DISCORD_LOOKUP_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/services/discord/member-profile/42" || !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			t.Error("unexpected request")
		}
		http.Redirect(w, r, "/redirect", http.StatusFound)
	}))
	defer server.Close()
	ctx := &internal.BotContext{Config: &internal.Config{UniqueAPIBaseURL: server.URL}}
	if _, err := GetUserInfo(ctx, 42); err == nil || !strings.Contains(err.Error(), "HTTP 302") {
		t.Fatalf("redirect not rejected: %v", err)
	}
}

// Run against a disposable api Service with Discord ID 42 linked to "test".
func TestLookupInternalService(t *testing.T) {
	if os.Getenv("DISCORD_LOOKUP_INTEGRATION") != "1" {
		t.Skip("requires a local API fixture")
	}
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	ctx := &internal.BotContext{Config: &internal.Config{UniqueAPIBaseURL: "http://api"}}
	member, err := GetUserInfo(ctx, 42)
	if err != nil || member == nil || member.CustomID != "test" {
		t.Fatalf("unexpected profile: %v, error: %v", member, err)
	}
	if m, err := GetUserInfo(ctx, 43); err != nil || m != nil {
		t.Fatalf("unexpected missing profile result: %v, %v", m, err)
	}
	t.Setenv("DISCORD_LOOKUP_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if _, err := GetUserInfo(ctx, 42); err == nil || !strings.Contains(err.Error(), "HTTP 401") {
		t.Fatalf("expected invalid signature rejection: %v", err)
	}
}
