package main

// main.go
import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"pdf-summary-api/routes" // ✅ Import your routes
)

// import "pdf-summary-api/utils"

func main() {
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }

    r := gin.Default()
    // ✅ Setup custom routes (like /upload)
	routes.SetupRoutes(r)
    r.Run(":8080")
}