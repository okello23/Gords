package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/okello23/Gords/controllers"
	"github.com/okello23/Gords/db"
	"github.com/okello23/Gords/middleware"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️  No .env file found, using system env")
	}

	// Connect to DB
	db.Connect()

	router := gin.Default()

	// Regular endpoints (without FHIR conversion)
	router.GET("/list-patients", controllers.GetPatients)
	router.GET("/patient-details/:id", controllers.GetPatientByID)
	router.DELETE("/delete-patient/:id", controllers.DeletePatient)

	// FHIR middleware to specific routes
	router.POST("/add-patient", middleware.FHIRMiddleware(), controllers.CreatePatient)
	router.PUT("/update-patient/:id", middleware.FHIRMiddleware(), controllers.UpdatePatient)

	// Fire up server
	log.Println("🚀 Server running on http://localhost:8083")
	router.Run("127.0.0.1:8083") // API runs on localhost:8080
}
