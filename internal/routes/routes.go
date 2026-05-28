package routes

import (
	"net/http"
	"strings"
	"time"

	"smart-security-residence-backend/internal/config"
	"smart-security-residence-backend/internal/database"
	"smart-security-residence-backend/internal/handlers"
	"smart-security-residence-backend/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg config.Config) *gin.Engine {
	router := gin.Default()

	// Untuk development/local agar Gin tidak trust semua proxy.
	// Ini juga menghilangkan warning:
	// [GIN-debug] [WARNING] You trusted all proxies, this is NOT safe.
	if err := router.SetTrustedProxies(nil); err != nil {
		panic(err)
	}

	router.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			return strings.HasPrefix(origin, "http://localhost:") ||
				strings.HasPrefix(origin, "http://127.0.0.1:")
		},
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
		},
		ExposeHeaders: []string{
			"Content-Length",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	api := router.Group("/api/v1")

	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Smart Security Residence Backend is running",
		})
	})

	api.GET("/health/db", func(c *gin.Context) {
		sqlDB, err := database.DB.DB()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to get database instance",
				"error":   err.Error(),
			})
			return
		}

		if err := sqlDB.Ping(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Database connection failed",
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Database connected successfully",
		})
	})

	authHandler := handlers.NewAuthHandler(cfg)

	auth := api.Group("/auth")
	{
		// Route ini tidak pakai middleware karena dipakai sebelum user login.
		auth.POST("/dev-login", authHandler.DevLogin)
		auth.POST("/resolve-login", authHandler.ResolveLogin)
		auth.POST("/verify-token", authHandler.VerifyToken)

		protectedAuth := auth.Group("")
		protectedAuth.Use(middleware.AuthMiddleware(cfg))
		{
			protectedAuth.GET("/me", authHandler.Me)
		}
	}

	emergencyHandler := handlers.NewEmergencyHandler()

	emergency := api.Group("/emergency-alerts")
	emergency.Use(middleware.AuthMiddleware(cfg))
	{
		emergency.POST(
			"",
			middleware.RoleMiddleware("resident"),
			emergencyHandler.CreateEmergencyAlert,
		)

		emergency.GET(
			"",
			emergencyHandler.GetEmergencyAlerts,
		)

		emergency.GET(
			"/:id",
			emergencyHandler.GetEmergencyAlertByID,
		)

		emergency.PUT(
			"/:id/status",
			middleware.RoleMiddleware(
				"security_guard",
				"security_admin",
				"master_admin",
			),
			emergencyHandler.UpdateEmergencyStatus,
		)
	}

	securityReportHandler := handlers.NewSecurityReportHandler()

	securityReports := api.Group("/security-reports")
	securityReports.Use(middleware.AuthMiddleware(cfg))
	{
		securityReports.POST(
			"",
			middleware.RoleMiddleware("resident"),
			securityReportHandler.CreateSecurityReport,
		)

		securityReports.GET(
			"",
			securityReportHandler.GetSecurityReports,
		)

		securityReports.GET(
			"/:id",
			securityReportHandler.GetSecurityReportByID,
		)

		securityReports.PUT(
			"/:id/status",
			middleware.RoleMiddleware(
				"security_guard",
				"security_admin",
				"master_admin",
			),
			securityReportHandler.UpdateSecurityReportStatus,
		)
	}

	userHandler := handlers.NewUserHandler()

	users := api.Group("/users")
	users.Use(middleware.AuthMiddleware(cfg))
	users.Use(middleware.RoleMiddleware("security_admin", "master_admin"))
	{
		users.GET("", userHandler.GetUsers)
		users.GET("/:id", userHandler.GetUserByID)
		users.PUT("/:id/role", userHandler.UpdateUserRole)
		users.PUT("/:id/status", userHandler.UpdateUserStatus)
	}

	cameraDeviceHandler := handlers.NewCameraDeviceHandler()

	cameraDevices := api.Group("/camera-devices")
	cameraDevices.Use(middleware.AuthMiddleware(cfg))
	cameraDevices.Use(
		middleware.RoleMiddleware(
			"security_guard",
			"security_admin",
			"master_admin",
		),
	)
	{
		cameraDevices.POST(
			"",
			middleware.RoleMiddleware("security_admin", "master_admin"),
			cameraDeviceHandler.CreateCameraDevice,
		)

		cameraDevices.GET(
			"",
			cameraDeviceHandler.GetCameraDevices,
		)

		cameraDevices.GET(
			"/:id",
			cameraDeviceHandler.GetCameraDeviceByID,
		)

		cameraDevices.PUT(
			"/:id/device-key",
			middleware.RoleMiddleware("security_admin", "master_admin"),
			cameraDeviceHandler.RegenerateCameraDeviceKey,
		)

		cameraDevices.PUT(
			"/:id/status",
			middleware.RoleMiddleware("security_admin", "master_admin"),
			cameraDeviceHandler.UpdateCameraDeviceStatus,
		)
	}

	cameraEventHandler := handlers.NewCameraEventHandler()

	cameraEvents := api.Group("/camera-events")
	cameraEvents.Use(middleware.AuthMiddleware(cfg))
	cameraEvents.Use(
		middleware.RoleMiddleware(
			"security_guard",
			"security_admin",
			"master_admin",
		),
	)
	{
		cameraEvents.POST(
			"",
			middleware.RoleMiddleware("security_admin", "master_admin"),
			cameraEventHandler.CreateCameraEvent,
		)

		cameraEvents.GET(
			"",
			cameraEventHandler.GetCameraEvents,
		)

		cameraEvents.GET(
			"/:id",
			cameraEventHandler.GetCameraEventByID,
		)

		cameraEvents.PUT(
			"/:id/verify",
			cameraEventHandler.VerifyCameraEvent,
		)
	}

	// ROUTE KHUSUS DEVICE / CCTV MOCKUP
	// Tidak pakai AuthMiddleware karena pakai X-Device-Key.
	device := api.Group("/device")
	{
		device.POST(
			"/camera-events",
			cameraEventHandler.CreateCameraEventFromDevice,
		)
	}

	return router

	return router
}
