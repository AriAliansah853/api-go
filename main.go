package main

import (
	"sso-jwt-abac/config"
	authController "sso-jwt-abac/controllers/auth/controllers"
	authRepository "sso-jwt-abac/controllers/auth/repository"
	authService "sso-jwt-abac/controllers/auth/service"
	"sso-jwt-abac/middleware"

	tenantController "sso-jwt-abac/controllers/tenant/controllers"
	tenantRepository "sso-jwt-abac/controllers/tenant/repository"
	tenantService "sso-jwt-abac/controllers/tenant/service"

	outletControllers "sso-jwt-abac/controllers/outlet/controllers"
	outletRepository "sso-jwt-abac/controllers/outlet/repository"
	outletService "sso-jwt-abac/controllers/outlet/service"

	userControllers "sso-jwt-abac/controllers/users/controllers"
	userRepository "sso-jwt-abac/controllers/users/repository"
	userService "sso-jwt-abac/controllers/users/service"

	moduleController "sso-jwt-abac/controllers/module/controllers"
	moduleRepository "sso-jwt-abac/controllers/module/repository"
	moduleService "sso-jwt-abac/controllers/module/service"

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
	api.Use(middleware.AuthMiddleware())
	{
		tenants := api.Group("/tenants")
		{
			tenants.POST("/", tenantCtrl.CreateTenant)
			tenants.GET("/", tenantCtrl.GetTenants)
			tenants.GET("/:id", tenantCtrl.GetTenant)
			tenants.PUT("/:id", tenantCtrl.UpdateTenant)
			tenants.DELETE("/:id", tenantCtrl.DeleteTenant)

			tenants.PUT("/:id/status", tenantCtrl.UpdateTenantStatus)
		}
	}
}

func setupOutletRoutes(r *gin.Engine, authSvc authService.AuthService) {
	outletRepo := outletRepository.NewOutletRepository(config.DB)
	outletSvc := outletService.NewOutletService(outletRepo)
	outletCtrl := outletControllers.NewOutletController(outletSvc)

	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	{
		outlets := api.Group("/outlets")
		{
			outlets.POST("/", outletCtrl.CreateOutlet)
			outlets.GET("/", outletCtrl.GetOutlets)
			outlets.GET("/:id", outletCtrl.GetOutlet)
			outlets.PUT("/:id", outletCtrl.UpdateOutlet)
			outlets.DELETE("/:id", outletCtrl.DeleteOutlet)
		}
	}
}

func setupUserRoutes(r *gin.Engine) {
	userRepo := userRepository.NewUserRepository(config.DB)
	tenantRepo := tenantRepository.NewTenantRepository(config.DB)
	userService := userService.NewUserService(userRepo, tenantRepo)
	userController := userControllers.NewUserController(userService)

	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	{
		users := api.Group("/users")
		{
			users.POST("/", userController.CreateUser)
			users.GET("/", userController.GetUsers)
			users.GET("/:id", userController.GetUser)
			users.PUT("/:id", userController.UpdateUser)
			users.DELETE("/:id", userController.DeleteUser)
			users.PUT("/:id/status", userController.UpdateUserStatus)

			users.PUT("/:id/profile", userController.UpdateProfile)
			users.POST("/:id/change-password", userController.ChangePassword)
			users.POST("/logout", userController.Logout)
		}

	}
}

func setupModuleRoutes(r *gin.Engine) {
	moduleRepo := moduleRepository.NewModuleRepository()
	moduleSvc := moduleService.NewModuleService(moduleRepo)
	moduleCtrl := moduleController.NewModuleController(moduleSvc)

	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	{
		api.GET("/features/:tenant_id", moduleCtrl.GetFeatures)
	}
}

func main() {
	config.ConnectDB()
	config.LoadCasbin()

	r := gin.Default()

	routes.SetupRoutes(r)

	authSvc := setupAuthRoutes(r)
	setupTenantRoutes(r, authSvc)
	setupOutletRoutes(r, authSvc)

	setupUserRoutes(r)
	setupModuleRoutes(r)

	r.Run(":8080")
}
