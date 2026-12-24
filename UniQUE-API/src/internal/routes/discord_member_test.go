package routes

import (
	"encoding/base64"
	"github.com/golang-jwt/jwt/v5"
	"testing"
	"time"
)

func TestDiscordProfileServiceAuthorization(t *testing.T) {
	key := []byte("test-only-key-for-profile-lookup-32")
	t.Setenv("DISCORD_LOOKUP_KEY", base64.StdEncoding.EncodeToString(key))
	now := time.Now()
	claims := jwt.RegisteredClaims{Issuer: "unique-discord", Audience: jwt.ClaimStrings{"unique-api:discord-member"}, Subject: "42", IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(time.Second * 30))}
	sign := func(c jwt.RegisteredClaims) string {
		s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + s
	}
	h := sign(claims)
	if !discordLookupAuthorized(h, "42") || discordLookupAuthorized(h, "43") || discordLookupAuthorized("", "42") {
		t.Fatal("member scope or service identity not enforced")
	}
	claims.ExpiresAt = jwt.NewNumericDate(now.Add(-time.Minute))
	if discordLookupAuthorized(sign(claims), "42") {
		t.Fatal("expired service grant accepted")
	}
	claims.ExpiresAt = jwt.NewNumericDate(now.Add(time.Hour))
	if discordLookupAuthorized(sign(claims), "42") {
		t.Fatal("long-lived service grant accepted")
	}
	t.Setenv("DISCORD_LOOKUP_KEY", "")
	if discordLookupAuthorized(h, "42") {
		t.Fatal("lookup allowed without configuration")
	}
}
