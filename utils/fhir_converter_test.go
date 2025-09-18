package utils

import (
	"encoding/json"
	"testing"

	"github.com/okello23/Gords/models"
)

func TestConvertFHIRPatientToPatient(t *testing.T) {
	tests := []struct {
		name      string
		inputJSON string
		expect    models.Patient
	}{
		{
			name: "Basic male patient with two names",
			inputJSON: `{
				"resourceType": "Patient",
				"id": "P123457",
				"name": [{"family": "Doe", "given": ["John", "Michael"]}],
				"gender": "male",
				"birthDate": "1990-01-01",
				"telecom": [{"system": "phone", "value": "+254712345678"}],
				"extension": [
					{
						"url": "http://example.com/occupation",
						"valueString": "Home School Teacher"
					}
				]
			}`,
			expect: models.Patient{
				PatientNumber: "P123457",
				FirstName:     "John",
				LastName:      "Doe",
				Gender:        "Male",
				DOB:           "1990-01-01",
			},
		},
		{
			name: "Female patient with only one name",
			inputJSON: `{
				"resourceType": "Patient",
				"id": "P555",
				"name": [{"family": "Smith", "given": ["Jane"]}],
				"gender": "female",
				"birthDate": "1985-05-20"
			}`,
			expect: models.Patient{
				PatientNumber: "P555",
				FirstName:     "Jane",
				LastName:      "Smith",
				Gender:        "Female",
				DOB:           "1985-05-20",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var fhirPatient models.FHIRPatient
			if err := json.Unmarshal([]byte(tc.inputJSON), &fhirPatient); err != nil {
				t.Fatalf("Failed to unmarshal FHIR JSON: %v", err)
			}

			got := ConvertFhirToJson(fhirPatient)

			if got.FirstName != tc.expect.FirstName {
				t.Errorf("FirstName: expected %s, got %s", tc.expect.FirstName, got.FirstName)
			}
			if got.LastName != tc.expect.LastName {
				t.Errorf("LastName: expected %s, got %s", tc.expect.LastName, got.LastName)
			}
			if got.PatientNumber != tc.expect.PatientNumber {
				t.Errorf("PatientNumber: expected %s, got %s", tc.expect.PatientNumber, got.PatientNumber)
			}
			if got.Gender != tc.expect.Gender {
				t.Errorf("Gender: expected %s, got %s", tc.expect.Gender, got.Gender)
			}
			if got.DOB != tc.expect.DOB {
				t.Errorf("DOB: expected %s, got %s", tc.expect.DOB, got.DOB)
			}
		})
	}
}
