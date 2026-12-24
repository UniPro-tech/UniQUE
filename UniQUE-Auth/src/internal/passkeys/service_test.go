package passkeys

import (
	"os"
	"sync"
	"testing"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// CI supplies a newly migrated, disposable MySQL database. Exercise real
// conditional writes, not a mutex in a mock repository.
func TestDiscoverableCeremony(t *testing.T) {
	dsn := os.Getenv("PASSKEY_TEST_DSN")
	if dsn == "" {
		t.Skip("requires isolated migrated database")
	}
	db, err := gorm.Open(mysql.Open(dsn))
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(db, "localhost", "http://localhost:13000", "UniQUE test")
	if err != nil {
		t.Fatal(err)
	}
	begin := func() BeginResult {
		t.Helper()
		r, e := s.BeginLogin("browser A")
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { db.Exec("DELETE FROM webauthn_ceremonies WHERE id=?", r.Ceremony) })
		return r
	}
	r := begin()
	if _, err := s.claim(r.Ceremony, "authentication", "browser B", ""); err != ErrRejected {
		t.Fatalf("other binding: %v", err)
	}
	if _, err := s.claim(r.Ceremony, "registration", "browser A", "other"); err != ErrRejected {
		t.Fatalf("other purpose: %v", err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 4)
	for i := 0; i < cap(results); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, e := s.claim(r.Ceremony, "authentication", "browser A", "")
			if e == nil && (d.Challenge == "" || len(d.UserID) != 0) {
				t.Error("invalid discoverable session data")
			}
			results <- e
		}()
	}
	wg.Wait()
	close(results)
	n := 0
	for e := range results {
		if e == nil {
			n++
		} else if e != ErrRejected {
			t.Fatal(e)
		}
	}
	if n != 1 {
		t.Fatalf("successful claims: %d", n)
	}
	expired := begin()
	if err := db.Exec("UPDATE webauthn_ceremonies SET expires_at=? WHERE id=?", time.Now().UTC().Add(-time.Hour), expired.Ceremony).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := s.claim(expired.Ceremony, "authentication", "browser A", ""); err != ErrRejected {
		t.Fatalf("expired: %v", err)
	}
}
