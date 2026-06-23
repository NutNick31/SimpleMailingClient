package routes

import (
	"io"
	"os"
	"fmt"
	"net/http"
	"encoding/csv"
	"github.com/gin-gonic/gin"
)

func GetHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"health":"ok"})
}

// CSV will have following columns
// Name
// Company
// Gender
// JobId(Optional)
// EmailId

// Mail Template
// Dear {Name} {Sir/Ma'am(Based on Gender)},

// I am Rajesh Kumar Singh, a recent graduate from IIT Kharagpur with experience in software development, competitive programming, and building scalable applications using technologies such as C++, Go, Python, Typescript, and cloud-based tools including full stack applications and agentic AI development as well. I recently came across a Software Engineer opening at Microsoft and would like to express my interest in the role.
// I have attached my resume for your consideration. I would be grateful for the opportunity to discuss how my skills and experience align with the requirements of the role.
// The Job ID for the opening is  as below:
// Job ID : {Job_Id(if recieved from csv)}
// Thank you for your time and consideration. I look forward to hearing from you.

// Best regards,
// Rajesh Kumar Singh
// Phone: 7289952064
// Email: rajesh01ksingh@gmail.com

func MailingAPI(c *gin.Context) {
	fileHeader, _ := c.FormFile("excelFile")
	content, _ := fileHeader.Open()
	byteContent, _ := io.ReadAll(content)
	fmt.Println(string(byteContent))
	err := os.WriteFile(fileHeader.Filename,byteContent, os.ModeAppend)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message":"Cannot process the file", "err":err})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"status":"Wait, wait!!! I am mailing!!!"})
}