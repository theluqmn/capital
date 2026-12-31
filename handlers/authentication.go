// handles authentication routes and session middleware
package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"main/services"

	"github.com/labstack/echo/v5"
)

const SessionCookieName = "capital_session"

type contextKey string

const AuthUserContextKey contextKey = "auth_username"

type AuthenticationHandler struct {
	db *sql.DB
	webHandler *WebHandler
	secureCookie bool
}

// create a new authentication handler
func AuthenticationHandlerCreate(db *sql.DB, webHandler *WebHandler, secureCookie bool) *AuthenticationHandler {
	return &AuthenticationHandler{
		db: db,
		webHandler: webHandler,
		secureCookie: secureCookie,
	}
}

// set the session cookie value
func (h *AuthenticationHandler) sessionCookieSet(c *echo.Context, token string, expiresAt time.Time) {
	maxAge := int(time.Until(expiresAt).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}

	c.SetCookie(&http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   h.secureCookie,
	})
}

// clear session cookie
func (h *AuthenticationHandler) sessionCookieClear(c *echo.Context) {
	c.SetCookie(&http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0).UTC(),
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   h.secureCookie,
	})
}

// GET /login
func (h *AuthenticationHandler) LoginGet(c *echo.Context) error {
	if cookie, err := c.Cookie(SessionCookieName); err == nil && cookie.Value != "" {
		if _, valid, err := services.SessionValidate(h.db, cookie.Value); err == nil && valid {
			return c.Redirect(http.StatusSeeOther, "/capital/overview")
		}
	}

	return h.webHandler.RenderLogin(c, "")
}

// POST /login
func (h *AuthenticationHandler) Login(c *echo.Context) error {
	log.Printf("[%s] POST /login", c.RealIP())

	username := strings.TrimSpace(c.FormValue("username"))
	password := c.FormValue("password")

	if username == "" || password == "" {
		return h.webHandler.RenderLogin(c, "Username and password are required.")
	}

	authedUser, err := services.AdminAuthenticate(h.db, username, password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			log.Printf("[%s] Failed login attempt for user %q", c.RealIP(), username)
			return h.webHandler.RenderLogin(c, "Invalid username or password.")
		}
		log.Printf("[%s] Login error: %v", c.RealIP(), err)
		return h.webHandler.RenderLogin(c, "Unable to process login right now.")
	}

	rawToken, expiresAt, err := services.SessionCreate(h.db, authedUser, services.SessionTTL)
	if err != nil {
		log.Printf("[%s] Session create error: %v", c.RealIP(), err)
		return h.webHandler.RenderLogin(c, "Failed to start session.")
	}

	h.sessionCookieSet(c, rawToken, expiresAt)
	log.Printf("[%s] User %q logged in", c.RealIP(), authedUser)
	
	return c.Redirect(http.StatusSeeOther, "/capital/overview")
}

// POST /logout
func (h *AuthenticationHandler) Logout(c *echo.Context) error {
	log.Printf("[%s] POST /logout", c.RealIP())

	if cookie, err := c.Cookie(SessionCookieName); err == nil && cookie.Value != "" {
		if err := services.SessionDelete(h.db, cookie.Value); err != nil {
			log.Printf("[%s] Session delete error: %v", c.RealIP(), err)
		}
	}

	h.sessionCookieClear(c)
	return c.Redirect(http.StatusSeeOther, "/capital/login")
}

// protects routes that requires authentication
func (h *AuthenticationHandler) RequireAuthentication(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		isAPI := strings.HasPrefix(c.Request().URL.Path, "/api/")

		cookie, err := c.Cookie(SessionCookieName)
		if err != nil || cookie.Value == "" {
			if isAPI {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			}
			return c.Redirect(http.StatusSeeOther, "/capital/login")
		}

		username, valid, err := services.SessionValidate(h.db, cookie.Value)
		if err != nil {
			log.Printf("[%s] Session validation error: %v", c.RealIP(), err)
			if isAPI {
				return c.JSON(http.StatusInternalServerError, map[string]string{"error": "session check failed"})
			}
			return c.Redirect(http.StatusSeeOther, "/capital/login")
		}
		if !valid {
			h.sessionCookieClear(c)
			if isAPI {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "session expired or invalid"})
			}
			return c.Redirect(http.StatusSeeOther, "/capital/login")
		}

		ctx := context.WithValue(c.Request().Context(), AuthUserContextKey, username)
		c.SetRequest(c.Request().WithContext(ctx))
		return next(c)
	}
}