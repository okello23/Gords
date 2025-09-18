package models

type Sample struct {
	ID        int    `db:"id" json:"id"`
	PatientID int    `db:"patient_id" json:"patient_id"`
	Type      string `db:"type" json:"type"`
	Collected string `db:"collected" json:"collected"`
}
