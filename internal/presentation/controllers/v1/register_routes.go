package v1

import (
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/application/usecases"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.Engine,
	resourceUseCase usecases.ResourceUseCase,
	authMiddleware gin.HandlerFunc) {
	RegisterResourceRoutes(router, resourceUseCase, authMiddleware)
}
