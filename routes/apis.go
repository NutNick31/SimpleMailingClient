package routes

import (
	"encoding/csv"
	"fmt"
	"io"
	"mailSender/utils"
	"net/http"
	"os"
	"strings"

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
	fileHeader, _ := c.FormFile("csvFile")
	content, _ := fileHeader.Open()
	byteContent, _ := io.ReadAll(content)
	err := os.WriteFile(fileHeader.Filename,byteContent, os.ModeAppend)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message":"Cannot process the file", "err":err})
		return
	}
	records := csv.NewReader(strings.NewReader(string(byteContent)))
	var i int = 0
	for {
		record, err := records.Read()
		if err == io.EOF {
			break;
		}
		fmt.Println("Record number ", i, ": ",  record)
		if i!=0 {
			name := record[0]
			company := record[1]
			gender := record[2]
			emailid := record[3]
			jobid := record[4]
			fmt.Println("Name: ", name)
			fmt.Println("Company: ", company)
			fmt.Println("Gender: ", gender)
			fmt.Println("Email ID: ", emailid)
			fmt.Println("Job ID: ", jobid)
			utils.Mail(name,company, gender, emailid, jobid)
		}
		i++
	}
	c.JSON(http.StatusOK, gin.H{"status":"Wait, wait!!! I am mailing!!!"})
}