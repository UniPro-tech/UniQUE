package router

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/UniPro-tech/UniQUE-Auth/internal/model"
	"github.com/UniPro-tech/UniQUE-Auth/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/oklog/ulid/v2"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestResetConfirmationHonorsCurrentPolicy(t *testing.T) {
	dsn := os.Getenv("PASSKEY_TEST_DSN")
	if dsn == "" {
		t.Skip("requires migrated test database")
	}
	db, err := gorm.Open(mysql.Open(dsn))
	if err != nil {
		t.Fatal(err)
	}
	id := ulid.Make().String()
	u := model.User{ID: id, CustomID: id, Email: id + "@example.invalid", ExternalEmail: id + "@example.invalid", Status: "active", PasswordHash: "old"}
	if err = db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Unscoped().Delete(&u) })
	code := model.EmailVerificationCode{ID: ulid.Make().String(), UserID: id, Code: ulid.Make().String(), RequestType: "password_reset", ExpiresAt: time.Now().UTC().Add(time.Minute)}
	if err = db.Create(&code).Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Exec("INSERT INTO webauthn_user_settings (user_id,passkey_only,created_at,updated_at) VALUES(?,true,NOW(),NOW())", id).Error; err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.POST("/confirm", func(c *gin.Context) { c.Set("db", db); PasswordResetConfirmPost(c) })
	confirm := func() int {
		body, _ := json.Marshal(PasswordResetConfirmRequest{Code: code.Code, Password: "new-password"})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", "/confirm", bytes.NewReader(body)))
		return w.Code
	}
	if got := confirm(); got != 401 {
		t.Fatalf("disabled: %d", got)
	}
	if err = db.First(&u, "id=?", id).Error; err != nil || u.PasswordHash != "old" {
		t.Fatal("disabled reset modified user")
	}
	if err = db.Exec("UPDATE webauthn_user_settings SET passkey_only=false WHERE user_id=?", id).Error; err != nil {
		t.Fatal(err)
	}
	if got := confirm(); got != 200 {
		t.Fatalf("enabled: %d", got)
	}
	if err = db.First(&u, "id=?", id).Error; err != nil {
		t.Fatal(err)
	}
	if ok, _ := util.VerifyPassword("new-password", u.PasswordHash); !ok {
		t.Fatal("password did not change")
	}
	if got := confirm(); got != 401 {
		t.Fatalf("consumed: %d", got)
	}
}
