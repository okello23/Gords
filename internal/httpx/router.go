package httpx

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/okello23/Gords/internal/config"
	"github.com/okello23/Gords/internal/handlers"
)

func NewRouter(cfg config.Config, h handlers.HandlerSet) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(time.Duration(cfg.RequestTimeoutMs) * time.Millisecond))
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("X-XSS-Protection", "0")
			next.ServeHTTP(w, r)
		})
	})

	auth := NewAuth(cfg)
	r.Group(func(pr chi.Router) {
		pr.Use(auth.Middleware)
		pr.Get("/health", h.Health)
		pr.Post("/fhir/Patient", h.CreatePatient)
		pr.Get("/fhir/Patient", h.SearchPatient)
		pr.Get("/fhir/Patient/{id}", h.GetPatient)
		pr.Put("/fhir/Patient/{id}", h.UpdatePatient)
		pr.Delete("/fhir/Patient/{id}", h.DeletePatient)
		pr.Post("/hl7/v2/ingest", h.HL7Ingest)
	})
	return r
}
