package v1

import (
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/interfaces/http/handlers"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/usecases"

	"github.com/gin-gonic/gin"
)

func RegisterPermissionsRoutes(router *gin.Engine, permissionUseCase usecases.PermissionUseCase, authMiddleware gin.HandlerFunc) {
	permissionHandler := handlers.NewPermissionsHandler(permissionUseCase)
	api := router.Group("/api/v1")

	api.Use(authMiddleware)
	{
		api.POST("/permissions", permissionHandler.CreatePermission)
		api.PUT("/permissions/:id", permissionHandler.UpdatePermission)

		api.POST("/permissions/resources", permissionHandler.AddResourceToPermission)
		api.DELETE("/permissions/resources", permissionHandler.RemoveResourceFromPermission)
		// api.GET("/permissions/:id/resources", permissionHandler.ListResourcesByPermission)
	}
}
