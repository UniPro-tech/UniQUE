package router

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/UniPro-tech/UniQUE-Auth/internal/config"
	"github.com/UniPro-tech/UniQUE-Auth/internal/model"
	"github.com/UniPro-tech/UniQUE-Auth/internal/query"
	"github.com/UniPro-tech/UniQUE-Auth/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AuthenticationRequest struct {
	Username     string `json:"username" binding:"omitempty"`
	Password     string `json:"password" binding:"omitempty"`
	Code         string `json:"code" binding:"omitempty"` // for MFA/TOTP
	MFAChallenge string `json:"mfa_challenge"`
	IPAddress    string `json:"ip_address"`
	UserAgent    string `json:"user_agent"`
	Type         string `json:"type" binding:"required,oneof=password mfa totp"`
	IsRemember   bool   `json:"is_remember" default:"false"`
}

type AuthenticationResponse struct {
	MFAChallenge string   `json:"mfa_challenge,omitempty"`
	SessionJWT   string   `json:"session_jwt" binding:"omitempty"`
	RequireMFA   bool     `json:"require_mfa" binding:"omitempty"`
	MFATypes     []string `json:"mfa_type" binding:"omitempty"` // "totp"
}

// AuthenticationPost godoc
// @Summary authentication endpoint
// @Schemes
// @Description 内部用の認証エンドポイントです。Kubernetes / Istio の認証ポリシーにより外部からのアクセスは制限されています。
// @Tags internal
// @Success 200 {object} AuthenticationResponse "OK"
// @Param request body AuthenticationRequest true "Authentication Request"
// @Accept json
// @Router /internal/authentication [post]
func AuthenticationPost(c *gin.Context) {
	req := AuthenticationRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	dbAny := c.MustGet("db")
	db, ok := dbAny.(*gorm.DB)
	if !ok || db == nil {
		c.AbortWithError(http.StatusInternalServerError, errors.New("database not available"))
		return
	}
	q := query.Use(db)

	switch req.Type {
	case "password":
		req.Username = strings.TrimSpace(req.Username)
		if req.Password == "" || req.Username == "" {
			c.JSON(401, gin.H{"error": "Invalid credentials", "reason": "invalid_credentials"})
			return
		}
		// Handle password authentication
		user, err, reason := passwordAuthentication(q, req.Username, req.Password)
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			return
		}
		if user == nil {
			c.JSON(401, gin.H{"error": "Invalid credentials", "reason": reason})
			return
		}
		var session *model.Session
		var challenge string
		err = db.Transaction(func(tx *gorm.DB) error {
			// Serialize issuance with password changes and passkey-only updates.
			current, err := lockPasswordUser(tx, user.ID)
			if err != nil {
				return err
			}
			if current.PasswordHash != user.PasswordHash {
				return gorm.ErrRecordNotFound
			}
			q := query.Use(tx)
			if current.IsTotpEnabled {
				challenge, err = issueMFAChallenge(q, current.ID, req.IsRemember)
				return err
			}
			now := time.Now().UTC()
			session = &model.Session{
				ID:          ulid.Make().String(),
				UserID:      user.ID,
				IPAddress:   req.IPAddress,
				UserAgent:   req.UserAgent,
				IsRemember:  req.IsRemember,
				ExpiresAt:   CalculateSessionExpiry(req.IsRemember),
				LastLoginAt: now,
				CreatedAt:   now,
				UpdatedAt:   now,
			}
			// セッションの作成（GORMモデルを使用）
			return q.Session.Create(session)
		})
		if errors.Is(err, errPasswordDisabled) {
			c.JSON(401, gin.H{"error": "Password login is disabled", "reason": "passkey_only"})
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(401, gin.H{"error": "Invalid credentials", "reason": "invalid_credentials"})
			return
		}
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			return
		}

		if challenge != "" {
			c.JSON(200, AuthenticationResponse{MFAChallenge: challenge, RequireMFA: true, MFATypes: []string{"totp"}})
			return
		}
		if session == nil || session.ID == "" {
			c.AbortWithError(http.StatusInternalServerError, errors.New("Failed to create session"))
			return
		}

		// Return session ID as a token
		sessionJWT, err := util.GenerateSessionJWT(session.ID, user.ID, session.ExpiresAt, *c.MustGet("config").(*config.Config))
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			return
		}

		ip := req.IPAddress
		if ip == "" {
			ip = c.ClientIP()
		}
		userAgent := req.UserAgent
		if userAgent == "" {
			userAgent = c.Request.UserAgent()
		}

		writeAuditLog(c, "LOGIN", "sessions/"+session.ID, &user.ID, nil, &session.ID, map[string]interface{}{
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"status":     c.Writer.Status(),
			"ip":         ip,
			"user_agent": userAgent,
			"auth_type":  req.Type,
			"remember":   req.IsRemember,
			"session_id": session.ID,
			"user_id":    user.ID,
			"timestamp":  time.Now().UTC(),
		})

		c.JSON(200, AuthenticationResponse{
			SessionJWT: sessionJWT,
		})
	case "totp":
		session, user, sessionJWT, err := completeMFA(db, req, *c.MustGet("config").(*config.Config))
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			return
		}
		if session == nil {
			c.JSON(401, gin.H{"error": "Invalid credentials", "reason": "invalid_credentials"})
			return
		}
		req.IsRemember = session.IsRemember

		ip := req.IPAddress
		if ip == "" {
			ip = c.ClientIP()
		}
		userAgent := req.UserAgent
		if userAgent == "" {
			userAgent = c.Request.UserAgent()
		}

		writeAuditLog(c, "LOGIN", "sessions/"+session.ID, &user.ID, nil, &session.ID, map[string]interface{}{
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"status":     c.Writer.Status(),
			"ip":         ip,
			"user_agent": userAgent,
			"auth_type":  req.Type,
			"remember":   req.IsRemember,
			"session_id": session.ID,
			"user_id":    user.ID,
			"timestamp":  time.Now().UTC(),
		})

		c.JSON(200, AuthenticationResponse{
			SessionJWT: sessionJWT,
		})
	default:
		c.JSON(400, gin.H{"error": "Invalid authentication type"})
	}
}

var errPasswordDisabled = errors.New("password login disabled")

func lockPasswordUser(tx *gorm.DB, uid string) (*model.User, error) {
	var user model.User
	lock := clause.Locking{Strength: "UPDATE"}
	if err := tx.Clauses(lock).Where("id=? AND status='active' AND deleted_at IS NULL", uid).Take(&user).Error; err != nil {
		return nil, err
	}
	var settings struct{ PasskeyOnly bool }
	err := tx.Table("webauthn_user_settings").Clauses(lock).Select("passkey_only").Where("user_id=?", uid).Take(&settings).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if settings.PasskeyOnly {
		return nil, errPasswordDisabled
	}
	return &user, nil
}

func passwordAuthentication(q *query.Query, username, password string) (resuser *model.User, reserr error, reason *string) {
	user, err := q.User.Where(q.User.CustomID.Eq(username), q.User.DeletedAt.IsNull()).First()
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			reason := "invalid_credentials"
			return nil, nil, &reason // user not found is not an error for this function
		}
		return nil, err, nil
	}
	if user == nil {
		reason := "invalid_credentials"
		return nil, nil, &reason
	}
	if user.Status != "active" {
		reason := "user_inactive"
		return nil, nil, &reason
	}
	if ok, err := util.VerifyPassword(password, user.PasswordHash); err != nil || !ok {
		reason := "invalid_credentials"

		// ログインジェクション対策として、ユーザー入力から改行を除去してから記録する
		if err != nil {
			slog.Warn("password_verify_failed",
				slog.String("username", strings.ReplaceAll(strings.ReplaceAll(username, "\n", ""), "\r", "")),
				slog.Any("error", err),
			)
		} else {
			slog.Warn("invalid_credentials", slog.String("username", strings.ReplaceAll(strings.ReplaceAll(username, "\n", ""), "\r", "")))
		}
		return nil, nil, &reason
	}
	return user, nil, nil
}

// CalculateSessionExpiry calculates the session expiry time based on the remember flag.
func CalculateSessionExpiry(remember bool) (expiryTime time.Time) {
	now := time.Now().UTC()
	if remember {
		return now.Add(30 * 24 * time.Hour) // 30 days
	}
	return now.Add(7 * 24 * time.Hour) // 7 days
}
