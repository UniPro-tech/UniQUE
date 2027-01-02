package router

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/UniPro-tech/UniQUE-Auth/internal/config"
	"github.com/UniPro-tech/UniQUE-Auth/internal/model"
	"github.com/UniPro-tech/UniQUE-Auth/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const backupCodeCount = 10

// The Cilium path matcher only checks the length and shape of this ID.
func RequireBackupCodeUserID(c *gin.Context) {
	raw := c.Param("uid")
	if id, err := ulid.ParseStrict(raw); err != nil || id.String() != raw {
		c.AbortWithStatus(http.StatusForbidden)
	}
}

type backupCodesStatusResponse struct {
	RemainingCount int64 `json:"remaining_count"`
}

type backupCodesRegenerateResponse struct {
	Codes []string `json:"codes"`
}

type backupCodesAuthenticateRequest struct {
	Username string `json:"username" binding:"required"`
	Code     string `json:"code" binding:"required"`
}

type backupCodesAuthenticateResponse struct {
	SessionJWT string `json:"session_jwt"`
}

func generateBackupCode() (string, error) {
	bytes := make([]byte, 8)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return strings.ToUpper(hex.EncodeToString(bytes[:4]) + "-" + hex.EncodeToString(bytes[4:])), nil
}

func hashBackupCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

func normalizeBackupCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// BackupCodesStatusGet returns the number of unused recovery codes.
func BackupCodesStatusGet(c *gin.Context) {
	userID := c.Param("uid")
	if !requireCurrentUser(c, userID) {
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	var count int64
	if err := db.Table("backup_codes").Where("user_id = ? AND used_at IS NULL", userID).Count(&count).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load backup codes"})
		return
	}
	c.JSON(http.StatusOK, backupCodesStatusResponse{RemainingCount: count})
}

// BackupCodesRegenerate revokes all old codes and issues a new one-time set.
func BackupCodesRegenerate(c *gin.Context) {
	userID := c.Param("uid")
	if !requireApproval(c, userID, "backup") {
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	now := time.Now().UTC()
	codes := make([]string, 0, backupCodeCount)
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("UPDATE backup_codes SET used_at = ?, updated_at = ? WHERE user_id = ? AND used_at IS NULL", now, now, userID).Error; err != nil {
			return err
		}
		for range backupCodeCount {
			code, err := generateBackupCode()
			if err != nil {
				return err
			}
			if err := tx.Exec("INSERT INTO backup_codes (id, user_id, code_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?)", ulid.Make().String(), userID, hashBackupCode(code), now, now).Error; err != nil {
				return err
			}
			codes = append(codes, code)
		}
		return nil
	}); err != nil {
		c.AbortWithError(http.StatusInternalServerError, errors.New("failed to regenerate backup codes"))
		return
	}
	c.JSON(http.StatusOK, backupCodesRegenerateResponse{Codes: codes})
}

// BackupCodesAuthenticate consumes one backup code and creates a normal session.
// A code is deliberately accepted only once, including under concurrent requests.
func BackupCodesAuthenticate(c *gin.Context) {
	var req backupCodesAuthenticateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	c.Header("Cache-Control", "no-store")
	cfg := c.MustGet("config").(*config.Config)
	var sessionJWT string
	if err := db.Transaction(func(tx *gorm.DB) error {
		// Serialize attempts for the same canonical account across all Auth replicas.
		var user model.User
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("custom_id=? AND status='active'", strings.TrimSpace(req.Username)).Take(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		var attempts struct {
			Failures    int
			WindowStart time.Time
		}
		if err := tx.Table("recovery_attempts").Where("user_id=?", user.ID).Scan(&attempts).Error; err != nil {
			return err
		}
		if !attempts.WindowStart.Add(10 * time.Minute).After(now) {
			attempts.Failures = 0
			attempts.WindowStart = now
		}
		if attempts.Failures >= 8 {
			return nil
		}
		result := tx.Exec(
			"UPDATE backup_codes SET used_at = ?, updated_at = ? WHERE user_id = ? AND code_hash = ? AND used_at IS NULL",
			now, now, user.ID, hashBackupCode(normalizeBackupCode(req.Code)),
		)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return tx.Exec(`INSERT INTO recovery_attempts(user_id, failures, window_start) VALUES(?,?,?) ON DUPLICATE KEY UPDATE failures=VALUES(failures), window_start=VALUES(window_start)`, user.ID, attempts.Failures+1, attempts.WindowStart).Error
		}
		session := &model.Session{
			ID:          ulid.Make().String(),
			UserID:      user.ID,
			IPAddress:   c.ClientIP(),
			UserAgent:   c.Request.UserAgent(),
			ExpiresAt:   CalculateSessionExpiry(false),
			LastLoginAt: now,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := tx.Create(session).Error; err != nil {
			return err
		}
		// A backup code is a recovery factor.  It may authorize only replacement
		// authentication methods for a short period, never arbitrary step-up
		// actions.  Keeping this server-side prevents a normal stolen session
		// from claiming recovery privileges.
		if err := tx.Exec("INSERT INTO backup_recovery_sessions(session_id,user_id,expires_at) VALUES(?,?,UTC_TIMESTAMP(6)+INTERVAL 15 MINUTE)", session.ID, user.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM recovery_attempts WHERE user_id=?", user.ID).Error; err != nil {
			return err
		}
		sessionJWT, err = util.GenerateSessionJWT(session.ID, user.ID, session.ExpiresAt, *cfg)
		return err
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "recovery unavailable"})
		return
	}
	if sessionJWT == "" {
		slog.Warn("backup code authentication rejected")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	c.JSON(http.StatusOK, backupCodesAuthenticateResponse{SessionJWT: sessionJWT})
}
