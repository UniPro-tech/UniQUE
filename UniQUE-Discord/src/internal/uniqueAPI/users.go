package uniqueapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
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
	req.Header.Set("Authorization", "Bearer "+token)
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return nil, nil
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("Discord profile lookup: HTTP %d", res.StatusCode)
	}
	var member UserDTO
	if err = json.NewDecoder(res.Body).Decode(&member); err != nil {
		return nil, err
	}
	return &member, nil
}
