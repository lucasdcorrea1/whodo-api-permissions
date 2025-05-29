package main

import (
	"log"
	"net/http"

	"gitlab.com/whodo-projects/saas/whodo-api-auth/shared/database"
	"gitlab.com/whodo-projects/saas/whodo-api-auth/shared/middleware"
	authRepo "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/repositories"
	roleUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
	userUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/app"
	v1 "gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/presentation/controllers/v1"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/persistence/repositories"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/usecases"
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

	permissionRepo := repositories.NewPermissionRepository()
	permissionUseCase := usecases.NewPermissionUseCase(permissionRepo)

	authMiddleware := middleware.AuthMiddleware(app.GetJwtSecret(), zap.NewExample())
	userRepo := authRepo.NewUserRepository()
	roleRepo := authRepo.NewRoleRepository()
	userUseCase := userUseCase.NewUserUseCase(userRepo)
	roleUseCase := roleUseCase.NewRoleUseCase(roleRepo)

	v1.RegisterRoutes(r, permissionUseCase, userUseCase, roleUseCase, authMiddleware)

	log.Println("API is running on port 8047")
	if err := r.Run(":8047"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
