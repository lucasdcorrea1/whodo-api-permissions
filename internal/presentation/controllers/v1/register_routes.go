package v1

import (
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/usecases"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.Engine,
	permissionUseCase usecases.PermissionUseCase,
	authMiddleware gin.HandlerFunc) {
	RegisterPermissionsRoutes(router, permissionUseCase, authMiddleware)
}
