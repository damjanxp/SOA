package main

import (
	"context"
	"log"
	"os"
	"stakeholders-service/handlers"
	"stakeholders-service/middleware"
	"stakeholders-service/models"
	"stakeholders-service/repository"
	"stakeholders-service/telemetry"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Loaduj .env fajl
	godotenv.Load()

	// Initialize OpenTelemetry tracing
	ctx := context.Background()
	shutdownTracer := telemetry.InitTracer(ctx, "stakeholders-service")
	defer shutdownTracer(ctx)

	dsn := "host=" + os.Getenv("DB_HOST") +
		" user=" + os.Getenv("DB_USER") +
		" password=" + os.Getenv("DB_PASSWORD") +
		" dbname=" + os.Getenv("DB_NAME") +
		" port=" + os.Getenv("DB_PORT") +
		" sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Greska pri konekciji na bazu: ", err)
	}

	db.AutoMigrate(&models.User{}, &models.Profile{})

	userRepo := repository.NewUserRepository(db)
	authHandler := handlers.NewAuthHandler(userRepo)
	userHandler := handlers.NewUserHandler(userRepo)
	profileHandler := handlers.NewProfileHandler(userRepo)

	r := gin.Default()

	// OpenTelemetry HTTP tracing middleware — must be before auth and routing
	r.Use(otelgin.Middleware("stakeholders-service"))

	// CORS konfiguracija
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", c.Request.Header.Get("Origin"))
		if c.Request.Header.Get("Origin") == "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		}
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, Authorization, X-CSRF-Token, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.Writer.WriteHeader(204)
			return
		}

		c.Next()
	})

	r.POST("/api/auth/register", authHandler.Register)
	r.POST("/api/auth/login", authHandler.Login)

	// Interni endpoint za SAGA notifikacije (bez AuthMiddleware)
	r.POST("/api/internal/notify-followers", handlers.NotifyFollowers)

	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/users", userHandler.GetAllUsers)
		protected.GET("/users/:id", userHandler.GetUserById)
		protected.PUT("/users/:id/block", userHandler.BlockUser)
		protected.GET("/profile/me", userHandler.GetMyProfile)
		protected.GET("/users/:id/profile", profileHandler.GetProfile)
		protected.PUT("/users/:id/profile", profileHandler.UpdateProfile)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Println("Servis pokrenut na portu: " + port)
	r.Run(":" + port)
}
