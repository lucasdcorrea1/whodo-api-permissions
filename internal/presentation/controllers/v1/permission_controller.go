package v1

import (
	"github.com/gin-gonic/gin"
	permissions "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/permissions"
	roleUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
	userUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/interfaces/http/handlers"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/usecases"
)

func RegisterPermissionsRoutes(router *gin.Engine, permissionUseCase usecases.PermissionUseCase, userUseCase userUseCase.UserUseCase, roleUseCase roleUseCase.RoleUseCase, authMiddleware gin.HandlerFunc) {
	permissionService := permissions.NewPermissionService(userUseCase, roleUseCase)

	permissionHandler := handlers.NewPermissionsHandler(permissionUseCase, permissionService)

	api := router.Group("/api/v1")

	api.Use(authMiddleware)
	{
		api.POST("/permissions", permissionHandler.CreatePermission)
		api.PUT("/permissions/:id", permissionHandler.UpdatePermission)
		api.GET("/permissions", permissionHandler.ListPermissions)
		api.POST("/permissions/resources", permissionHandler.AddResourceToPermission)
		api.DELETE("/permissions/resources", permissionHandler.RemoveResourceFromPermission)
		// api.GET("/permissions/:id/resources", permissionHandler.ListResourcesByPermission)
	}
}
