package main

import (
	"fmt"
	"net/smtp"
)

func main() {
	fmt.Println("Server Started.....")
	auth := smtp.PlainAuth("rajesh", "rajesh01ksingh@gmail.com", "R!@jesh@01", "smtp.gmail.com")
	to := []string{"rajesh01ksingh@gmail.com"}
	msg := []byte("To: recipient@example.net\r\n" +
		"Subject: discount Gophers!\r\n" +
		"\r\n" +
		"This is the email body.\r\n")
	err := smtp.SendMail("smtp.gmail.com:587", auth, "rajesh01ksingh@gmail.com", to, msg)
	if err != nil {
		fmt.Println("Error while running the server!!!", err)
	}
	// r := gin.Default()
	// if err := r.Run(); err != nil {
	// 	fmt.Println("Error while running the server!!!")
	// }
}