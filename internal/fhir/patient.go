package fhir

import "time"

type OperationOutcome struct {
	ResourceType string                 `json:"resourceType"`
	Issue        []OperationOutcomeItem `json:"issue"`
}

type OperationOutcomeItem struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Details  string `json:"diagnostics,omitempty"`
}

const FHIRContentType = "application/fhir+json"
const FHIRVersion = "4.0.1"

type Patient struct {
	ResourceType string        `json:"resourceType"`
	ID           string        `json:"id,omitempty"`
	Name         []HumanName   `json:"name"`
	Gender       string        `json:"gender,omitempty"`
	BirthDate    string        `json:"birthDate,omitempty"`
	Meta         *PatientMeta  `json:"meta,omitempty"`
	Extension    []any         `json:"extension,omitempty"`
}

type PatientMeta struct {
	VersionID   string    `json:"versionId,omitempty"`
	LastUpdated time.Time `json:"lastUpdated,omitempty"`
}

type HumanName struct {
	Use    string   `json:"use,omitempty"`
	Family string   `json:"family,omitempty"`
	Given  []string `json:"given,omitempty"`
}
