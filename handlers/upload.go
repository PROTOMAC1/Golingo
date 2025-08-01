package handlers

import (
	"github.com/gin-gonic/gin"
	"pdf-summary-api/utils"
	"time"
)

func UploadHandler(c *gin.Context) {
	tenant := c.PostForm("tenantName")
	file, _ := c.FormFile("file")
	filename := file.Filename

	// Save file temporarily
	tempPath := utils.GetTempPath(filename)
	c.SaveUploadedFile(file, tempPath)

	// Step 1: Check/create tenant DB
	mongoDB := utils.ConnectMongo()
	postgresDB := utils.ConnectPostgres()
	utils.EnsureTenant(postgresDB, tenant)

	// Step 2: Extract PDF
	fullText := utils.ExtractPDF(tempPath)

	// Step 3: Summarize
	summary := utils.SummarizeText(fullText)

	// Step 4: Insert into tenant DB
	utils.InsertToTenantDB(mongoDB, tenant+"_db", filename, fullText, summary, time.Now())

	c.JSON(200, gin.H{"message": "Success"})

}
