package v1

import (
	roleUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
	userUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/usecases"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.Engine,
	permissionUseCase usecases.PermissionUseCase,
	userUseCase userUseCase.UserUseCase,
	roleUseCase roleUseCase.RoleUseCase,
	authMiddleware gin.HandlerFunc) {
	RegisterPermissionsRoutes(router, permissionUseCase, userUseCase, roleUseCase, authMiddleware)
}
