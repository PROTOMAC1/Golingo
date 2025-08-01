package routes

import (
	"github.com/gin-gonic/gin"
	"pdf-summary-api/handlers"
)

func SetupRoutes(r *gin.Engine) {
	r.POST("/upload", handlers.UploadHandler)
}
