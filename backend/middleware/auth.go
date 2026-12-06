package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

const (
	sessionCookieName = "scankart_session"
	userIDContextKey  = "user_id"
	sessionDuration   = 7 * 24 * time.Hour
)

type sessionPayload struct {
	UserID int64 `json:"uid"`
	Exp    int64 `json:"exp"`
}

type SessionManager struct {
	secret []byte
	secure bool
}

func NewSessionManager(secret string, secure bool) *SessionManager {
	return &SessionManager{
		secret: []byte(secret),
		secure: secure,
	}
}

func (sm *SessionManager) SetSessionCookie(c echo.Context, userID int64) error {
	payload := sessionPayload{
		UserID: userID,
		Exp:    time.Now().Add(sessionDuration).Unix(),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	encoded := base64.RawURLEncoding.EncodeToString(raw)
	sig := sm.sign(encoded)
	token := encoded + "." + sig

	c.SetCookie(&http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   sm.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionDuration.Seconds()),
	})
	return nil
}

func (sm *SessionManager) ClearSessionCookie(c echo.Context) {
	c.SetCookie(&http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   sm.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (sm *SessionManager) RequireAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		cookie, err := c.Cookie(sessionCookieName)
		if err != nil || cookie.Value == "" {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Authentication required"})
		}

		userID, ok := sm.verifyToken(cookie.Value)
		if !ok {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid or expired session"})
		}

		c.Set(userIDContextKey, userID)
		return next(c)
	}
}

func GetUserID(c echo.Context) (int64, bool) {
	val := c.Get(userIDContextKey)
	id, ok := val.(int64)
	return id, ok
}

func (sm *SessionManager) verifyToken(token string) (int64, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return 0, false
	}

	encoded, providedSig := parts[0], parts[1]
	expectedSig := sm.sign(encoded)
	if !hmac.Equal([]byte(providedSig), []byte(expectedSig)) {
		return 0, false
	}

	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return 0, false
	}

	var payload sessionPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return 0, false
	}

	if payload.UserID <= 0 || time.Now().Unix() > payload.Exp {
		return 0, false
	}

	return payload.UserID, true
}

func (sm *SessionManager) sign(data string) string {
	mac := hmac.New(sha256.New, sm.secret)
	mac.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
