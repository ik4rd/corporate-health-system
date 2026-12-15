package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/wellora/wellora/services/api/internal/auth"
	"github.com/wellora/wellora/services/api/internal/domain"
)

type identityKey struct{}

const (
	accessCookie  = "wellora_access"
	refreshCookie = "wellora_refresh"
)

func identityFrom(ctx context.Context) (auth.Identity, bool) {
	identity, ok := ctx.Value(identityKey{}).(auth.Identity)

	return identity, ok
}

func identityForUser(user domain.User) auth.Identity {
	return auth.Identity{
		UserID:         user.ID,
		OrganizationID: user.OrganizationID,
		MemberID:       user.MemberID,
		Role:           user.Role,
		Email:          user.Email,
	}
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(accessCookie)
		if err != nil {
			writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется вход в систему", nil)
			return
		}
		identity, err := s.tokens.Parse(cookie.Value, "access")
		if err != nil {
			writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Сессия истекла", nil)
			return
		}
		user, err := s.store.GetSessionUser(r.Context(), identity.UserID, identity.OrganizationID, identity.Role, identity.MemberID)
		if err != nil {
			writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Учётная запись недоступна", nil)
			return
		}
		ctx := context.WithValue(r.Context(), identityKey{}, identityForUser(user))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) requireRole(role domain.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			identity, ok := identityFrom(r.Context())
			if !ok {
				writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется вход в систему", nil)
				return
			}
			if identity.Role != role {
				writeError(w, r, http.StatusForbidden, "FORBIDDEN", "Недостаточно прав для этого раздела", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				s.log.Error("panic", "request_id", w.Header().Get("X-Request-ID"))
				writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка сервера", nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) originCheck(next http.Handler) http.Handler {
	base := s.cfg.BaseURL
	defaultPort := ":80"
	if strings.HasPrefix(base, "https://") {
		defaultPort = ":443"
	}

	browserOrigin := strings.TrimSuffix(base, defaultPort)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			origin := r.Header.Get("Origin")
			if origin != "" && !strings.EqualFold(origin, base) && !strings.EqualFold(origin, browserOrigin) {
				writeError(w, r, http.StatusForbidden, "CSRF_REJECTED", "Источник запроса не разрешён", nil)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
