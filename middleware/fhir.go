package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/okello23/Gords/models"
	"github.com/okello23/Gords/utils"
)

// FHIRMiddleware converts FHIR Patient resources to application format
func FHIRMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if this is a FHIR content type
		contentType := c.Request.Header.Get("Content-Type")
		if strings.Contains(contentType, "application/fhir+json") ||
			strings.Contains(contentType, "json") && c.Request.URL.Path == "/fhir/patients" {

			// Read the original body
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
				c.Abort()
				return
			}

			// Parse as FHIR patient
			var fhirPatient models.FHIRPatient
			if err := json.Unmarshal(bodyBytes, &fhirPatient); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid FHIR JSON format"})
				c.Abort()
				return
			}

			// Convert FHIR to application model
			appPatient, err := utils.ConvertFhirToJson(fhirPatient)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to convert FHIR data"})
				c.Abort()
				return
			}

			// Convert application model back to JSON
			newBody, err := json.Marshal(appPatient)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to convert data"})
				c.Abort()
				return
			}

			// Replace the request body
			c.Request.Body = io.NopCloser(bytes.NewBuffer(newBody))
			c.Request.ContentLength = int64(len(newBody))

			// Change content type to application JSON
			c.Request.Header.Set("Content-Type", "application/json")

			fmt.Println("=== CONVERTED JSON (BEFORE CONTROLLER) ===")
			fmt.Println(string(newBody))
			fmt.Println("===========================================")
		}
		c.Next()
	}
}
