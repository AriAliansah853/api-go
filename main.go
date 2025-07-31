package main

import (
	"sso-jwt-abac/config"
	"sso-jwt-abac/controllers"
	"sso-jwt-abac/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/tenants", controllers.GetTenants)
	r.GET("/tenants/:id", controllers.GetTenant)
	r.POST("/tenants", controllers.CreateTenant)
	r.PUT("/tenants/:id", controllers.UpdateTenant)
	r.DELETE("/tenants/:id", controllers.DeleteTenant)

	config.ConnectDB()
	config.LoadCasbin()

	routes.SetupRoutes(r)

	r.Run(":8080")
}
