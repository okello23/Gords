package controllers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/okello23/Gords/db"
	"github.com/okello23/Gords/models"
)

// CreatePatient - POST /patients
func CreatePatient(c *gin.Context) {
	var patient models.Patient
	if err := c.ShouldBindJSON(&patient); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse DOB string into time.Time
	dob, err := time.Parse("2006-01-02", patient.DOB)
	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error":      "Invalid DOB format. Use YYYY-MM-DD format.",
			"patientDOB": patient.DOB,
		})
		return
	}

	query := `
        INSERT INTO patients (
            first_name, last_name, other_names, dob, age, gender, patient_number,
            address, phone, email, facility_id, requesting_clinician, other_details, created_by, status
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
        RETURNING id, created_at, updated_at
    `
	fmt.Printf("Incoming JSON: %+v\n", patient)

	err = db.DB.QueryRow(
		query,
		patient.FirstName, patient.LastName, patient.OtherNames, dob, // use parsed date
		patient.Age, patient.Gender, patient.PatientNumber, patient.Address,
		patient.Phone, patient.Email, patient.FacilityID, patient.RequestingClinician,
		patient.OtherDetails, patient.CreatedBy, patient.Status,
	).Scan(&patient.ID, &patient.CreatedAt, &patient.UpdatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, patient)
}

// GetPatients - GET /patients
func GetPatients(c *gin.Context) {
	rows, err := db.DB.Query(`SELECT id, first_name, last_name, patient_number, status, created_at FROM patients ORDER BY created_at DESC`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var patients []models.Patient
	for rows.Next() {
		var p models.Patient
		if err := rows.Scan(&p.ID, &p.FirstName, &p.LastName, &p.PatientNumber, &p.Status, &p.CreatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		patients = append(patients, p)
	}

	c.JSON(http.StatusOK, patients)
}

// GetPatientByID - GET /patients/:id
func GetPatientByID(c *gin.Context) {
	id := c.Param("id")
	var patient models.Patient

	err := db.DB.QueryRow(`SELECT id, first_name, last_name, patient_number, status, created_at, updated_at FROM patients WHERE id=$1`, id).
		Scan(&patient.ID, &patient.FirstName, &patient.LastName, &patient.PatientNumber, &patient.Status, &patient.CreatedAt, &patient.UpdatedAt)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Patient not found"})
		return
	}

	c.JSON(http.StatusOK, patient)
}

// UpdatePatient - PUT /patients/:id
func UpdatePatient(c *gin.Context) {
	id := c.Param("id")
	var patient models.Patient
	if err := c.ShouldBindJSON(&patient); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `
		UPDATE patients SET first_name=$1, last_name=$2, age=$3, gender=$4, updated_at=$5
		WHERE id=$6 RETURNING id, updated_at
	`

	err := db.DB.QueryRow(query, patient.FirstName, patient.LastName, patient.Age, patient.Gender, time.Now(), id).
		Scan(&patient.ID, &patient.UpdatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, patient)
}

// DeletePatient - DELETE /patients/:id
func DeletePatient(c *gin.Context) {
	id := c.Param("id")

	_, err := db.DB.Exec(`DELETE FROM patients WHERE id=$1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Patient deleted"})
}
