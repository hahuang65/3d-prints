package printnext

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"strconv"
	"strings"
	"time"
)

const sessionLifetime = 30 * 24 * time.Hour

type Access struct {
	password [32]byte
	key      []byte
	now      func() time.Time
}

func NewAccess(password, key string) *Access {
	fingerprint := sha256.Sum256([]byte(password))
	return &Access{password: fingerprint, key: []byte(key + ":" + base64.RawURLEncoding.EncodeToString(fingerprint[:])), now: time.Now}
}
func (access *Access) Authenticate(password string) bool {
	candidate := sha256.Sum256([]byte(password))
	return subtle.ConstantTimeCompare(access.password[:], candidate[:]) == 1
}
func (access *Access) signature(value string) string {
	mac := hmac.New(sha256.New, access.key)
	mac.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
func (access *Access) Session() string {
	expires := strconv.FormatInt(access.now().Add(sessionLifetime).Unix(), 10)
	return expires + "." + access.signature(expires)
}
func (access *Access) Valid(session string) bool {
	expires, signature, ok := strings.Cut(session, ".")
	if !ok {
		return false
	}
	timestamp, err := strconv.ParseInt(expires, 10, 64)
	return err == nil && timestamp > access.now().Unix() && hmac.Equal([]byte(signature), []byte(access.signature(expires)))
}
