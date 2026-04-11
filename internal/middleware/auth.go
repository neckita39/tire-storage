package middleware

import (
	"crypto/rand"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"net/http"
	"sync"
	"time"

	"tire-storage/internal/model"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

func init() {
	// Register types stored in sessions so gob can serialize them.
	gob.Register(0) // int
}

const (
	sessionName       = "tire_session"
	maxLoginAttempts  = 5
	blockDuration     = 15 * time.Minute
	sessionMaxAge     = 8 * 60 * 60 // 8 hours in seconds
)

// loginAttempt tracks failed login attempts for brute-force protection.
type loginAttempt struct {
	count        int
	blockedUntil time.Time
}

// LoginLimiter provides in-memory brute-force protection for login attempts.
type LoginLimiter struct {
	mu       sync.Mutex
	attempts map[string]*loginAttempt
}

// NewLoginLimiter creates a new LoginLimiter.
func NewLoginLimiter() *LoginLimiter {
	return &LoginLimiter{
		attempts: make(map[string]*loginAttempt),
	}
}

// IsBlocked returns true if the given key (IP or username) is currently blocked.
func (l *LoginLimiter) IsBlocked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	a, ok := l.attempts[key]
	if !ok {
		return false
	}

	if !a.blockedUntil.IsZero() && time.Now().Before(a.blockedUntil) {
		return true
	}

	// Block expired — reset
	if !a.blockedUntil.IsZero() && time.Now().After(a.blockedUntil) {
		delete(l.attempts, key)
		return false
	}

	return false
}

// RecordFailure records a failed login attempt. After maxLoginAttempts failures,
// the key is blocked for blockDuration.
func (l *LoginLimiter) RecordFailure(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	a, ok := l.attempts[key]
	if !ok {
		a = &loginAttempt{}
		l.attempts[key] = a
	}

	a.count++
	if a.count >= maxLoginAttempts {
		a.blockedUntil = time.Now().Add(blockDuration)
	}
}

// RecordSuccess resets the failure count for the given key.
func (l *LoginLimiter) RecordSuccess(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	delete(l.attempts, key)
}

// NewSessionStore creates a gorilla/sessions CookieStore with secure defaults.
// Set secureCookie to false for local development without HTTPS.
func NewSessionStore(secretKey string, secureCookie bool) *sessions.CookieStore {
	if secretKey == "" {
		// Generate a random key if none provided
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			panic("failed to generate session secret: " + err.Error())
		}
		secretKey = hex.EncodeToString(b)
	}

	store := sessions.NewCookieStore([]byte(secretKey))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   sessionMaxAge,
		HttpOnly: true,
		Secure:   secureCookie,
		SameSite: http.SameSiteStrictMode,
	}

	return store
}

// CreateSession creates a new authenticated session for the given user.
func CreateSession(c echo.Context, store *sessions.CookieStore, user *model.User) error {
	sess, err := store.Get(c.Request(), sessionName)
	if err != nil {
		// If existing session is corrupt, create a fresh one.
		// store.New may return error but still returns a usable session.
		sess, _ = store.New(c.Request(), sessionName)
	}
	if sess == nil {
		return fmt.Errorf("failed to create session")
	}

	sess.Values["user_id"] = user.ID
	sess.Values["username"] = user.Username
	sess.Values["role"] = user.Role

	return sess.Save(c.Request(), c.Response())
}

// DestroySession removes the current session.
func DestroySession(c echo.Context, store *sessions.CookieStore) error {
	sess, err := store.Get(c.Request(), sessionName)
	if err != nil {
		return err
	}

	sess.Options.MaxAge = -1
	sess.Values = make(map[interface{}]interface{})

	return sess.Save(c.Request(), c.Response())
}

// GetUserFromContext retrieves user information set by RequireAuth middleware.
func GetUserFromContext(c echo.Context) (userID int, username string, role string) {
	if id, ok := c.Get("user_id").(int); ok {
		userID = id
	}
	if u, ok := c.Get("username").(string); ok {
		username = u
	}
	if r, ok := c.Get("role").(string); ok {
		role = r
	}
	return
}

// RequireAuth is middleware that checks for a valid session.
// If not authenticated, it redirects to /login.
// On success, it sets user_id, username, and role in the echo.Context.
func RequireAuth(store *sessions.CookieStore) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			sess, err := store.Get(c.Request(), sessionName)
			if err != nil || sess.IsNew {
				return c.Redirect(http.StatusFound, "/login")
			}

			userID, ok := sess.Values["user_id"].(int)
			if !ok || userID == 0 {
				return c.Redirect(http.StatusFound, "/login")
			}

			username, _ := sess.Values["username"].(string)
			role, _ := sess.Values["role"].(string)

			c.Set("user_id", userID)
			c.Set("username", username)
			c.Set("role", role)

			return next(c)
		}
	}
}

// RequireSuperAdmin is middleware that checks the user has the super_admin role.
// Must be used after RequireAuth.
func RequireSuperAdmin() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role, _ := c.Get("role").(string)
			if role != "super_admin" {
				return c.String(http.StatusForbidden, "Доступ запрещён")
			}
			return next(c)
		}
	}
}

// RequireAuthJSON is middleware that checks for a valid session and returns
// JSON 401 responses instead of redirects. Designed for API endpoints.
func RequireAuthJSON(store *sessions.CookieStore) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			sess, err := store.Get(c.Request(), sessionName)
			if err != nil || sess.IsNew {
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"error": "Не авторизован",
				})
			}

			userID, ok := sess.Values["user_id"].(int)
			if !ok || userID == 0 {
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"error": "Не авторизован",
				})
			}

			username, _ := sess.Values["username"].(string)
			role, _ := sess.Values["role"].(string)

			c.Set("user_id", userID)
			c.Set("username", username)
			c.Set("role", role)

			return next(c)
		}
	}
}

// RequireSuperAdminJSON is middleware that checks the user has the super_admin role
// and returns JSON 403 responses. Must be used after RequireAuthJSON.
func RequireSuperAdminJSON() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role, _ := c.Get("role").(string)
			if role != "super_admin" {
				return c.JSON(http.StatusForbidden, map[string]interface{}{
					"error": "Доступ запрещён",
				})
			}
			return next(c)
		}
	}
}
