package routes

import (
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

// This credential is specific to the bot and never accepted as an end-user JWT.
func discordLookupAuthorized(header, target string) bool {
	secret, err := base64.StdEncoding.DecodeString(os.Getenv("DISCORD_LOOKUP_KEY"))
	if err != nil || len(secret) < 32 {
		return false
	}
	raw, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return false
	}
	var claims jwt.RegisteredClaims
	token, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return secret, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("unique-discord"), jwt.WithAudience("unique-api:discord-member"), jwt.WithSubject(target), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	return err == nil && token.Valid && claims.IssuedAt != nil && claims.ExpiresAt != nil && claims.ExpiresAt.After(claims.IssuedAt.Time) && claims.ExpiresAt.Sub(claims.IssuedAt.Time) <= time.Minute
}

type discordMember struct {
	ID          string `json:"id"`
	CustomID    string `json:"custom_id"`
	DisplayName string `json:"display_name"`
}

func discordMemberLookup(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	target := c.Param("discordID")
	if !discordLookupAuthorized(c.GetHeader("Authorization"), target) {
		c.Status(http.StatusUnauthorized)
		return
	}
	n, err := strconv.ParseUint(target, 10, 64)
	if err != nil || n == 0 || strconv.FormatUint(n, 10) != target {
		c.Status(http.StatusBadRequest)
		return
	}
	db := getDB(c)
	if db == nil {
		return
	}
	var profile discordMember
	err = db.Table("external_identities AS e").Select("u.id, u.custom_id, p.display_name").Joins("JOIN users AS u ON u.id=e.user_id").Joins("JOIN profiles AS p ON p.user_id=u.id").Where("e.provider='discord' AND e.external_user_id=? AND e.deleted_at IS NULL AND u.status='active' AND u.deleted_at IS NULL AND p.deleted_at IS NULL", target).Take(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.Status(http.StatusNotFound)
		return
	}
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, profile)
}
