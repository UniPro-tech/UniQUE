// Package passkeys implements the verified ceremonies. Callers must derive the
// binding from an authenticated session (registration) or an HttpOnly random
// browser cookie (discoverable login), never from a user-controlled ID.
package passkeys

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	wa "github.com/go-webauthn/webauthn/webauthn"
	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrRejected = errors.New("passkey ceremony rejected")

type Service struct {
	db       *gorm.DB
	verifier *wa.WebAuthn
}

func New(db *gorm.DB, rpID, origin, name string) (*Service, error) {
	if db == nil || rpID == "" || origin == "" {
		return nil, errors.New("passkey configuration missing")
	}
	v, err := wa.New(&wa.Config{RPID: rpID, RPOrigins: []string{origin}, RPDisplayName: name, AuthenticatorSelection: protocol.AuthenticatorSelection{ResidentKey: protocol.ResidentKeyRequirementRequired, UserVerification: protocol.VerificationRequired}})
	if err != nil {
		return nil, err
	}
	return &Service{db, v}, nil
}

type account struct {
	ID, CustomID string
	creds        []wa.Credential
}

func (u account) WebAuthnID() []byte                   { return []byte(u.ID) }
func (u account) WebAuthnName() string                 { return u.CustomID }
func (u account) WebAuthnDisplayName() string          { return u.CustomID }
func (u account) WebAuthnCredentials() []wa.Credential { return u.creds }

func loadAccount(tx *gorm.DB, id string) (account, error) {
	var u account
	if err := tx.Table("users").Clauses(clause.Locking{Strength: "UPDATE"}).Select("id,custom_id").Where("id=? AND status='active' AND deleted_at IS NULL", id).Take(&u).Error; err != nil {
		return u, err
	}
	var rows []struct{ CredentialID, CredentialData []byte }
	if err := tx.Table("webauthn_credentials").Select("credential_id,credential_data").Where("user_id=? AND deleted_at IS NULL AND credential_data IS NOT NULL", u.ID).Find(&rows).Error; err != nil {
		return u, err
	}
	for _, row := range rows {
		var c wa.Credential
		if err := json.Unmarshal(row.CredentialData, &c); err != nil {
			return u, err
		}
		if !bytes.Equal(c.ID, row.CredentialID) {
			return u, ErrRejected
		}
		u.creds = append(u.creds, c)
	}
	return u, nil
}

type BeginResult struct {
	Ceremony string `json:"ceremony"`
	Options  any    `json:"options"`
}

func (s *Service) save(user any, kind, binding string, options any, data *wa.SessionData) (BeginResult, error) {
	if binding == "" {
		return BeginResult{}, ErrRejected
	}
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return BeginResult{}, err
	}
	id := base64.RawURLEncoding.EncodeToString(nonce[:])
	h := sha256.Sum256([]byte(binding))
	raw, err := json.Marshal(data)
	if err != nil {
		return BeginResult{}, err
	}
	// The ceremony is claimed against UTC_TIMESTAMP(6).  Do not let the MySQL
	// connection's DSN location change the meaning of a DATETIME deadline.
	err = s.db.Exec(`INSERT INTO webauthn_ceremonies(id,user_id,ceremony_type,binding_hash,session_data,expires_at,created_at) VALUES(?,?,?,UNHEX(?),?,UTC_TIMESTAMP(6)+INTERVAL 2 MINUTE,UTC_TIMESTAMP(6))`, id, user, kind, hex.EncodeToString(h[:]), string(raw)).Error
	return BeginResult{id, options}, err
}

// BeginRegistration is called only after successful enrollment step-up.
func (s *Service) BeginRegistration(uid, binding string) (BeginResult, error) {
	u, err := loadAccount(s.db, uid)
	if err != nil {
		return BeginResult{}, err
	}
	var exclude []protocol.CredentialDescriptor
	for _, c := range u.creds {
		exclude = append(exclude, c.Descriptor())
	}
	o, d, err := s.verifier.BeginRegistration(u, wa.WithExclusions(exclude))
	if err != nil {
		return BeginResult{}, err
	}
	return s.save(uid, "registration", binding, o, d)
}

func (s *Service) BeginLogin(binding string) (BeginResult, error) {
	o, d, err := s.verifier.BeginDiscoverableLogin(wa.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return BeginResult{}, err
	}
	return s.save(nil, "authentication", binding, o, d)
}

// Claim commits before parsing the response. Invalid finishes also burn the
// challenge. The conditional UPDATE serializes competing finishes on InnoDB.
func (s *Service) claim(id, kind, binding, uid string) (wa.SessionData, error) {
	var data wa.SessionData
	if binding == "" {
		return data, ErrRejected
	}
	h := sha256.Sum256([]byte(binding))
	err := s.db.Transaction(func(tx *gorm.DB) error {
		q := tx.Table("webauthn_ceremonies").Where("id=? AND ceremony_type=? AND binding_hash=UNHEX(?) AND consumed_at IS NULL AND expires_at>UTC_TIMESTAMP(6)", id, kind, hex.EncodeToString(h[:]))
		if uid != "" {
			q = q.Where("user_id=?", uid)
		} else {
			q = q.Where("user_id IS NULL")
		}
		r := q.Update("consumed_at", gorm.Expr("UTC_TIMESTAMP(6)"))
		if r.Error != nil {
			return r.Error
		}
		if r.RowsAffected != 1 {
			return ErrRejected
		}
		var row struct{ SessionData []byte }
		if err := tx.Table("webauthn_ceremonies").Select("session_data").Where("id=?", id).Take(&row).Error; err != nil {
			return err
		}
		return json.Unmarshal(row.SessionData, &data)
	})
	return data, err
}

func (s *Service) FinishRegistration(uid, binding, id string, r *http.Request, authorize func(*gorm.DB) error) error {
	d, err := s.claim(id, "registration", binding, uid)
	if err != nil {
		return err
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := authorize(tx); err != nil {
			return err
		}
		u, err := loadAccount(tx, uid)
		if err != nil {
			return err
		}
		c, err := s.verifier.FinishRegistration(u, d, r)
		if err != nil {
			return ErrRejected
		}
		raw, err := json.Marshal(c)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		return tx.Exec(`INSERT INTO webauthn_credentials(id,user_id,credential_id,public_key,credential_data,sign_count,created_at,updated_at) VALUES(?,?,UNHEX(?),UNHEX(?),?,?,?,?)`, ulid.Make().String(), uid, hex.EncodeToString(c.ID), hex.EncodeToString(c.PublicKey), string(raw), c.Authenticator.SignCount, now, now).Error
	})
}

// issue creates the application session in the same transaction as the
// verified credential update. Only deliver its cookie after this returns nil.
func (s *Service) FinishLogin(binding, id string, r *http.Request, issue func(*gorm.DB, string) error) error {
	d, err := s.claim(id, "authentication", binding, "")
	if err != nil {
		return err
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		lookup := func(rawID, handle []byte) (wa.User, error) {
			u, err := loadAccount(tx, string(handle))
			if err != nil {
				return nil, err
			}
			for _, c := range u.creds {
				if bytes.Equal(c.ID, rawID) {
					return u, nil
				}
			}
			return nil, ErrRejected
		}
		u, c, err := s.verifier.FinishPasskeyLogin(lookup, d, r)
		if err != nil || c.Authenticator.CloneWarning {
			return ErrRejected
		}
		raw, err := json.Marshal(c)
		if err != nil {
			return err
		}
		uid := string(u.WebAuthnID())
		result := tx.Table("webauthn_credentials").Where("user_id=? AND credential_id=UNHEX(?) AND deleted_at IS NULL", uid, hex.EncodeToString(c.ID)).Updates(map[string]any{"credential_data": string(raw), "sign_count": c.Authenticator.SignCount, "updated_at": time.Now().UTC()})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrRejected
		}
		return issue(tx, uid)
	})
}
