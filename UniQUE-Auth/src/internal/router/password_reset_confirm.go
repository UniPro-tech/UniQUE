package router

import (
	"errors"
	"net/http"
	"time"

	"github.com/UniPro-tech/UniQUE-Auth/internal/model"
	"github.com/UniPro-tech/UniQUE-Auth/internal/util"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PasswordResetConfirmRequest struct {
	Code     string `json:"code" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type PasswordResetConfirmResponse struct {
	Message string `json:"message"`
}

// PasswordResetConfirmPost godoc
// @Summary Confirm password reset
// @Description Confirm password reset by providing the verification code and new password.
// @Tags authentication
// @Accept json
// @Produce json
// @Param request body PasswordResetConfirmRequest true "Password Reset Confirmation"
// @Success 200 {object} PasswordResetConfirmResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /internal/password_reset/confirm [post]
func PasswordResetConfirmPost(c *gin.Context) {
	req := PasswordResetConfirmRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dbAny := c.MustGet("db")
	db, ok := dbAny.(*gorm.DB)
	if !ok || db == nil {
		c.AbortWithError(http.StatusInternalServerError, errors.New("Database is not available"))
		return
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		lock := clause.Locking{Strength: "UPDATE"}
		var code model.EmailVerificationCode
		if err := tx.Clauses(lock).Where("code = ? AND request_type = 'password_reset' AND expires_at > ?", req.Code, time.Now().UTC()).Take(&code).Error; err != nil {
			return err
		}
		var user model.User
		if err := tx.Clauses(lock).Select("id").Where("id = ?", code.UserID).Take(&user).Error; err != nil {
			return err
		}
		var disabled int64
		if err := tx.Table("webauthn_user_settings").Where("user_id = ? AND passkey_only = TRUE", user.ID).Count(&disabled).Error; err != nil {
			return err
		}
		if disabled != 0 {
			return gorm.ErrRecordNotFound
		}
		hash, err := util.HashPassword(req.Password)
		if err != nil {
			return err
		}
		if err := tx.Model(&user).Update("password_hash", hash).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", user.ID).Delete(&model.MfaChallenge{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", user.ID).Delete(&model.Session{}).Error; err != nil {
			return err
		}
		return tx.Delete(&code).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired code"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update password"})
		return
	}

	c.JSON(http.StatusOK, PasswordResetConfirmResponse{
		Message: "パスワードをリセットしました。新しいパスワードでログインしてください。",
	})
}
