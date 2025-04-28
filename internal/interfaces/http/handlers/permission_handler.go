package handlers

import (
	"net/http"
	"strconv"

	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/interfaces/http/dto"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/models"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/usecases"

	"github.com/gin-gonic/gin"
)

type PermissionsHandler struct {
	permissionUseCase usecases.PermissionUseCase
}

func NewPermissionsHandler(permissionUseCase usecases.PermissionUseCase) *PermissionsHandler {
	return &PermissionsHandler{permissionUseCase: permissionUseCase}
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
