package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	permissions "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/permissions"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/interfaces/http/dto"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/models"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/usecases"
)

type PermissionsHandler struct {
	permissionUseCase usecases.PermissionUseCase
	permissionService *permissions.PermissionService
}

func NewPermissionsHandler(permissionUseCase usecases.PermissionUseCase, permissionService *permissions.PermissionService) *PermissionsHandler {
	return &PermissionsHandler{permissionUseCase: permissionUseCase, permissionService: permissionService}
}

func (h *PermissionsHandler) ListPermissions(c *gin.Context) {
	user, err := h.permissionService.GetUser(c)

	isSuperAdmin, err := h.permissionService.IsSuperAdmin(user.Roles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ocorreu um erro"})
		return
	}

	if !isSuperAdmin {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ocorreu um erro"})
		return
	}

	permissions, err := h.permissionUseCase.ListAllPermissions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ocorreu um erro"})
		return
	}

	c.JSON(http.StatusOK, permissions)
}

func (h *PermissionsHandler) AddResourceToPermission(c *gin.Context) {
	var req dto.AddResourceToPermissionDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	h.permissionUseCase.AddResourceToPermission(req.PermissionID, req.ResourceID)
}

func (h *PermissionsHandler) RemoveResourceFromPermission(c *gin.Context) {
	var req dto.RemoveResourceFromPermissionDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	h.permissionUseCase.RemoveResourceFromPermission(req.PermissionID, req.ResourceID)
}

// func (h *PermissionsHandler) ListResourcesByPermission(c *gin.Context) {
// 	permissionID, _ := strconv.ParseUint(c.Param("id"), 10, 64)

// 	h.permissionUseCase.ListResourcesByPermission(permissionID)
// }

func (h *PermissionsHandler) CreatePermission(c *gin.Context) {
	var req dto.CreatePermissionDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	permission := &models.Permission{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := h.permissionUseCase.CreatePermission(permission); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create permission: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, permission)
}

func (h *PermissionsHandler) UpdatePermission(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid permission ID"})
		return
	}

	var req dto.UpdatePermissionDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	permission, err := h.permissionUseCase.FindPermissionByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permission not found"})
		return
	}

	if req.Name != "" {
		permission.Name = req.Name
	}
	if req.Description != "" {
		permission.Description = req.Description
	}

	if err := h.permissionUseCase.UpdatePermission(permission); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update permission: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, permission)
}
