package printnext

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestSessionsRejectTamperingExpiryAndPasswordRotation(t *testing.T) {
	access := NewAccess("first", "signing")
	token := access.Session()
	expired := NewAccess("first", "signing")
	expired.now = func() time.Time { return time.Now().Add(31 * 24 * time.Hour) }
	for name, valid := range map[string]bool{"tampered": access.Valid(token + "x"), "expired": expired.Valid(token), "rotated": NewAccess("second", "signing").Valid(token)} {
		if valid {
			t.Fatalf("accepted %s session", name)
		}
	}
}
func TestSessionCookieProtectsHouseholdCredentials(t *testing.T) {
	app := testApp(t)
	cookie := login(t, app)
	if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.MaxAge != int(sessionLifetime.Seconds()) || strings.Contains(cookie.Value, "family-password") {
		t.Fatalf("unsafe cookie: %+v", cookie)
	}
}
