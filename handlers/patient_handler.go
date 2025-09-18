package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/okello23/Gords/db"
	"github.com/okello23/Gords/models"
)

// CreatePatient handles patient creation
func CreatePatient(c *gin.Context) {
	var patient models.Patient
	if err := c.ShouldBindJSON(&patient); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate gender
	if patient.Gender != "M" && patient.Gender != "F" && patient.Gender != "O" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid gender"})
		return
	}

	query := `
        INSERT INTO patients (first_name, last_name, gender)
        VALUES ($1, $2, $3) RETURNING id`
	err := db.DB.QueryRow(query, patient.FirstName, patient.LastName, patient.Gender).
		Scan(&patient.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert patient"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Patient created successfully",
		"patient": patient,
	})
}

// GetPatientByID retrieves a patient by ID
func GetPatientByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var patient models.Patient
	query := `SELECT id, first_name, last_name, gender FROM patients WHERE id = $1`
	err = db.DB.QueryRow(query, id).Scan(&patient.ID, &patient.FirstName, &patient.LastName, &patient.Gender)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Patient not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query patient"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"patient": patient})
}

// GetAllPatients retrieves all patients
func GetAllPatients(c *gin.Context) {
	rows, err := db.DB.Query(`SELECT id, first_name, last_name, gender FROM patients`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch patients"})
		return
	}
	defer rows.Close()

	patients := []models.Patient{}
	for rows.Next() {
		var patient models.Patient
		if err := rows.Scan(&patient.ID, &patient.FirstName, &patient.LastName, &patient.Gender); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error scanning patient"})
			return
		}
		patients = append(patients, patient)
	}

	c.JSON(http.StatusOK, gin.H{"patients": patients})
}

// UpdatePatient updates patient info
func UpdatePatient(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var patient models.Patient
	if err := c.ShouldBindJSON(&patient); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if patient.Gender != "M" && patient.Gender != "F" && patient.Gender != "O" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid gender"})
		return
	}

	query := `
        UPDATE patients SET first_name=$1, last_name=$2, gender=$3, updated_at=NOW()
        WHERE id=$4`
	res, err := db.DB.Exec(query, patient.FirstName, patient.LastName, patient.Gender, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update patient"})
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Patient not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Patient updated successfully"})
}

// DeletePatient deletes a patient by ID
func DeletePatient(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	query := `DELETE FROM patients WHERE id = $1`
	res, err := db.DB.Exec(query, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete patient"})
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Patient not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Patient deleted successfully"})
}

func CreateSample(c *gin.Context) {
	var sample models.Sample
	if err := c.ShouldBindJSON(&sample); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := db.DB.NamedExec(
		`INSERT INTO samples (patient_id, type, collected) 
		 VALUES (:patient_id, :type, :collected)`, &sample)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert sample"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Sample created"})
}
