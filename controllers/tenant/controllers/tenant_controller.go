package controllers

import (
	"net/http"
	"sso-jwt-abac/controllers/tenant/service"
	"sso-jwt-abac/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TenantController struct {
	service service.TenantService
}

func NewTenantController(service service.TenantService) *TenantController {
	return &TenantController{service: service}
}

func (ctrl *TenantController) CreateTenant(c *gin.Context) {
	var input models.Tenant
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.service.CreateTenant(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Tenant created successfully",
		"data":    input,
	})
}

func (ctrl *TenantController) GetTenants(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	pagination := service.PaginationParams{
		Limit:       limit,
		Page:        offset,
		WithOutlets: c.DefaultQuery("with_outlets", "false") == "true",
	}

	tenants, err := ctrl.service.GetAllTenants(pagination)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tenants retrieved successfully",
		"data":    tenants,
	})
}

func (ctrl *TenantController) GetTenant(c *gin.Context) {
	id := c.Param("id")

	tenant, err := ctrl.service.GetTenantByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tenant retrieved successfully",
		"data":    tenant,
	})
}

func (ctrl *TenantController) UpdateTenant(c *gin.Context) {
	id := c.Param("id")

	var input models.Tenant
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenant, err := ctrl.service.UpdateTenant(id, &input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tenant updated successfully",
		"data":    tenant,
	})
}

func (ctrl *TenantController) DeleteTenant(c *gin.Context) {
	id := c.Param("id")

	if err := ctrl.service.DeleteTenant(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tenant deleted successfully",
	})
}

func (ctrl *TenantController) UpdateTenantStatus(c *gin.Context) {
	id := c.Param("id")

	var payload struct {
		Status string `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenant, err := ctrl.service.UpdateTenantStatus(id, payload.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tenant and outlets status updated successfully",
		"data":    tenant,
	})
}
