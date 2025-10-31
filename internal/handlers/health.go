package handlers

import (
	"net/http"

	"github.com/okello23/Gords/internal/fhir"
	"github.com/okello23/Gords/internal/response"
)

func (h HandlerSet) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.Pool.Ping(r.Context()); err != nil {
		// response.WriteJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "degraded", "error": err.Error()}, false)
		return
	}
	response.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "fhirVersion": fhir.FHIRVersion}, false)
}
