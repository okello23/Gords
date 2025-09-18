package utils

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/okello23/Gords/models"
)

// ConvertFhirToJson converts a FHIR Patient resource to your application's Patient model
func ConvertFhirToJson(fhirPatient models.FHIRPatient) (models.Patient, error) {
	var patient models.Patient

	// Extract names from FHIR name array
	if len(fhirPatient.Name) > 0 {
		name := fhirPatient.Name[0]
		patient.LastName = name.Family
		if len(name.Given) > 0 {
			patient.FirstName = name.Given[0]
			if len(name.Given) > 1 {
				otherNames := strings.Join(name.Given[1:], " ")
				patient.OtherNames = &otherNames
			}
		}
		fmt.Printf("DEBUG: Extracted name => %s %s %v\n", patient.FirstName, patient.LastName, patient.OtherNames)
	}

	// Extract identifiers - use the FHIR ID as patient_number
	if fhirPatient.ID != "" {
		patient.PatientNumber = fhirPatient.ID
		fmt.Printf("DEBUG: Extracted patient_number from ID => %s\n", patient.PatientNumber)
	} else {
		for _, identifier := range fhirPatient.Identifier {
			if getIdentifierType(identifier.Type) == "MR" {
				patient.PatientNumber = identifier.Value
				fmt.Printf("DEBUG: Extracted patient_number from Identifier => %s\n", patient.PatientNumber)
				break
			}
		}
	}

	// Extract telecom (phone, email)
	for _, telecom := range fhirPatient.Telecom {
		switch telecom.System {
		case "phone":
			phone := telecom.Value
			patient.Phone = &phone
			fmt.Printf("DEBUG: Extracted phone => %s\n", phone)
		case "email":
			email := telecom.Value
			patient.Email = &email
			fmt.Printf("DEBUG: Extracted email => %s\n", email)
		}
	}

	// Extract basic info
	patient.Gender = mapFHIRGenderToApp(fhirPatient.Gender)
	patient.DOB = fhirPatient.BirthDate
	patient.Age = calculateAge(fhirPatient.BirthDate)
	patient.Status = "active"

	if patient.Status == "" {
		patient.Status = "active"
	}
	fmt.Printf("DEBUG: Gender=%s, DOB=%s, Age=%v\n", patient.Gender, patient.DOB, patient.Age)

	patient.Address = extractAddress(fhirPatient.Address)

	// Extract requesting clinician
	patient.RequestingClinician = extractRequestingClinician(fhirPatient.Extension)
	if patient.RequestingClinician != nil {
		fmt.Printf("DEBUG: Extracted requesting_clinician => %s\n", *patient.RequestingClinician)
	}

	// Extract extensions into other_details
	otherDetails := extractExtensionsToOtherDetails(fhirPatient.Extension)

	if otherDetails != nil {
		raw, err := json.Marshal(otherDetails)
		if err != nil {
			fmt.Println("DEBUG: Failed to marshal otherDetails:", err)
		} else {
			patient.OtherDetails = raw
			fmt.Println("DEBUG: otherDetails marshaled =>", string(raw))
		}
	}
	// Set facility_id and created_by from extensions or defaults
	patient.FacilityID = extractFacilityID(fhirPatient.Extension)
	patient.CreatedBy = extractCreatedBy(fhirPatient.Extension)
	fmt.Printf("DEBUG: FacilityID=%d, CreatedBy=%d\n", patient.FacilityID, patient.CreatedBy)

	return patient, nil
}

func getIdentifierType(concept models.FHIRCodeableConcept) string {
	if len(concept.Coding) > 0 {
		return concept.Coding[0].Code
	}
	return ""
}

func mapFHIRGenderToApp(fhirGender string) string {
	switch strings.ToLower(fhirGender) {
	case "male":
		return "Male"
	case "female":
		return "Female"
	default:
		return "Other"
	}
}

// calculateAge returns *int
func calculateAge(dob string) *int {
	if dob == "" {
		return nil
	}
	parsed, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return nil
	}
	now := time.Now()
	age := now.Year() - parsed.Year()
	if now.YearDay() < parsed.YearDay() {
		age--
	}
	fmt.Printf("DEBUG: Calculated age => %d\n", age)
	return &age
}

// extractRequestingClinician returns *string
func extractRequestingClinician(extensions []models.FHIRExtension) *string {
	for _, ext := range extensions {
		if strings.Contains(ext.URL, "requesting-clinician") {
			val := ext.ValueString
			return &val
		}
	}
	return nil
}

// Extract address
func extractAddress(fhirAddresses []models.FHIRAddress) *string {
	if len(fhirAddresses) == 0 {
		return nil
	}

	var parts []string
	for _, addr := range fhirAddresses {
		if addr.Text != "" {
			parts = append(parts, addr.Text)
		}
	}

	if len(parts) == 0 {
		return nil
	}

	joined := strings.Join(parts, ", ")
	fmt.Printf("DEBUG: Extracted address => %s\n", joined)
	return &joined
}

// Extract other_details from FHIR extensions (stub for now)
func extractExtensionsToOtherDetails(extensions []models.FHIRExtension) map[string]interface{} {
	fmt.Println("DEBUG: extractExtensionsToOtherDetails called with:", extensions)

	// For now, just return an empty map until we map fields
	return map[string]interface{}{}
}

// Extract facility_id (stub for now)
func extractFacilityID(extensions []models.FHIRExtension) *int {
	fmt.Println("DEBUG: extractFacilityID called with:", extensions)

	// Example: just return 2 for debugging
	facilityID := 2
	return &facilityID
}

// Extract created_by (stub for now)
func extractCreatedBy(extensions []models.FHIRExtension) *int {
	fmt.Println("DEBUG: extractCreatedBy called with:", extensions)

	// Example: just return 1 for debugging
	createdBy := 1
	return &createdBy
}
