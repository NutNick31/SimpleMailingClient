package main

import (
	"fmt"
	"mailSender/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Server Started.....")
	r := gin.Default()
	routes.RegisterRoutes(r)
	if err := r.Run(); err != nil {
		fmt.Println("Error while running the server: ", err)
	}
}