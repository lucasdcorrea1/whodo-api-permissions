package handlers

import (
	"net/http"
	"strconv"

	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/interfaces/http/dto"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/models"

	"github.com/gin-gonic/gin"
)

type ResourceHandler struct {
	resourceUseCase usecases.ResourceUseCase
}

func NewResourceHandler(resourceUseCase usecases.ResourceUseCase) *ResourceHandler {
	return &ResourceHandler{resourceUseCase: resourceUseCase}
}

func (h *ResourceHandler) CreateResource(c *gin.Context) {
	var req dto.CreateResourceDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	resource := &models.Resource{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := h.resourceUseCase.CreateResource(resource); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create resource: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resource)
}

func (h *ResourceHandler) UpdateResource(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid resource ID"})
		return
	}

	var req dto.UpdateResourceDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	resource, err := h.resourceUseCase.FindResourceByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Resource not found"})
		return
	}

	if req.Name != "" {
		resource.Name = req.Name
	}
	if req.Description != "" {
		resource.Description = req.Description
	}

	if err := h.resourceUseCase.UpdateResource(resource); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update resource: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resource)
}

func (h *ResourceHandler) ListResourcesByPermission(c *gin.Context) {
	permissionID, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	resources, err := h.resourceUseCase.ListResourcesByPermission(permissionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list resources: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resources)
}

func (h *ResourceHandler) AddPermissionToResource(c *gin.Context) {
	var req dto.AddPermissionToResourceDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	h.resourceUseCase.AddPermissionToResource(req.ResourceID, req.PermissionID)
}

func (h *ResourceHandler) RemovePermissionFromResource(c *gin.Context) {
	var req dto.RemovePermissionFromResourceDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	h.resourceUseCase.RemovePermissionFromResource(req.ResourceID, req.PermissionID)
}

func (h *ResourceHandler) ListPermissionsByResource(c *gin.Context) {
	resourceID, _ := strconv.ParseUint(c.Param("resource_id"), 10, 64)

	permissions, err := h.resourceUseCase.ListPermissionsByResource(resourceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list permissions: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, permissions)
}
