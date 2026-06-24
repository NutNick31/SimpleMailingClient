package utils

import (
	"fmt"
	"strings"
	"net/smtp"
)

// Subject: Application for Software Engineer Position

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

// CSV will have following columns
// Name
// Company
// Gender
// JobId(Optional)
// EmailId

func Mail(name, company, gender, emailid, jobid string) {
	auth := smtp.PlainAuth("", "rajesh01ksingh@gmail.com", "lktl pbpv cmca tqui", "smtp.gmail.com") // Email here mean, email will be sent from "rajesh01ksingh@gmail.com"
	
	to := []string{"kumar3110rajesh@gmail.com"} // Address to which email should be send
	prefix := ""
	if strings.ToUpper(gender) == "MALE" {
		prefix = "Sir"
	} else {
		prefix = "Ma'am"
	}
	msg := []byte("")
	if jobid != "" {
		msg = []byte(
			`Dear ` +  name + ` ` + prefix +` ,
	
			I am Rajesh Kumar Singh, a recent graduate from IIT Kharagpur with experience in software development, competitive programming, and building scalable applications using technologies such as C++, Go, Python, Typescript, and cloud-based tools including full stack applications and agentic AI development as well. I recently came across a Software Engineer opening at Microsoft and would like to express my interest in the role.
			I have attached my resume for your consideration. I would be grateful for the opportunity to discuss how my skills and experience align with the requirements of the role.
			The Job ID for the opening is  as below:
			Job ID : ` + jobid + `
			Thank you for your time and consideration. I look forward to hearing from you.
			
			Best regards,
			Rajesh Kumar Singh
			Phone: 7289952064
			Email: rajesh01ksingh@gmail.com`,
		)
	} else {
		msg = []byte(
			`Dear ` +  name + ` ` + prefix +` ,
	
			I am Rajesh Kumar Singh, a recent graduate from IIT Kharagpur with experience in software development, competitive programming, and building scalable applications using technologies such as C++, Go, Python, Typescript, and cloud-based tools including full stack applications and agentic AI development as well. I recently came across a Software Engineer opening at Microsoft and would like to express my interest in the role.
			I have attached my resume for your consideration. I would be grateful for the opportunity to discuss how my skills and experience align with the requirements of the role.
			Thank you for your time and consideration. I look forward to hearing from you.
			
			Best regards,
			Rajesh Kumar Singh
			Phone: 7289952064
			Email: rajesh01ksingh@gmail.com`,
		)

	}
	err := smtp.SendMail("smtp.gmail.com:587", auth, "rajesh01ksingh@gmail.com", to, msg)
	if err != nil {
		fmt.Println("Error while running the server!!!", err)
	}
}