package utils

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/models"
)

var (
	ErrUserNotAuthenticated    = errors.New("usuário não autenticado")
	ErrUserEmailNotFound       = errors.New("email do usuário não encontrado")
	ErrUserPermissionsNotFound = errors.New("permissões do usuário não encontradas")
	ErrInvalidUserID           = errors.New("ID do usuário inválido")
	ErrInvalidUserEmail        = errors.New("email do usuário inválido")
	ErrInvalidUserPermissions  = errors.New("permissões do usuário inválidas")
	ErrInvalidToken            = errors.New("token inválido")
)

func GetUserClaims(c *gin.Context) (*models.UserClaims, error) {
	claims, exists := c.Get("userClaims")
	if !exists {
		return nil, errors.New("no user claims found in context")
	}

	userClaims, ok := claims.(*models.UserClaims)
	if !ok {
		return nil, errors.New("invalid user claims type")
	}

	return userClaims, nil
}
