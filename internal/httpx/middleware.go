package httpx

import (
	"net/http"
	"strings"

	"github.com/okello23/Gords/internal/config"
	"github.com/okello23/Gords/pkg/response"
)

type Auth struct{ cfg config.Config }

func NewAuth(cfg config.Config) Auth { return Auth{cfg: cfg} }

func (a Auth) Middleware(next http.Handler) http.Handler {
	if strings.TrimSpace(a.cfg.APIKey) == "" && strings.TrimSpace(a.cfg.JWTSecret) == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if key := r.Header.Get("X-API-Key"); key != "" && subtleEqual(key, a.cfg.APIKey) {
			next.ServeHTTP(w, r)
			return
		}
		if auth := r.Header.Get("Authorization"); strings.HasPrefix(strings.ToLower(auth), "bearer ") && strings.TrimSpace(auth[7:]) != "" {
			// TODO: verify JWT signature/claims if JWTSecret provided
			next.ServeHTTP(w, r)
			return
		}
		response.WriteOO(w, http.StatusUnauthorized, "error", "forbidden", "unauthorized: missing/invalid credentials")
	})
}

func subtleEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var v byte
	for i := 0; i < len(a); i++ {
		v |= a[i] ^ b[i]
	}
	return v == 0
}
