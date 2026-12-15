package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/wellora/wellora/services/api/internal/auth"
	"github.com/wellora/wellora/services/api/internal/domain"
	"github.com/wellora/wellora/services/api/internal/store"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type demoLoginRequest struct {
	Role domain.Role `json:"role"`
}

type organizationDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type meDTO struct {
	ID               string          `json:"id"`
	Email            string          `json:"email"`
	Role             domain.Role     `json:"role"`
	MemberID         *string         `json:"member_id"`
	MemberExternalID *string         `json:"member_external_id"`
	Organization     organizationDTO `json:"organization"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.allow(r.RemoteAddr, time.Now()) {
		writeError(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "Слишком много попыток входа. Повторите позже.", nil)
		return
	}

	var request loginRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	request.Email = strings.TrimSpace(strings.ToLower(request.Email))
	if request.Email == "" || request.Password == "" {
		writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Введите email и пароль", map[string]string{
			"email":    "Обязательное поле",
			"password": "Обязательное поле",
		})
		return
	}

	user, err := s.store.GetUserByEmail(r.Context(), request.Email)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось проверить учётную запись", nil)
		return
	}

	if err != nil || !auth.CheckPassword(user.PasswordHash, request.Password) {
		writeError(w, r, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Неверный email или пароль", nil)
		return
	}

	s.completeLogin(w, r, user, "login")
}

func (s *Server) handleDemoLogin(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.DemoMode {
		writeError(w, r, http.StatusForbidden, "DEMO_DISABLED", "Демонстрационный вход отключён", nil)
		return
	}

	var request demoLoginRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	switch request.Role {
	case domain.RoleEmployee, domain.RoleEmployer, domain.RoleInsurer:
	default:
		writeError(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Неизвестная роль", nil)
		return
	}

	user, err := s.store.GetDemoUser(r.Context(), request.Role)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, r, http.StatusNotFound, "DEMO_NOT_SEEDED", "Демо-данные не загружены. Выполните make import.", nil)
		return
	}
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить учётную запись", nil)
		return
	}

	s.completeLogin(w, r, user, "demo_login")
}

func (s *Server) completeLogin(w http.ResponseWriter, r *http.Request, user domain.User, event string) {
	access, refresh, err := s.tokens.Issue(user)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось создать сессию", nil)
		return
	}

	s.setSessionCookies(w, access, refresh)
	s.store.RecordAudit(r.Context(), store.Audit{
		OrganizationID: &user.OrganizationID,
		UserID:         &user.ID,
		EventType:      event,
		Metadata:       map[string]any{"role": user.Role},
	})

	s.writeMe(w, r, identityForUser(user))
}

func (s *Server) handleRefresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookie)
	if err != nil {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется повторный вход", nil)
		return
	}

	identity, err := s.tokens.Parse(cookie.Value, "refresh")
	if err != nil {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Сессия истекла", nil)
		return
	}

	user, err := s.store.GetSessionUser(r.Context(), identity.UserID, identity.OrganizationID, identity.Role, identity.MemberID)
	if err != nil {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Учётная запись недоступна", nil)
		return
	}

	access, refresh, err := s.tokens.Issue(user)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось обновить сессию", nil)
		return
	}

	s.setSessionCookies(w, access, refresh)
	s.writeMe(w, r, identityForUser(user))
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.setSessionCookies(w, "", "")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	identity, ok := identityFrom(r.Context())
	if !ok {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется вход в систему", nil)
		return
	}

	s.writeMe(w, r, identity)
}

func (s *Server) writeMe(w http.ResponseWriter, r *http.Request, identity auth.Identity) {
	organization, err := s.store.GetOrganization(r.Context(), identity.OrganizationID)
	if err != nil {
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Не удалось загрузить организацию", nil)
		return
	}

	response := meDTO{
		ID:       identity.UserID,
		Email:    identity.Email,
		Role:     identity.Role,
		MemberID: identity.MemberID,
		Organization: organizationDTO{
			ID:   organization.ID,
			Name: organization.Name,
			Slug: organization.Slug,
		},
	}
	if identity.MemberID != nil {
		if member, err := s.store.GetMember(r.Context(), identity.OrganizationID, *identity.MemberID); err == nil {
			response.MemberExternalID = &member.ExternalID
		}
	}

	writeJSON(w, http.StatusOK, response)
}

func (s *Server) setSessionCookies(w http.ResponseWriter, access, refresh string) {
	set := func(name, value, path string, ttl time.Duration) {
		maxAge := int(ttl.Seconds())
		if value == "" {
			maxAge = -1
		}
		http.SetCookie(w, &http.Cookie{
			Name: name, Value: value, Path: path, MaxAge: maxAge,
			HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
		})
	}
	set(accessCookie, access, "/", s.cfg.AccessTokenTTL)
	set(refreshCookie, refresh, "/api/v1/auth", s.cfg.RefreshTokenTTL)
}
