package models

// FHIRPatient:- FHIR Patient resource structure
type FHIRPatient struct {
	ResourceType string           `json:"resourceType"`
	ID           string           `json:"id,omitempty"`
	Identifier   []FHIRIdentifier `json:"identifier,omitempty"`
	Name         []FHIRName       `json:"name,omitempty"`
	Telecom      []FHIRTelecom    `json:"telecom,omitempty"`
	Gender       string           `json:"gender,omitempty"`
	BirthDate    string           `json:"birthDate,omitempty"`
	Address      []FHIRAddress    `json:"address,omitempty"`
	Contact      []FHIRContact    `json:"contact,omitempty"`
	Extension    []FHIRExtension  `json:"extension,omitempty"`
	Active       bool             `json:"active,omitempty"`
}

type FHIRIdentifier struct {
	System string              `json:"system,omitempty"`
	Value  string              `json:"value,omitempty"`
	Type   FHIRCodeableConcept `json:"type,omitempty"`
}

type FHIRName struct {
	Use    string   `json:"use,omitempty"`
	Family string   `json:"family,omitempty"`
	Given  []string `json:"given,omitempty"`
}

type FHIRTelecom struct {
	System string `json:"system,omitempty"`
	Value  string `json:"value,omitempty"`
	Use    string `json:"use,omitempty"`
}

type FHIRAddress struct {
	Use       string          `json:"use,omitempty"`
	Type      string          `json:"type,omitempty"`
	Text      string          `json:"text,omitempty"`
	Extension []FHIRExtension `json:"extension,omitempty"`
}

type FHIRContact struct {
	Relationship []FHIRCodeableConcept `json:"relationship,omitempty"`
	Name         FHIRName              `json:"name,omitempty"`
	Telecom      []FHIRTelecom         `json:"telecom,omitempty"`
}

type FHIRExtension struct {
	URL          string          `json:"url"`
	ValueString  string          `json:"valueString,omitempty"`
	ValueBoolean bool            `json:"valueBoolean,omitempty"`
	ValueInteger int             `json:"valueInteger,omitempty"`
	Extension    []FHIRExtension `json:"extension,omitempty"`
}

type FHIRCodeableConcept struct {
	Coding []FHIRCoding `json:"coding,omitempty"`
}

type FHIRCoding struct {
	System  string `json:"system,omitempty"`
	Code    string `json:"code,omitempty"`
	Display string `json:"display,omitempty"`
}
