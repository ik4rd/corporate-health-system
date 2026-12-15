package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wellora/wellora/services/api/internal/auth"
	"github.com/wellora/wellora/services/api/internal/config"
	"github.com/wellora/wellora/services/api/internal/domain"
)

func withIdentity(request *http.Request, role domain.Role) *http.Request {
	identity := auth.Identity{UserID: "user", OrganizationID: "org", Role: role}
	return request.WithContext(context.WithValue(request.Context(), identityKey{}, identity))
}

func TestSurveyBodyRequiresOneObject(t *testing.T) {
	for _, body := range []string{`null`, `{} {}`, `{} junk`, `{}` + strings.Repeat(" ", 1<<20)} {
		r := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(body))
		w := httptest.NewRecorder()
		if decodeJSON(w, r, &surveyInput{}) || w.Code != http.StatusBadRequest {
			t.Errorf("accepted %.20q (%d bytes)", body, len(body))
		}
	}
}

func TestErrorRequestID(t *testing.T) {
	s := New(config.Config{}, slog.Default(), nil, nil, nil)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/me", nil))
	var response errorEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Error.RequestID == "" || response.Error.RequestID != w.Header().Get("X-Request-ID") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected response: %v %v", response, w.Header())
	}
}

func TestLoginWindow(t *testing.T) {
	now := time.Now()
	l := newLoginLimiter(1, time.Minute)
	if !l.allow("127.0.0.1:1000", now) || l.allow("127.0.0.1:1001", now) {
		t.Error("new connection should share the same limit")
	}
	if !l.allow("127.0.0.2", now.Add(time.Minute)) || len(l.attempts) != 1 {
		t.Error("expired login windows were retained")
	}
}

func TestRequireRoleAllowsMatchingRole(t *testing.T) {
	server := &Server{}
	called := false
	handler := server.requireRole(domain.RoleEmployee)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	response := httptest.NewRecorder()
	request := withIdentity(httptest.NewRequest(http.MethodGet, "/", nil), domain.RoleEmployee)
	handler.ServeHTTP(response, request)
	if !called || response.Code != http.StatusOK {
		t.Fatalf("expected handler to be called, status=%d", response.Code)
	}
}

func TestRequireRoleRejectsForeignRole(t *testing.T) {
	server := &Server{}
	handler := server.requireRole(domain.RoleEmployer)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler must not be called")
	}))
	response := httptest.NewRecorder()
	request := withIdentity(httptest.NewRequest(http.MethodGet, "/", nil), domain.RoleEmployee)
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", response.Code)
	}
}

func TestRequireAuthWithoutCookie(t *testing.T) {
	server := &Server{}
	handler := server.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler must not be called")
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", response.Code)
	}
}

func TestOriginCheckAllowsNormalPost(t *testing.T) {
	for _, tc := range []struct {
		name, baseURL, origin string
	}{
		{"same origin", "http://localhost:3000", "http://localhost:3000"},
		{"same origin on default port", "https://wellora.example:443", "https://wellora.example"},
		{"client without origin", "https://wellora.example", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := &Server{cfg: config.Config{BaseURL: tc.baseURL}}
			handler := server.originCheck(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			request := httptest.NewRequest(http.MethodPost, tc.baseURL+"/api/v1/auth/logout", nil)
			if tc.origin != "" {
				request.Header.Set("Origin", tc.origin)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want 204", response.Code)
			}
		})
	}
}

func TestSessionCookiesKeepScope(t *testing.T) {
	server := &Server{cfg: config.Config{
		CookieSecure: true, AccessTokenTTL: 15 * time.Minute, RefreshTokenTTL: 24 * time.Hour,
	}}
	tokens := auth.NewManager("test-signing-key", server.cfg.AccessTokenTTL, server.cfg.RefreshTokenTTL)
	access, refresh, err := tokens.Issue(domain.User{
		ID: "user", OrganizationID: "org", Email: "user@example.org", Role: domain.RoleEmployer, IsActive: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	server.setSessionCookies(response, access, refresh)
	cookies := response.Result().Cookies()
	if len(cookies) != 2 {
		t.Fatalf("got %d session cookies, want 2", len(cookies))
	}
	wants := map[string]struct {
		value, path string
		maxAge      int
	}{
		accessCookie:  {access, "/", 900},
		refreshCookie: {refresh, "/api/v1/auth", 86400},
	}
	for _, cookie := range cookies {
		want, ok := wants[cookie.Name]
		if !ok {
			t.Errorf("unexpected cookie %q", cookie.Name)
			continue
		}
		delete(wants, cookie.Name)
		if cookie.Value != want.value || cookie.Path != want.path || cookie.MaxAge != want.maxAge {
			t.Errorf("unexpected value, path, or lifetime for %s cookie", cookie.Name)
		}
		if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Domain != "" {
			t.Errorf("missing browser protections for %s cookie", cookie.Name)
		}
	}
}
