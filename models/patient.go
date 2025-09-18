package models

import (
	"encoding/json"
	"time"
)

type Patient struct {
	ID                  string          `db:"id" json:"id"`
	FirstName           string          `db:"first_name" json:"first_name"`
	LastName            string          `db:"last_name" json:"last_name"`
	OtherNames          *string         `db:"other_names" json:"other_names,omitempty"`
	DOB                 string          `db:"dob" json:"dob,omitempty"`
	Age                 *int            `db:"age" json:"age,omitempty"`
	Gender              string          `db:"gender" json:"gender"`
	PatientNumber       string          `db:"patient_number" json:"patient_number"`
	Address             *string         `json:"address,omitempty"`
	Phone               *string         `db:"phone" json:"phone,omitempty"`
	Email               *string         `db:"email" json:"email,omitempty"`
	FacilityID          *int            `db:"facility_id" json:"facility_id"`
	RequestingClinician *string         `db:"requesting_clinician" json:"requesting_clinician,omitempty"`
	OtherDetails        json.RawMessage `json:"other_details"`
	CreatedBy           *int            `db:"created_by" json:"created_by"`
	CreatedAt           time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time       `db:"updated_at" json:"updated_at"`
	Status              string          `db:"status" json:"status"`
}
