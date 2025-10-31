package fhir

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

var (
	genderSet = map[string]struct{}{"male": {}, "female": {}, "other": {}, "unknown": {}}
	dateRe    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	nameRe    = regexp.MustCompile(`^[\p{L} .,'-]{1,100}$`)
)

func ValidatePatient(p *Patient) error {
	if p.ResourceType != "Patient" { return errors.New("resourceType must be 'Patient'") }
	if len(p.Name) == 0 { return errors.New("at least one name is required") }
	primary := p.Name[0]
	if primary.Family == "" && len(primary.Given) == 0 { return errors.New("name.family or name.given is required") }
	if primary.Family != "" && !nameRe.MatchString(primary.Family) { return errors.New("name.family invalid") }
	if len(primary.Given) > 0 { g := primary.Given[0]; if g == "" || !nameRe.MatchString(g) { return errors.New("name.given[0] invalid") } }
	if p.Gender != "" { if _, ok := genderSet[strings.ToLower(p.Gender)]; !ok { return errors.New("gender must be male|female|other|unknown") } }
	if p.BirthDate != "" { if !dateRe.MatchString(p.BirthDate) { return errors.New("birthDate must be YYYY-MM-DD") }; if _, err := time.Parse("2006-01-02", p.BirthDate); err != nil { return errors.New("birthDate invalid date") } }
	return nil
}

func ExtractSearchFields(p *Patient) (name, gender string, dob *time.Time) {
	if len(p.Name) > 0 { family := strings.TrimSpace(p.Name[0].Family); given := ""; if len(p.Name[0].Given) > 0 { given = strings.TrimSpace(p.Name[0].Given[0]) }; name = strings.TrimSpace(strings.Join([]string{given, family}, " ")) }
	gender = strings.ToLower(p.Gender)
	if p.BirthDate != "" { if t, err := time.Parse("2006-01-02", p.BirthDate); err == nil { dob = &t } }
	return
}

// HL7 -> FHIR Patient (PID-5,7,8)
func HL7ToPatient(hl7 string) (*Patient, error) {
	segs := splitHL7Segments(hl7)
	var pid []string
	for _, s := range segs { if strings.HasPrefix(s, "PID|") { pid = strings.Split(s, "|"); break } }
	if len(pid) == 0 { return nil, errors.New("PID segment not found") }
	var family, given, gender, birth string
	if len(pid) > 5 { nameComp := strings.Split(pid[5], "^"); if len(nameComp) > 0 { family = nameComp[0] }; if len(nameComp) > 1 { given = nameComp[1] } }
	if len(pid) > 7 { if len(pid[7]) >= 8 { birth = pid[7][0:4]+"-"+pid[7][4:6]+"-"+pid[7][6:8] } }
	if len(pid) > 8 { switch strings.ToUpper(strings.TrimSpace(pid[8])) { case "M": gender = "male"; case "F": gender = "female"; case "O": gender = "other"; default: gender = "unknown" } }
	p := &Patient{ResourceType: "Patient", Name: []HumanName{{Family: family, Given: []string{given}}}, Gender: gender, BirthDate: birth}
	if err := ValidatePatient(p); err != nil { return nil, err }
	return p, nil
}

func splitHL7Segments(msg string) []string {
	msg = strings.ReplaceAll(msg, "\r\n", "\n")
	msg = strings.ReplaceAll(msg, "\r", "\n")
	parts := strings.Split(msg, "\n")
	out := make([]string, 0, len(parts))
	for _, p := range parts { p = strings.TrimSpace(p); if p != "" { out = append(out, p) } }
	return out
}
