package routes

import (
	"sso-jwt-abac/config"
	"sso-jwt-abac/controllers"
	"sso-jwt-abac/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.POST("/login", controllers.Login)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware(), middleware.CasbinMiddleware(config.Enforcer))
	{
		protected.GET("/dashboard", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "Welcome to dashboard"})
		})
		
	}
}
