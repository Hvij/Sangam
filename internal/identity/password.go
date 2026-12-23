package identity

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"

	"github.com/Hvij/Sangam/internal/platform/httpx"
)

// Argon2id cost, from the OWASP password storage guidance (19 MiB, 2 passes).
const (
	argonTime    = 2
	argonMemory  = 19 * 1024
	argonThreads = 1
)

// hashing bounds how many hashes run at once, so that a flood of sign-ins
// cannot use up the memory.
var hashing = make(chan struct{}, 8)

func argonKey(password string, salt []byte, t, m uint32, p uint8, size uint32) []byte {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	return argon2.IDKey([]byte(password), salt, t, m, p, size)
}

func hashPassword(password string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	key := argonKey(password, salt, argonTime, argonMemory, argonThreads, 32)
	enc := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", argonMemory, argonTime, argonThreads, enc(salt), enc(key))
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil {
		return false
	}
	got := argonKey(password, salt, t, m, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// decoyHash is compared when the email is unknown, so that response time does
// not reveal which addresses have accounts.
var decoyHash = hashPassword("decoy")

func checkNewPassword(password string) error {
	if len(password) < 10 {
		return httpx.Errorf(http.StatusBadRequest, "Use a password of at least 10 characters.")
	}
	if len(password) > 200 {
		return httpx.Errorf(http.StatusBadRequest, "Use a password of at most 200 characters.")
	}
	return nil
}

// limiter slows password guessing: 10 failures per key every 15 minutes.
// shortcut: counts live in this process, move them to Postgres when several
// instances sit behind one address.
type limiter struct {
	mu   sync.Mutex
	fail map[string][]time.Time
}

const (
	limitWindow = 15 * time.Minute
	limitCount  = 10
)

// take counts an attempt before it is judged, so that parallel guesses cannot
// all slip through at once. It returns an error once there were too many.
// Call clear when the attempt succeeds.
func (l *limiter) take(key string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.recent(key)) >= limitCount {
		return httpx.Errorf(http.StatusTooManyRequests, "Too many failed attempts. Wait 15 minutes, then try again.")
	}
	if l.fail == nil {
		l.fail = map[string][]time.Time{}
	}
	if len(l.fail) > 10_000 {
		for k := range l.fail {
			l.recent(k)
		}
	}
	l.fail[key] = append(l.recent(key), time.Now())
	return nil
}

func (l *limiter) clear(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fail, key)
}

// recent drops expired failures and returns the rest. The caller holds mu.
func (l *limiter) recent(key string) []time.Time {
	times := l.fail[key]
	for len(times) > 0 && time.Since(times[0]) > limitWindow {
		times = times[1:]
	}
	if len(times) == 0 {
		delete(l.fail, key)
	} else {
		l.fail[key] = times
	}
	return times
}
