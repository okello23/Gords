package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/okello23/Gords/handlers"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.POST("/patients", handlers.CreatePatient)
	r.POST("/samples", handlers.CreateSample)

	return r
}
