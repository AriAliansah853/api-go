package main

import (
	"sso-jwt-abac/config"
	"sso-jwt-abac/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	config.ConnectDB()
	config.LoadCasbin()

	routes.SetupRoutes(r)

	r.Run(":8080")
}
