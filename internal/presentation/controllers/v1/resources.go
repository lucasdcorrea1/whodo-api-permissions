package v1

import (
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/interfaces/http/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterResourceRoutes(router *gin.Engine, resourceUseCase usecases.ResourceUseCase, authMiddleware gin.HandlerFunc) {
	resourceHandler := handlers.NewResourceHandler(resourceUseCase)
	api := router.Group("/api/v1")

	api.Use(authMiddleware)
	{
		api.POST("/resources", resourceHandler.CreateResource)
		api.PUT("/resources/:id", resourceHandler.UpdateResource)

		api.POST("/resources/permissions", resourceHandler.AddPermissionToResource)
		api.DELETE("/resources/permissions", resourceHandler.RemovePermissionFromResource)
		api.GET("/resources/:id/permissions", resourceHandler.ListPermissionsByResource)
	}
}
