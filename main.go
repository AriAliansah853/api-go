package main

import (
	"sso-jwt-abac/config"
	authController "sso-jwt-abac/controllers/auth/controllers"
	authRepository "sso-jwt-abac/controllers/auth/repository"
	authService "sso-jwt-abac/controllers/auth/service"

	tenantController "sso-jwt-abac/controllers/tenant/controllers"
	tenantRepository "sso-jwt-abac/controllers/tenant/repository"
	tenantService "sso-jwt-abac/controllers/tenant/service"

	"sso-jwt-abac/routes"

	"github.com/gin-gonic/gin"
)

var jwtKey = []byte("12345")

func setupAuthRoutes(r *gin.Engine) authService.AuthService {
	userRepo := authRepository.NewUserRepository(config.DB)
	authSvc := authService.NewAuthService(userRepo, jwtKey)
	authCtrl := authController.NewAuthController(authSvc)

	auth := r.Group("/api/v1/auth")
	{
		auth.POST("/login", authCtrl.Login)
		auth.POST("/register", authCtrl.Register)
		auth.POST("/refresh", authCtrl.RefreshToken)
		auth.GET("/validate", authCtrl.ValidateToken)
	}

	return authSvc
}

func setupTenantRoutes(r *gin.Engine, authSvc authService.AuthService) {
	tenantRepo := tenantRepository.NewTenantRepository(config.DB)
	tenantSvc := tenantService.NewTenantService(tenantRepo)
	tenantCtrl := tenantController.NewTenantController(tenantSvc)

	api := r.Group("/api/v1")
	api.Use()
	{
		tenants := api.Group("/tenants")
		{
			tenants.POST("/", tenantCtrl.CreateTenant)
			tenants.GET("/", tenantCtrl.GetTenants)
			tenants.GET("/:id", tenantCtrl.GetTenant)
			tenants.PUT("/:id", tenantCtrl.UpdateTenant)
			tenants.DELETE("/:id", tenantCtrl.DeleteTenant)
		}
	}
}

func main() {
	config.ConnectDB()
	config.LoadCasbin()

	r := gin.Default()

	routes.SetupRoutes(r)

	authSvc := setupAuthRoutes(r)
	setupTenantRoutes(r, authSvc)

	r.Run(":8080")
}
