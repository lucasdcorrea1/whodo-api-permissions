package main

import (
	"log"
	"net/http"

	"gitlab.com/whodo-projects/saas/whodo-api-auth/shared/database"
	"gitlab.com/whodo-projects/saas/whodo-api-auth/shared/middleware"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/app"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/persistence/repositories"
	v1 "gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/presentation/controllers/v1"
	"go.uber.org/zap"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	app.LoadEnv()
	database.InitDB()

	r := gin.Default()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	resourceRepo := repositories.NewResourceRepository()
	resourceUseCase := usecases.NewResourceUseCase(resourceRepo)

	authMiddleware := middleware.AuthMiddleware(app.GetJwtSecret(), zap.NewExample())

	v1.RegisterRoutes(r, resourceUseCase, authMiddleware)

	log.Println("API is running on port 8046")
	if err := r.Run(":8046"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
