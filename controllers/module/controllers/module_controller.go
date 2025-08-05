package controllers

import (
	"net/http"
	"sso-jwt-abac/controllers/module/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ModuleController struct {
	service service.ModuleService
}

func NewModuleController(s service.ModuleService) *ModuleController {
	return &ModuleController{service: s}
}

func (mc *ModuleController) GetFeatures(c *gin.Context) {
	tenantIDStr := c.Param("tenant_id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant_id"})
		return
	}

	features, err := mc.service.GetMergedFeatures(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, features)
}
