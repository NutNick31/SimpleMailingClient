package routes

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/health", GetHealth)
	r.POST("/mail", MailingAPI)
}