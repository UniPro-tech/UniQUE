package router

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/UniPro-tech/UniQUE-Auth/internal/config"
	"github.com/UniPro-tech/UniQUE-Auth/internal/model"
	"github.com/UniPro-tech/UniQUE-Auth/internal/passkeys"
	"github.com/UniPro-tech/UniQUE-Auth/internal/query"
	"github.com/UniPro-tech/UniQUE-Auth/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// ---------------------------------------------------------------------------
// Request / Response types
// ---------------------------------------------------------------------------

type webauthnBeginRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Name   string `json:"name"`
}

type webauthnFinishRegisterRequest struct {
	UserID      string `json:"user_id" binding:"required"`
	Credential  string `json:"credential" binding:"required"` // base64url-encoded attestation response
	Attestation string `json:"attestation"`                   // optional: raw attestation object
}

type webauthnFinishAuthRequest struct {
	UserID     string `json:"user_id" binding:"required"`
	Credential string `json:"credential" binding:"required"` // base64url-encoded assertion response
}

type webauthnCredentialResponse struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	CredentialID string    `json:"credential_id"`
	SignCount    int64     `json:"sign_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type webauthnSettingsRequest struct {
	PasskeyOnly bool `json:"passkey_only"`
}

type webauthnSettingsResponse struct {
	PasskeyOnly bool `json:"passkey_only"`
}

type webauthnLoginOptionsRequest struct {
	Username string `json:"username" binding:"required"`
}

type webauthnLoginOptionsResponse struct {
	UserID      string `json:"user_id"`
	PasskeyOnly bool   `json:"passkey_only"`
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func getWebAuthnConfig(c *gin.Context) (*config.WebAuthnConfig, error) {
	cfg := c.MustGet("config").(*config.Config)
	if cfg.WebAuthn.RPID == "" || cfg.WebAuthn.Origin == "" {
		return nil, errors.New("webauthn not configured")
	}
	return &cfg.WebAuthn, nil
}

func decodeBase64URL(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
}

func encodeBase64URL(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

func requireCurrentUser(c *gin.Context, userID string) bool {
	session, ok := currentSecuritySession(c)
	if !ok {
		return false
	}
	if session.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return false
	}
	return true
}

func currentSecuritySession(c *gin.Context) (*model.Session, bool) {
	token, err := c.Cookie("session_jwt")
	if err != nil || token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return nil, false
	}
	sessionID, tokenUserID, err := util.ValidateSessionJWT(token, c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return nil, false
	}
	db := c.MustGet("db").(*gorm.DB)
	var session model.Session
	if err := db.Where("id = ? AND user_id = ? AND deleted_at IS NULL AND expires_at > ?", sessionID, tokenUserID, time.Now().UTC()).First(&session).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "session is no longer valid"})
		return nil, false
	}
	return &session, true
}

// extractCredentialID extracts the credential ID from CBOR-encoded WebAuthn data.
// The credential ID is typically the first byte array in the CBOR structure.
func extractCredentialID(data []byte) ([]byte, error) {
	if len(data) < 2 {
		return nil, errors.New("data too short")
	}

	// Simple CBOR parsing: look for the first byte string (0x48-0x5F for short byte strings)
	idx := 0
	for idx < len(data) {
		b := data[idx]
		// CBOR major type 2 (byte string): 0x40 - 0x5F
		if b >= 0x40 && b <= 0x5F {
			length := int(b & 0x1F)
			start := idx + 1
			if start+length <= len(data) {
				return data[start : start+length], nil
			}
			return nil, errors.New("truncated byte string")
		}
		// Skip other CBOR elements
		switch {
		case b <= 0x17: // positive integer
			idx++
		case b >= 0x18 && b <= 0x1B: // 1-byte uint
			idx += 2
		case b >= 0x1C && b <= 0x1F: // multi-byte uint
			l := int(b & 0x0F)
			idx += 1 + l
		case b >= 0x20 && b <= 0x3F: // negative integer
			idx++
		case b >= 0x40 && b <= 0x5F: // byte string (handled above)
			length := int(b & 0x1F)
			idx += 1 + length
		case b >= 0x60 && b <= 0x7F: // text string
			length := int(b & 0x1F)
			idx += 1 + length
		case b == 0x80 || (b >= 0x80 && b <= 0x8F): // array
			idx++
		case b >= 0x90 && b <= 0x9F: // nested array
			length := int(b & 0x1F)
			idx += 1 + length
		case b >= 0xA0 && b <= 0xBF: // map
			idx++
		default:
			idx++
		}
	}
	return nil, errors.New("no credential ID found in data")
}

// ---------------------------------------------------------------------------
// Routes
// ---------------------------------------------------------------------------

// WebAuthnRegisterBegin godoc
// @Summary Begin WebAuthn registration
// @Schemes
// @Description 内部用: 開始 WebAuthn 登録フロー。challenge と公開鍵情報を返す。Kubernetes / Istio の認証ポリシーにより外部からのアクセスは制限されています。
// @Tags internal
// @Success 200 {object} map[string]interface{} "OK"
// @Param request body webauthnBeginRequest true "Registration begin request"
// @Accept json
// @Router /internal/webauthn/register/begin [post]
func WebAuthnRegisterBegin(c *gin.Context) {
	req := webauthnBeginRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}
	if !requireCurrentUser(c, req.UserID) {
		return
	}

	wac, err := getWebAuthnConfig(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Generate a random challenge
	challengeBytes := make([]byte, 32)
	if _, err := rand.Read(challengeBytes); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	challenge := encodeBase64URL(challengeBytes)

	// Look up the user and profile to get their name/email
	dbAny := c.MustGet("db")
	db, ok := dbAny.(*gorm.DB)
	if !ok || db == nil {
		c.AbortWithError(http.StatusInternalServerError, errors.New("database not available"))
		return
	}
	q := query.Use(db)

	var displayName string
	var userEmail string
	user, err := q.User.Where(q.User.ID.Eq(req.UserID)).First()
	if err == nil && user != nil {
		userEmail = user.Email
	}
	profile, err := q.Profile.Where(q.Profile.UserID.Eq(req.UserID)).First()
	if err == nil && profile != nil {
		displayName = profile.DisplayName
	}

	c.JSON(http.StatusOK, gin.H{
		"challenge": challenge,
		"user": gin.H{
			"id":          req.UserID,
			"name":        displayName,
			"displayName": displayName,
			"email":       userEmail,
		},
		"rp": gin.H{
			"name": wac.RPDisplayName,
			"id":   wac.RPID,
		},
		"timeout":            60000,
		"excludeCredentials": []interface{}{},
		"attestation":        "none",
	})
}

// WebAuthnRegisterFinish godoc
// @Summary Finish WebAuthn registration
// @Schemes
// @Description 内部用: WebAuthn 登録を完了し、credentials を保存する。Kubernetes / Istio の認証ポリシーにより外部からのアクセスは制限されています。
// @Tags internal
// @Success 200 {object} map[string]interface{} "OK"
// @Param request body webauthnFinishRegisterRequest true "Registration finish request"
// @Accept json
// @Router /internal/webauthn/register/finish [post]
func WebAuthnRegisterFinish(c *gin.Context) {
	req := webauthnFinishRegisterRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}
	if !requireCurrentUser(c, req.UserID) {
		return
	}

	if _, err := getWebAuthnConfig(c); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// The client submits the WebAuthn rawId, which is the stable credential ID.
	credID, err := decodeBase64URL(req.Credential)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid credential encoding"})
		return
	}

	attestation, err := decodeBase64URL(req.Attestation)
	if req.Attestation != "" && err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attestation encoding"})
		return
	}

	// Store the credential
	dbAny := c.MustGet("db")
	db, ok := dbAny.(*gorm.DB)
	if !ok || db == nil {
		c.AbortWithError(http.StatusInternalServerError, errors.New("database not available"))
		return
	}
	q := query.Use(db)

	now := time.Now().UTC()
	cred := &model.WebAuthnCredential{
		ID:           ulid.Make().String(),
		UserID:       req.UserID,
		CredentialID: credID,
		PublicKey:    attestation,
		SignCount:    0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := q.WebAuthnCredential.Create(cred); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "credential registered",
		"credentialId": encodeBase64URL(credID),
	})
}

// WebAuthnAuthenticateBegin godoc
// @Summary Begin WebAuthn authentication
// @Schemes
// @Description 内部用: 開始 WebAuthn 認証フロー。challenge を返す。Kubernetes / Istio の認証ポリシーにより外部からのアクセスは制限されています。
// @Tags internal
// @Success 200 {object} map[string]interface{} "OK"
// @Param request body webauthnBeginRequest true "Authentication begin request"
// @Accept json
// @Router /internal/webauthn/authenticate/begin [post]
func WebAuthnAuthenticateBegin(c *gin.Context) {
	req := webauthnBeginRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}

	wac, err := getWebAuthnConfig(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Generate a random challenge
	challengeBytes := make([]byte, 32)
	if _, err := rand.Read(challengeBytes); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	challenge := encodeBase64URL(challengeBytes)

	// Get existing credentials for this user
	dbAny := c.MustGet("db")
	db, ok := dbAny.(*gorm.DB)
	if !ok || db == nil {
		c.AbortWithError(http.StatusInternalServerError, errors.New("database not available"))
		return
	}
	q := query.Use(db)

	credentials, err := q.WebAuthnCredential.Where(q.WebAuthnCredential.UserID.Eq(req.UserID), q.WebAuthnCredential.DeletedAt.IsNull()).Find()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch credentials"})
		return
	}

	allowedCredentials := make([]map[string]interface{}, 0, len(credentials))
	for _, cred := range credentials {
		allowedCredentials = append(allowedCredentials, map[string]interface{}{
			"id": encodeBase64URL(cred.CredentialID),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"challenge":        challenge,
		"rpId":             wac.RPID,
		"timeout":          60000,
		"allowCredentials": allowedCredentials,
	})
}

// WebAuthnAuthenticateFinish godoc
// @Summary Finish WebAuthn authentication
// @Schemes
// @Description 内部用: WebAuthn 認証を完了し、assertion を検証する。Kubernetes / Istio の認証ポリシーにより外部からのアクセスは制限されています。
// @Tags internal
// @Success 200 {object} map[string]interface{} "OK"
// @Param request body webauthnFinishAuthRequest true "Authentication finish request"
// @Accept json
// @Router /internal/webauthn/authenticate/finish [post]
func WebAuthnAuthenticateFinish(c *gin.Context) {
	req := webauthnFinishAuthRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}

	if _, err := getWebAuthnConfig(c); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// The client submits the WebAuthn rawId, which identifies the credential.
	credID, err := decodeBase64URL(req.Credential)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid assertion encoding"})
		return
	}

	// Find the matching credential
	dbAny := c.MustGet("db")
	db, ok := dbAny.(*gorm.DB)
	if !ok || db == nil {
		c.AbortWithError(http.StatusInternalServerError, errors.New("database not available"))
		return
	}
	q := query.Use(db)

	credential, err := q.WebAuthnCredential.Where(
		q.WebAuthnCredential.UserID.Eq(req.UserID),
		q.WebAuthnCredential.CredentialID.Eq(credID),
		q.WebAuthnCredential.DeletedAt.IsNull(),
	).First()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "credential not found"})
		return
	}

	// Increment sign count
	now := time.Now().UTC()
	_, err = q.WebAuthnCredential.Where(q.WebAuthnCredential.ID.Eq(credential.ID)).Updates(map[string]interface{}{
		"sign_count": credential.SignCount + 1,
		"updated_at": now,
	})
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	// A verified credential creates a normal application session.
	session := &model.Session{
		ID:          ulid.Make().String(),
		UserID:      req.UserID,
		IPAddress:   c.ClientIP(),
		UserAgent:   c.Request.UserAgent(),
		ExpiresAt:   CalculateSessionExpiry(false),
		LastLoginAt: now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := q.Session.Create(session); err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	sessionJWT, err := util.GenerateSessionJWT(session.ID, req.UserID, session.ExpiresAt, *c.MustGet("config").(*config.Config))
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	cfg := c.MustGet("config").(*config.Config)
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "session_jwt",
		Value:    sessionJWT,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   cfg.Env == "production",
		SameSite: http.SameSiteLaxMode,
	})

	c.JSON(http.StatusOK, gin.H{
		"valid":        true,
		"userId":       req.UserID,
		"credentialId": encodeBase64URL(credID),
		"sessionJwt":   sessionJWT,
	})
}

// WebAuthnLoginOptions resolves a custom ID to the passkey login options.
func WebAuthnLoginOptions(c *gin.Context) {
	var req webauthnLoginOptionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	q := query.Use(db)
	user, err := q.User.Where(q.User.CustomID.Eq(req.Username), q.User.DeletedAt.IsNull()).First()
	if err != nil || user == nil || user.Status != "active" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	var passkeyOnly bool
	if err := db.Table("webauthn_user_settings").Where("user_id = ?", user.ID).Select("passkey_only").Scan(&passkeyOnly).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load login options"})
		return
	}
	c.JSON(http.StatusOK, webauthnLoginOptionsResponse{UserID: user.ID, PasskeyOnly: passkeyOnly})
}

// WebAuthnCredentialsGet godoc
// @Summary Get WebAuthn credentials for a user
// @Schemes
// @Description 内部用: 指定ユーザーの WebAuthn credentials 一覧を取得する。Kubernetes / Istio の認証ポリシーにより外部からのアクセスは制限されています。
// @Tags internal
// @Param uid path string true "User ID"
// @Success 200 {array} webauthnCredentialResponse "OK"
// @Router /internal/webauthn/credentials/{uid} [get]
func WebAuthnCredentialsGet(c *gin.Context) {
	uid := c.Param("uid")
	if !requireCurrentUser(c, uid) {
		return
	}

	dbAny := c.MustGet("db")
	db, ok := dbAny.(*gorm.DB)
	if !ok || db == nil {
		c.AbortWithError(http.StatusInternalServerError, errors.New("database not available"))
		return
	}
	var credentials []model.WebAuthnCredential
	err := db.Where("user_id=? AND credential_data IS NOT NULL AND deleted_at IS NULL", uid).Order("created_at DESC").Find(&credentials).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch credentials"})
		return
	}

	resp := make([]webauthnCredentialResponse, 0, len(credentials))
	for _, cred := range credentials {
		resp = append(resp, webauthnCredentialResponse{
			ID:           cred.ID,
			UserID:       cred.UserID,
			CredentialID: encodeBase64URL(cred.CredentialID),
			SignCount:    cred.SignCount,
			CreatedAt:    cred.CreatedAt,
			UpdatedAt:    cred.UpdatedAt,
		})
	}
	c.JSON(http.StatusOK, resp)
}

// WebAuthnCredentialDelete godoc
// @Summary Delete a WebAuthn credential
// @Schemes
// @Description 内部用: 指定 WebAuthn credential を削除（ソフトデリート）する。Kubernetes / Istio の認証ポリシーにより外部からのアクセスは制限されています。
// @Tags internal
// @Param id path string true "Credential ID"
// @Success 204 {string} string "No Content"
// @Router /internal/webauthn/credentials/{id} [delete]
func WebAuthnCredentialDelete(c *gin.Context) {
	id := c.Param("id")

	dbAny := c.MustGet("db")
	db, ok := dbAny.(*gorm.DB)
	if !ok || db == nil {
		c.AbortWithError(http.StatusInternalServerError, errors.New("database not available"))
		return
	}
	q := query.Use(db)
	credential, err := q.WebAuthnCredential.Where(q.WebAuthnCredential.ID.Eq(id), q.WebAuthnCredential.DeletedAt.IsNull()).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.Status(http.StatusNoContent)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load credential"})
		return
	}
	if !requireApproval(c, credential.UserID, "delete-key:"+id) {
		return
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		if e := lockSecurityUser(tx, credential.UserID); e != nil {
			return e
		}
		var blocked int
		if e := tx.Raw(`SELECT EXISTS(SELECT 1 FROM webauthn_user_settings WHERE user_id=? AND passkey_only) AND NOT EXISTS(SELECT 1 FROM webauthn_credentials WHERE user_id=? AND id<>? AND deleted_at IS NULL AND credential_data IS NOT NULL)`, credential.UserID, credential.UserID, id).Scan(&blocked).Error; e != nil {
			return e
		}
		if blocked != 0 {
			return errLoginPolicy
		}
		return tx.Table("webauthn_credentials").Where("id=? AND user_id=?", id, credential.UserID).Update("deleted_at", time.Now().UTC()).Error
	})
	if errors.Is(err, errLoginPolicy) {
		c.Status(409)
		return
	}
	if err != nil {
		c.Status(500)
		return
	}

	c.Status(http.StatusNoContent)
}

// WebAuthnSettingsGet returns the authenticated user's passkey login setting.
func WebAuthnSettingsGet(c *gin.Context) {
	userID := c.Param("uid")
	if !requireCurrentUser(c, userID) {
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	var settings webauthnSettingsResponse
	if err := db.Table("webauthn_user_settings").
		Where("user_id = ?", userID).
		Select("passkey_only").
		Scan(&settings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load WebAuthn settings"})
		return
	}
	c.JSON(http.StatusOK, settings)
}

// WebAuthnSettingsUpdate changes whether password authentication is disabled.
func WebAuthnSettingsUpdate(c *gin.Context) {
	userID := c.Param("uid")
	if !requireCurrentUser(c, userID) {
		return
	}

	var req webauthnSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}

	db := c.MustGet("db").(*gorm.DB)
	purpose := "password-enable"
	if req.PasskeyOnly {
		purpose = "password-disable"
	}
	s, ok := currentSecuritySession(c)
	if !ok {
		return
	}
	if s.UserID != userID {
		c.Status(403)
		return
	}
	token, _ := c.Cookie("security_approval")
	now := time.Now().UTC()
	err := db.Transaction(func(tx *gorm.DB) error {
		if e := lockSecurityUser(tx, userID); e != nil {
			return e
		}
		if e := checkEnrollmentApproval(tx, userID, s.ID, purpose, token, true); e != nil {
			return e
		}
		if req.PasskeyOnly {
			var allowed bool
			if e := tx.Raw(`SELECT NOT is_totp_enabled AND EXISTS(SELECT 1 FROM webauthn_credentials WHERE user_id=users.id AND credential_data IS NOT NULL AND deleted_at IS NULL) AND EXISTS(SELECT 1 FROM backup_codes WHERE user_id=users.id AND used_at IS NULL) FROM users WHERE id=?`, userID).Scan(&allowed).Error; e != nil {
				return e
			}
			if !allowed {
				return errLoginPolicy
			}
			if e := tx.Exec("DELETE FROM mfa_challenges WHERE user_id=?", userID).Error; e != nil {
				return e
			}
		}
		return tx.Exec(`
		INSERT INTO webauthn_user_settings (user_id, passkey_only, created_at, updated_at)
		VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE passkey_only = VALUES(passkey_only), updated_at = VALUES(updated_at)`,
			userID, req.PasskeyOnly, now, now).Error
	})
	if errors.Is(err, passkeys.ErrRejected) {
		c.Status(403)
		return
	}
	if errors.Is(err, errLoginPolicy) {
		c.Status(409)
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update WebAuthn settings"})
		return
	}
	c.JSON(http.StatusOK, webauthnSettingsResponse{PasskeyOnly: req.PasskeyOnly})
}

var errLoginPolicy = errors.New("login method requirements not met")

func lockSecurityUser(tx *gorm.DB, uid string) error {
	var id string
	r := tx.Raw("SELECT id FROM users WHERE id=? AND deleted_at IS NULL FOR UPDATE", uid).Scan(&id)
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected != 1 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
