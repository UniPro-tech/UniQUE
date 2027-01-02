package router

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/UniPro-tech/UniQUE-Auth/internal/model"
	"github.com/UniPro-tech/UniQUE-Auth/internal/passkeys"
	"github.com/oklog/ulid/v2"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestRecoveryApproval(t *testing.T) {
	dsn := os.Getenv("PASSKEY_TEST_DSN")
	if dsn == "" {
		t.Skip("requires migrated test database")
	}
	db, err := gorm.Open(mysql.Open(dsn))
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	defer tx.Rollback()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(tx.Error)
	id := ulid.Make().String()
	must(tx.Create(&model.User{ID: id, CustomID: id, Email: id + "@example.invalid", ExternalEmail: id + "@example.invalid", Status: "active", PasswordHash: "unused", IsTotpEnabled: true}).Error)
	now := time.Now().UTC()
	s := &model.Session{ID: ulid.Make().String(), UserID: id, LastLoginAt: now, ExpiresAt: now.Add(time.Hour)}
	must(tx.Create(s).Error)
	must(tx.Exec("INSERT INTO backup_recovery_sessions(session_id,user_id,expires_at) VALUES(?,?,UTC_TIMESTAMP(6)+INTERVAL 5 MINUTE)", s.ID, id).Error)
	for purpose, want := range map[string]string{"register": "recovery", "password-enable": "recovery", "end-session:" + s.ID: "totp"} {
		method, _, err := stepMethod(tx, id, s.ID, purpose)
		must(err)
		if method != want {
			t.Fatalf("%s: got %s, want %s", purpose, method, want)
		}
	}
	first, err := grant(tx, s, "recovery:register")
	must(err)
	second, err := grant(tx, s, "recovery:password-enable")
	must(err)
	must(checkEnrollmentApproval(tx, id, s.ID, "register", first, false))
	failed := errors.New("credential insert failed")
	err = tx.Transaction(func(inner *gorm.DB) error {
		if err := checkEnrollmentApproval(inner, id, s.ID, "register", first, true); err != nil {
			return err
		}
		return failed
	})
	if !errors.Is(err, failed) {
		t.Fatal(err)
	}
	must(checkEnrollmentApproval(tx, id, s.ID, "register", first, true))
	for purpose, token := range map[string]string{"register": first, "password-enable": second} {
		if err := checkEnrollmentApproval(tx, id, s.ID, purpose, token, true); !errors.Is(err, passkeys.ErrRejected) {
			t.Fatalf("replayed %s: %v", purpose, err)
		}
	}
	legacyID := ulid.Make().String()
	must(tx.Create(&model.User{ID: legacyID, CustomID: legacyID, Email: legacyID + "@example.invalid", ExternalEmail: legacyID + "@example.invalid", Status: "active", PasswordHash: "unused"}).Error)
	must(tx.Exec("INSERT INTO webauthn_user_settings(user_id,passkey_only,created_at,updated_at) VALUES(?,TRUE,?,?)", legacyID, now, now).Error)
	method, _, err := stepMethod(tx, legacyID, "", "register")
	must(err)
	if method != "recovery-code" {
		t.Fatalf("legacy account: got %s, want recovery-code", method)
	}
}
