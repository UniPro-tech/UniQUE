package uniqueapi

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/UniPro-tech/UniQUE/Discord/internal"
	"github.com/disgoorg/snowflake/v2"
	"github.com/golang-jwt/jwt/v5"
)

type UserDTO struct {
	ID          string `json:"id"`
	CustomID    string `json:"custom_id"`
	DisplayName string `json:"display_name"`
}

func GetUserInfo(ctx *internal.BotContext, userID snowflake.ID) (*UserDTO, error) {
	key, err := base64.StdEncoding.DecodeString(os.Getenv("DISCORD_LOOKUP_KEY"))
	if err != nil || len(key) < 32 {
		return nil, errors.New("Discord profile lookup key is not configured")
	}
	now := time.Now()
	target := userID.String()
	claims := jwt.RegisteredClaims{Issuer: "unique-discord", Audience: jwt.ClaimStrings{"unique-api:discord-member"}, Subject: target, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(30 * time.Second))}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(ctx.Config.UniqueAPIBaseURL, "/")+"/internal/services/discord/member-profile/"+target, nil)
	if err != nil {
		return nil, err
	}
	host := req.URL.Hostname()
	loopback := strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
	// The chart routes this exact Service through Cilium. Never proxy its bearer token.
	internalAPI := strings.TrimRight(ctx.Config.UniqueAPIBaseURL, "/") == "http://api"
	if req.URL.Scheme != "https" && (req.URL.Scheme != "http" || !(loopback || internalAPI)) {
		return nil, errors.New("Discord profile lookup requires HTTPS outside loopback or http://api")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	requestID, traceID := newID(16), newID(16)
	setCorrelation(req, requestID, traceID)
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if internalAPI {
		client.Transport = &http.Transport{DisableKeepAlives: true}
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	slog.Debug("unique_api_response", slog.String("operation", "discord_member_profile"), slog.Int("status", res.StatusCode), slog.String("request_id", requestID), slog.String("trace_id", traceID))
	if res.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Discord profile lookup: HTTP %d", res.StatusCode)
	}
	var member UserDTO
	if err = json.NewDecoder(res.Body).Decode(&member); err != nil {
		return nil, err
	}
	return &member, nil
}

func newID(size int) string {
	buffer := make([]byte, size)
	if _, err := rand.Read(buffer); err != nil {
		return strings.Repeat("0", size*2)
	}
	return hex.EncodeToString(buffer)
}

func setCorrelation(req *http.Request, requestID, traceID string) {
	req.Header.Set("X-Request-ID", requestID)
	req.Header.Set("X-Trace-ID", traceID)
	req.Header.Set("traceparent", "00-"+traceID+"-"+newID(8)+"-01")
}
