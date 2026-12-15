package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/wellora/wellora/services/api/internal/domain"
)

var ErrInvalidToken = errors.New("invalid token")

type Identity struct {
	UserID         string
	OrganizationID string
	MemberID       *string
	Role           domain.Role
	Email          string
}

type Claims struct {
	OrganizationID string      `json:"org_id"`
	MemberID       string      `json:"member_id,omitempty"`
	Role           domain.Role `json:"role"`
	Email          string      `json:"email"`
	Kind           string      `json:"kind"`
	jwt.RegisteredClaims
}

type Manager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewManager(secret string, accessTTL, refreshTTL time.Duration) *Manager {
	return &Manager{secret: []byte(secret), accessTTL: accessTTL, refreshTTL: refreshTTL}
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	return string(hash), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (m *Manager) Issue(user domain.User) (string, string, error) {
	access, err := m.sign(user, "access", m.accessTTL)
	if err != nil {
		return "", "", err
	}

	refresh, err := m.sign(user, "refresh", m.refreshTTL)
	if err != nil {
		return "", "", err
	}

	return access, refresh, nil
}

func (m *Manager) sign(user domain.User, kind string, ttl time.Duration) (string, error) {
	now := time.Now().UTC()
	claims := Claims{
		OrganizationID: user.OrganizationID,
		Role:           user.Role,
		Email:          user.Email,
		Kind:           kind,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	if user.MemberID != nil {
		claims.MemberID = *user.MemberID
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

func (m *Manager) Parse(token string, expectedKind string) (Identity, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	})
	if err != nil || !parsed.Valid {
		return Identity{}, ErrInvalidToken
	}

	claims, ok := parsed.Claims.(*Claims)
	if !ok || claims.Kind != expectedKind {
		return Identity{}, ErrInvalidToken
	}

	identity := Identity{
		UserID:         claims.Subject,
		OrganizationID: claims.OrganizationID,
		Role:           claims.Role,
		Email:          claims.Email,
	}
	if claims.MemberID != "" {
		identity.MemberID = &claims.MemberID
	}

	return identity, nil
}
