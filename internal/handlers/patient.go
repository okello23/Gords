package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/okello23/Gords/internal/db"
	"github.com/okello23/Gords/internal/fhir"
	"github.com/okello23/Gords/internal/response"
)

type HandlerSet struct {
	Pool     *db.Pool
	Patients *db.PatientRepo
	MaxBody  int64
	Ingest   HL7Queue // provided by internal/ingest
}

type HL7Queue interface{ Enqueue(job any) bool }

func (h HandlerSet) CreatePatient(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	body := http.MaxBytesReader(w, r.Body, h.MaxBody)
	defer body.Close()
	raw, err := io.ReadAll(body)
	if err != nil {
		response.WriteOO(w, http.StatusBadRequest, "error", "structure", "failed to read body")
		return
	}
	var p fhir.Patient
	if err := json.Unmarshal(raw, &p); err != nil {
		response.WriteOO(w, http.StatusBadRequest, "error", "structure", "invalid JSON")
		return
	}
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	if err := fhir.ValidatePatient(&p); err != nil {
		response.WriteOO(w, http.StatusUnprocessableEntity, "error", "value", err.Error())
		return
	}
	name, gender, dob := fhir.ExtractSearchFields(&p)
	version, updated, err := h.Patients.InsertOrUpdate(ctx, p.ID, raw, name, gender, dob)
	if err != nil {
		response.WriteOO(w, http.StatusInternalServerError, "error", "exception", "failed to persist patient")
		return
	}
	if p.Meta == nil {
		p.Meta = &fhir.PatientMeta{}
	}
	p.Meta.VersionID, p.Meta.LastUpdated = strconv.Itoa(version), updated.UTC()
	w.Header().Set("ETag", response.MakeETag(version, updated))
	w.Header().Set("Location", "/fhir/Patient/"+p.ID)
	response.WriteJSON(w, http.StatusCreated, p, true)
}

func (h HandlerSet) GetPatient(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	raw, version, updated, err := h.Patients.Get(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.WriteOO(w, http.StatusNotFound, "error", "not-found", "patient not found")
			return
		}
		response.WriteOO(w, http.StatusInternalServerError, "error", "exception", "failed to load patient")
		return
	}
	w.Header().Set("ETag", response.MakeETag(version, updated))
	w.Header().Set("Content-Type", fhir.FHIRContentType)
	w.WriteHeader(http.StatusOK)
	w.Write(raw)
}

func (h HandlerSet) UpdatePatient(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	body := http.MaxBytesReader(w, r.Body, h.MaxBody)
	defer body.Close()
	raw, err := io.ReadAll(body)
	if err != nil {
		response.WriteOO(w, http.StatusBadRequest, "error", "structure", "failed to read body")
		return
	}
	var p fhir.Patient
	if err := json.Unmarshal(raw, &p); err != nil {
		response.WriteOO(w, http.StatusBadRequest, "error", "structure", "invalid JSON")
		return
	}
	p.ID = id
	if err := fhir.ValidatePatient(&p); err != nil {
		response.WriteOO(w, http.StatusUnprocessableEntity, "error", "value", err.Error())
		return
	}
	name, gender, dob := fhir.ExtractSearchFields(&p)
	version, updated, err := h.Patients.InsertOrUpdate(ctx, id, raw, name, gender, dob)
	if err != nil {
		response.WriteOO(w, http.StatusInternalServerError, "error", "exception", "failed to update patient")
		return
	}
	if p.Meta == nil {
		p.Meta = &fhir.PatientMeta{}
	}
	p.Meta.VersionID, p.Meta.LastUpdated = strconv.Itoa(version), updated.UTC()
	w.Header().Set("ETag", response.MakeETag(version, updated))
	response.WriteJSON(w, http.StatusOK, p, true)
}

func (h HandlerSet) DeletePatient(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	if err := h.Patients.Delete(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.WriteOO(w, http.StatusNotFound, "error", "not-found", "patient not found")
			return
		}
		response.WriteOO(w, http.StatusInternalServerError, "error", "exception", "failed to delete patient")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var regexpBirthDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func (h HandlerSet) SearchPatient(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	gender := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("gender")))
	birth := strings.TrimSpace(r.URL.Query().Get("birthdate"))
	if birth != "" && !regexpBirthDate.MatchString(birth) {
		response.WriteOO(w, http.StatusBadRequest, "error", "value", "birthdate must be YYYY-MM-DD")
		return
	}
	rows, err := h.Patients.Search(ctx, name, gender, birth, 100)
	if err != nil {
		response.WriteOO(w, http.StatusInternalServerError, "error", "exception", "search failed")
		return
	}
	entries := make([]map[string]any, 0, len(rows))
	for _, raw := range rows {
		var res map[string]any
		if json.Unmarshal(raw, &res) == nil {
			entries = append(entries, map[string]any{"resource": res})
		}
	}
	bundle := map[string]any{"resourceType": "Bundle", "type": "searchset", "total": len(entries), "entry": entries}
	response.WriteJSON(w, http.StatusOK, bundle, true)
}
