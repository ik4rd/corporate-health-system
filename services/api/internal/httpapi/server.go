package httpapi

import (
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/wellora/wellora/services/api/internal/auth"
	"github.com/wellora/wellora/services/api/internal/config"
	"github.com/wellora/wellora/services/api/internal/domain"
	"github.com/wellora/wellora/services/api/internal/logging"
	"github.com/wellora/wellora/services/api/internal/risks"
	"github.com/wellora/wellora/services/api/internal/store"
)

type Server struct {
	cfg     config.Config
	log     *slog.Logger
	store   *store.Store
	tokens  *auth.Manager
	risks   *risks.Service
	limiter *loginLimiter
}

func New(
	cfg config.Config,
	logger *slog.Logger,
	store *store.Store,
	tokens *auth.Manager,
	risksService *risks.Service,
) *Server {
	return &Server{
		cfg:     cfg,
		log:     logger,
		store:   store,
		tokens:  tokens,
		risks:   risksService,
		limiter: newLoginLimiter(10, time.Minute),
	}
}

func (s *Server) Handler() http.Handler {
	router := chi.NewRouter()
	router.Use(chimiddleware.RealIP)
	router.Use(logging.RequestLogger(s.log))
	router.Use(s.recoverer)
	router.Use(s.securityHeaders)
	router.Use(s.originCheck)

	router.NotFound(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, http.StatusNotFound, "NOT_FOUND", "Маршрут не найден", nil)
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Метод не поддерживается", nil)
	})

	router.Get("/healthz", s.handleHealth)
	router.Get("/readyz", s.handleReady)

	router.Route("/api/v1", func(r chi.Router) {
		r.Get("/meta", s.handleMeta)
		r.Post("/auth/login", s.handleLogin)
		r.Post("/auth/demo", s.handleDemoLogin)
		r.Post("/auth/refresh", s.handleRefresh)
		r.Post("/auth/logout", s.handleLogout)

		r.Group(func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Get("/me", s.handleMe)

			r.Route("/employee", func(r chi.Router) {
				r.Use(s.requireRole(domain.RoleEmployee))
				r.Get("/profile", s.handleEmployeeProfile)
				r.Put("/profile", s.handleUpdateProfile)
				r.Post("/synthetic-data", s.handleGenerateEmployeeData)
				r.Get("/family", s.handleEmployeeFamily)
				r.Get("/survey", s.handleGetSurvey)
				r.Put("/survey", s.handlePutSurvey)
				r.Post("/survey/complete", s.handleCompleteSurvey)
				r.Get("/wearables", s.handleWearables)
				r.Get("/observations", s.handleObservations)
				r.Post("/risks/findrisc/calculate", s.handleCalculateRisk)
				r.Get("/risks/latest", s.handleLatestRisk)
				r.Get("/risks/history", s.handleRiskHistory)
				r.Get("/recommendations", s.handleRecommendations)
			})

			r.Route("/employer", func(r chi.Router) {
				r.Use(s.requireRole(domain.RoleEmployer))
				r.Get("/overview", s.handleOverview)
				r.Get("/risk-distribution", s.handleRiskDistribution)
				r.Get("/risk-factors", s.handleRiskFactors)
				r.Get("/cohorts", s.handleCohorts)
				r.Get("/trends", s.handleTrends)
				r.Post("/scenarios/simulate", s.handleSimulateScenario)
				r.Post("/synthetic-data", s.handleGenerateEmployerData)
				r.Get("/data-quality", s.handleOverview)
				r.Get("/programs", s.handlePrograms)
			})

			r.Route("/insurer", func(r chi.Router) {
				r.Use(s.requireRole(domain.RoleInsurer))
				r.Get("/overview", s.handleOverview)
				r.Get("/programs", s.handlePrograms)
				r.Post("/cost-scenarios/calculate", s.handleCalculateScenario)
				r.Post("/cost-scenarios", s.handleSaveScenario)
				r.Get("/cost-scenarios", s.handleListScenarios)
				r.Get("/cost-scenarios/{id}", s.handleGetScenario)
				r.Post("/synthetic-data", s.handleGenerateInsurerData)
			})
		})
	})

	return router
}

type loginLimiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	nextSweep time.Time
	attempts  map[string]limiterWindow
}

type limiterWindow struct {
	count int
	reset time.Time
}

func newLoginLimiter(limit int, window time.Duration) *loginLimiter {
	return &loginLimiter{limit: limit, window: window, attempts: map[string]limiterWindow{}}
}

func (l *loginLimiter) allow(key string, now time.Time) bool {
	if host, _, err := net.SplitHostPort(key); err == nil {
		key = host
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if !now.Before(l.nextSweep) {
		for ip, entry := range l.attempts {
			if !now.Before(entry.reset) {
				delete(l.attempts, ip)
			}
		}
		l.nextSweep = now.Add(l.window)
	}

	current, ok := l.attempts[key]
	if !ok || !now.Before(current.reset) {
		l.attempts[key] = limiterWindow{count: 1, reset: now.Add(l.window)}
		return true
	}
	if current.count >= l.limit {
		return false
	}
	current.count++
	l.attempts[key] = current

	return true
}
