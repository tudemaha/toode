package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	CookieName   = "toode_admin_session"
	tokenVersion = "v1"
)

type Manager struct {
	key          []byte
	wantUserHash []byte
	wantPassHash []byte
	ttl          time.Duration
	now          func() time.Time
}

func (m *Manager) mac(payload string) []byte {
	h := hmac.New(sha256.New, m.key)
	h.Write([]byte(payload))
	return h.Sum(nil)
}

func (m *Manager) Issue() string {
	payload := tokenVersion + ":" + strconv.FormatInt(m.now().Unix(), 10)
	sig := base64.RawURLEncoding.EncodeToString(m.mac(payload))
	return payload + ":" + sig
}

func (m *Manager) Valid(token string) bool {
	if token == "" {
		return false
	}

	parts := strings.Split(token, ":")
	if len(parts) != 3 || parts[0] != tokenVersion {
		return false
	}

	gotSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}

	payload := parts[0] + ":" + parts[1]
	if !hmac.Equal(gotSig, m.mac(payload)) {
		return false
	}

	issuedAt, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return false
	}

	return issuedAt <= m.now().Unix() && m.now().Sub(time.Unix(issuedAt, 0)) <= m.ttl
}

func (m *Manager) Cookie(token string, secure bool) *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/admin",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(m.ttl.Seconds()),
	}
}

func (m *Manager) ClearCookie() *http.Cookie {
	return &http.Cookie{
		Name: CookieName, Value: "", Path: "/admin",
		HttpOnly: true, MaxAge: -1, SameSite: http.SameSiteLaxMode,
	}
}

func (m *Manager) IsAuthenticated(r *http.Request) bool {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return false
	}

	return m.Valid(c.Value)
}

func (m *Manager) CheckPassword(gotUser, gotPass string) bool {
	userSum := sha256.Sum256([]byte(gotUser))
	passSum := sha256.Sum256([]byte(gotPass))

	userOK := subtle.ConstantTimeCompare(userSum[:], m.wantUserHash)
	passOK := subtle.ConstantTimeCompare(passSum[:], m.wantPassHash)

	return (userOK & passOK) == 1
}

func NewManager(username, password string, ttl time.Duration) *Manager {
	kdf := hmac.New(sha256.New, []byte("toode-session-kdf"))
	kdf.Write([]byte(username + ":" + password))

	wantUser := sha256.Sum256([]byte(username))
	wantPass := sha256.Sum256([]byte(password))

	return &Manager{
		key:          kdf.Sum(nil),
		ttl:          ttl,
		wantUserHash: wantUser[:],
		wantPassHash: wantPass[:],
		now:          time.Now,
	}
}
