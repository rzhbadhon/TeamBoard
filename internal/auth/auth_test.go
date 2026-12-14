package auth

import (
	"strings"
	"testing"
	"time"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("unexpected hash format: %q", hash)
	}
	ok, err := VerifyPassword("correct horse battery staple", hash)
	if err != nil || !ok {
		t.Fatalf("verify correct password: ok=%v err=%v", ok, err)
	}
	ok, err = VerifyPassword("wrong password", hash)
	if err != nil || ok {
		t.Fatalf("verify wrong password: ok=%v err=%v", ok, err)
	}
}

func TestHashUsesRandomSalt(t *testing.T) {
	a, err := HashPassword("same password")
	if err != nil {
		t.Fatal(err)
	}
	b, err := HashPassword("same password")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("two hashes of the same password must differ")
	}
}

func TestVerifyRejectsMalformedHash(t *testing.T) {
	for _, encoded := range []string{
		"",
		"plaintext",
		"$argon2id$v=19$m=65536,t=3,p=2$onlyfour",
		"$bcrypt$v=19$m=65536,t=3,p=2$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=notparams$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=65536,t=3,p=2$!!!$aGFzaA",
	} {
		if _, err := VerifyPassword("x", encoded); err == nil {
			t.Fatalf("expected error for %q", encoded)
		}
	}
}

func TestTokens(t *testing.T) {
	a, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if a == b || len(a) < 32 {
		t.Fatalf("tokens should be long and unique: %q %q", a, b)
	}
	if HashToken(a) == HashToken(b) {
		t.Fatal("hashes should differ")
	}
	hashed := HashToken(a)
	if hashed != HashToken(a) {
		t.Fatal("hash must be deterministic")
	}
	if len(hashed) != 64 {
		t.Fatalf("hash should be hex sha256, got %q", hashed)
	}
}

func TestSecureCompare(t *testing.T) {
	if !SecureCompare("abc", "abc") {
		t.Fatal("equal strings should compare equal")
	}
	if SecureCompare("abc", "abd") || SecureCompare("abc", "ab") {
		t.Fatal("different strings must not compare equal")
	}
}

func TestLimiter(t *testing.T) {
	now := fixedClock()
	l := NewLimiter(3, 10*time.Minute)
	l.now = now.Now

	key := "1.2.3.4|alice"
	for i := 0; i < 3; i++ {
		if ok, _ := l.Allowed(key); !ok {
			t.Fatalf("attempt %d should be allowed", i)
		}
		l.RecordFailure(key)
	}
	ok, retry := l.Allowed(key)
	if ok {
		t.Fatal("4th attempt should be blocked")
	}
	if retry <= 0 || retry > 10*time.Minute {
		t.Fatalf("unexpected retryAfter %v", retry)
	}

	// Other keys are unaffected.
	if ok, _ := l.Allowed("1.2.3.4|bob"); !ok {
		t.Fatal("other key should be allowed")
	}

	// After the window passes, attempts are allowed again.
	now.Advance(11 * time.Minute)
	if ok, _ := l.Allowed(key); !ok {
		t.Fatal("attempt after window should be allowed")
	}

	// Reset clears the key.
	l.RecordFailure(key)
	l.Reset(key)
	if ok, _ := l.Allowed(key); !ok {
		t.Fatal("reset should clear attempts")
	}
}

type clock struct{ t time.Time }

func fixedClock() *clock { return &clock{t: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)} }

func (c *clock) Now() time.Time          { return c.t }
func (c *clock) Advance(d time.Duration) { c.t = c.t.Add(d) }
