package handlers

import (
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/okello23/Gords/internal/ingest"
	"github.com/okello23/Gords/internal/response"
)

type HL7Job = ingest.Job

func (h HandlerSet) HL7Ingest(w http.ResponseWriter, r *http.Request) {
	body := http.MaxBytesReader(w, r.Body, h.MaxBody)
	defer body.Close()
	b, err := io.ReadAll(body)
	if err != nil {
		response.WriteOO(w, http.StatusBadRequest, "error", "structure", "failed to read body")
		return
	}
	msg := strings.TrimSpace(string(b))
	if msg == "" {
		response.WriteOO(w, http.StatusBadRequest, "error", "value", "empty HL7 message")
		return
	}
	id := uuid.New().String()
	if ok := h.Ingest.Enqueue(ingest.Job{ID: id, Message: msg, ReceivedAt: time.Now()}); !ok {
		response.WriteOO(w, http.StatusTooManyRequests, "error", "throttled", "ingestion queue is full; try later")
		return
	}
	response.WriteJSON(w, http.StatusAccepted, map[string]any{
		"resourceType": "OperationOutcome",
		"issue":        []map[string]string{{"severity": "information", "code": "informational", "diagnostics": "ingestion accepted"}},
		"extension":    []map[string]string{{"url": "urn:uuid", "valueString": id}},
	}, true)
}
