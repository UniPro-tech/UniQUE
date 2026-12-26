package router

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/UniPro-tech/UniQUE-Auth/internal/config"
	"github.com/UniPro-tech/UniQUE-Auth/internal/model"
	"github.com/UniPro-tech/UniQUE-Auth/internal/passkeys"
	"github.com/UniPro-tech/UniQUE-Auth/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"
	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var purposePattern = regexp.MustCompile(`^(register|backup|password|password-enable|password-disable|totp-begin|totp-verify|totp-disable|(delete-key|end-session):[0-9A-HJKMNP-TV-Z]{26})$`)

func grant(tx *gorm.DB, s *model.Session, purpose string) (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(b[:])
	hash := sha256.Sum256([]byte(token))
	err := tx.Exec("INSERT INTO security_approvals(token_hash,session_id,user_id,purpose,expires_at) VALUES(UNHEX(?),?,?,?,UTC_TIMESTAMP(6)+INTERVAL 2 MINUTE)", hex.EncodeToString(hash[:]), s.ID, s.UserID, purpose).Error
	return token, err
}

func requireApproval(c *gin.Context, userID, purpose string) bool {
	s, ok := currentSecuritySession(c)
	if !ok {
		return false
	}
	token, _ := c.Cookie("security_approval")
	hash := sha256.Sum256([]byte(token))
	if s.UserID != userID || len(token) != 43 {
		c.Status(403)
		return false
	}
	r := c.MustGet("db").(*gorm.DB).Exec("DELETE FROM security_approvals WHERE token_hash=UNHEX(?) AND session_id=? AND user_id=? AND purpose=? AND expires_at>UTC_TIMESTAMP(6)", hex.EncodeToString(hash[:]), s.ID, s.UserID, purpose)
	if r.Error != nil {
		c.Status(500)
		return false
	}
	if r.RowsAffected != 1 {
		c.JSON(403, gin.H{"error": "reauthentication required"})
		return false
	}
	return true
}

// The method is selected from server-side enrollment. Legacy unverified keys
// do not count. A disabled password can never authorize a grant.
func stepMethod(db *gorm.DB, uid, sid string) (string, *model.User, error) {
	var u model.User
	if err := db.Where("id=? AND status='active'", uid).First(&u).Error; err != nil {
		return "", nil, err
	}
	// A session created by a consumed backup code can restore a lost passkey,
	// even though the old credential record naturally still exists.
	if sid != "" {
		var recovery int64
		if err := db.Table("backup_recovery_sessions").Where("session_id=? AND user_id=? AND expires_at>UTC_TIMESTAMP(6)", sid, uid).Count(&recovery).Error; err != nil {
			return "", nil, err
		}
		if recovery > 0 {
			return "recovery", &u, nil
		}
	}
	var count int64
	if err := db.Table("webauthn_credentials").Where("user_id=? AND deleted_at IS NULL AND credential_data IS NOT NULL", uid).Count(&count).Error; err != nil {
		return "", nil, err
	}
	if count > 0 {
		return "passkey", &u, nil
	}
	if u.IsTotpEnabled {
		return "totp", &u, nil
	}
	var disabled int64
	if err := db.Table("webauthn_user_settings").Where("user_id=? AND passkey_only=TRUE", uid).Count(&disabled).Error; err != nil {
		return "", nil, err
	}
	if disabled > 0 {
		return "recovery", &u, nil
	}
	return "password", &u, nil
}

func passkeyService(c *gin.Context) (*passkeys.Service, bool) {
	cfg := c.MustGet("config").(*config.Config).WebAuthn
	s, err := passkeys.New(c.MustGet("db").(*gorm.DB), cfg.RPID, cfg.Origin, cfg.RPDisplayName)
	if err != nil {
		c.Status(503)
		return nil, false
	}
	return s, true
}

func StepBegin(c *gin.Context) {
	s, ok := currentSecuritySession(c)
	if !ok {
		return
	}
	purpose := c.Param("purpose")
	if !purposePattern.MatchString(purpose) {
		c.Status(400)
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	method, _, err := stepMethod(db, s.UserID, s.ID)
	if err != nil {
		c.Status(403)
		return
	}
	result := gin.H{"method": method}
	if method == "passkey" {
		svc, ok := passkeyService(c)
		if !ok {
			return
		}
		start, err := svc.BeginLogin("step:" + s.ID + ":" + purpose)
		if err != nil {
			c.Status(500)
			return
		}
		result["start"] = start
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, result)
}

func StepFinish(c *gin.Context) {
	s, ok := currentSecuritySession(c)
	if !ok {
		return
	}
	purpose := c.Param("purpose")
	if !purposePattern.MatchString(purpose) {
		c.Status(400)
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	method, _, err := stepMethod(db, s.UserID, s.ID)
	if err != nil {
		c.Status(403)
		return
	}
	var token string
	if method == "passkey" {
		svc, ok := passkeyService(c)
		if !ok {
			return
		}
		err = svc.FinishLogin("step:"+s.ID+":"+purpose, c.GetHeader("X-Ceremony"), c.Request, func(tx *gorm.DB, uid string) error {
			if uid != s.UserID {
				return passkeys.ErrRejected
			}
			var e error
			token, e = grant(tx, s, purpose)
			return e
		})
	} else if method == "recovery" {
		if purpose != "register" && purpose != "password-enable" {
			c.Status(403)
			return
		}
		err = db.Transaction(func(tx *gorm.DB) error {
			var found int64
			if e := tx.Table("backup_recovery_sessions").Clauses(clause.Locking{Strength: "UPDATE"}).Where("session_id=? AND user_id=? AND expires_at>UTC_TIMESTAMP(6)", s.ID, s.UserID).Count(&found).Error; e != nil {
				return e
			}
			if found != 1 {
				return passkeys.ErrRejected
			}
			if e := tx.Exec("DELETE FROM backup_recovery_sessions WHERE session_id=?", s.ID).Error; e != nil {
				return e
			}
			var e error
			token, e = grant(tx, s, purpose)
			return e
		})
	} else {
		var req struct {
			Secret string `json:"secret" binding:"required,max=256"`
		}
		if c.ShouldBindJSON(&req) != nil {
			c.Status(400)
			return
		}
		err = db.Transaction(func(tx *gorm.DB) error {
			var locked model.User
			if e := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id=?", s.UserID).Take(&locked).Error; e != nil {
				return e
			}
			current, u, e := stepMethod(tx, s.UserID, s.ID)
			if e != nil {
				return e
			}
			if method != current {
				return passkeys.ErrRejected
			}
			now := time.Now().UTC()
			var l struct {
				Failures     int
				WindowStart  time.Time
				LastTotpStep int64
			}
			if e = tx.Table("security_stepup_limits").Where("user_id=?", u.ID).Scan(&l).Error; e != nil {
				return e
			}
			if !l.WindowStart.Add(5 * time.Minute).After(now) {
				l.Failures = 0
				l.WindowStart = now
			}
			if l.Failures >= 8 {
				return nil
			}
			valid := false
			switch method {
			case "password":
				valid, _ = util.VerifyPassword(req.Secret, u.PasswordHash)
			case "totp":
				if u.TotpSecret != nil {
					for _, delta := range []time.Duration{0, -30 * time.Second, 30 * time.Second} {
						t := now.Add(delta)
						expected, e := totp.GenerateCode(*u.TotpSecret, t)
						if e == nil && expected == req.Secret && t.Unix()/30 > l.LastTotpStep {
							valid = true
							l.LastTotpStep = t.Unix() / 30
							break
						}
					}
				}
			case "recovery": // Only for accounts locked to an unverified legacy passkey.
				if purpose == "password-enable" || purpose == "register" {
					r := tx.Exec("UPDATE backup_codes SET used_at=?,updated_at=? WHERE user_id=? AND used_at IS NULL AND code_hash=?", now, now, u.ID, hashBackupCode(normalizeBackupCode(req.Secret)))
					if r.Error != nil {
						return r.Error
					}
					valid = r.RowsAffected == 1
				}
			}
			if valid {
				token, e = grant(tx, s, purpose)
				if e != nil {
					return e
				}
				l.Failures = 0
			} else {
				l.Failures++
			}
			return tx.Exec("INSERT INTO security_stepup_limits(user_id,failures,window_start,last_totp_step) VALUES(?,?,?,?) ON DUPLICATE KEY UPDATE failures=VALUES(failures),window_start=VALUES(window_start),last_totp_step=VALUES(last_totp_step)", u.ID, l.Failures, l.WindowStart, l.LastTotpStep).Error
		})
	}
	if err != nil || token == "" {
		c.Status(401)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, gin.H{"approval": token})
}

func VerifiedCeremony(c *gin.Context) {
	svc, ok := passkeyService(c)
	if !ok {
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	kind, phase := c.Param("kind"), c.Param("phase")
	c.Header("Cache-Control", "no-store")
	var uid, binding string
	switch kind {
	case "login":
		binding = c.GetHeader("X-Browser-Binding")
		if len(binding) != 43 {
			c.Status(400)
			return
		}
		binding = "login:" + binding
	case "register":
		s, ok := currentSecuritySession(c)
		if !ok {
			return
		}
		uid = s.UserID
		binding = s.ID
		if phase == "begin" && !requireApproval(c, uid, "register") {
			return
		}
	default:
		c.Status(404)
		return
	}
	if phase == "begin" {
		var result passkeys.BeginResult
		var err error
		if kind == "login" {
			result, err = svc.BeginLogin(binding)
		} else {
			result, err = svc.BeginRegistration(uid, binding)
		}
		if err != nil {
			c.Status(400)
			return
		}
		c.JSON(200, result)
		return
	}
	if phase != "finish" {
		c.Status(404)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	id := c.GetHeader("X-Ceremony")
	if kind == "register" {
		err := svc.FinishRegistration(uid, binding, id, c.Request)
		if err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				c.Status(409)
			} else {
				c.Status(401)
			}
			return
		}
		c.Status(204)
		return
	}
	var token string
	err := svc.FinishLogin(binding, id, c.Request, func(tx *gorm.DB, uid string) error {
		now := time.Now().UTC()
		s := model.Session{ID: ulid.Make().String(), UserID: uid, IPAddress: c.ClientIP(), UserAgent: c.Request.UserAgent(), ExpiresAt: CalculateSessionExpiry(false), LastLoginAt: now, CreatedAt: now, UpdatedAt: now}
		if e := tx.Create(&s).Error; e != nil {
			return e
		}
		var e error
		token, e = util.GenerateSessionJWT(s.ID, uid, s.ExpiresAt, *c.MustGet("config").(*config.Config))
		return e
	})
	if err != nil {
		c.Status(401)
		return
	}
	c.JSON(200, gin.H{"session_jwt": token})
	_ = db
}
