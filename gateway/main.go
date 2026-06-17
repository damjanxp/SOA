package main

import (
	"context"
	"log"
	"os"

	"github.com/damjanxp/gateway/clients"
	"github.com/damjanxp/gateway/routes"
	"github.com/damjanxp/gateway/saga"
	"github.com/damjanxp/gateway/telemetry"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment")
	}

	// Initialize OpenTelemetry tracing
	ctx := context.Background()
	shutdownTracer := telemetry.InitTracer(ctx, "gateway")
	defer shutdownTracer(ctx)

	// Initialize gRPC client for tour-service
	tourGrpc := clients.NewTourGrpcClient()
	defer tourGrpc.Close()

	// Initialize SAGA
	publishSaga := saga.NewPublishTourSAGA(tourGrpc)

	// Initialize Gin router with default middleware (Logger + Recovery)
	r := gin.Default()

	// OpenTelemetry HTTP tracing middleware — must be before auth and routing
	r.Use(otelgin.Middleware("gateway"))

	// CORS — allow Angular dev server
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-User-Id", "X-User-Role"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Register all routes
	routes.SetupRouter(r, tourGrpc, publishSaga)

	// Determine port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("API Gateway running on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start gateway: %v", err)
	}
}
