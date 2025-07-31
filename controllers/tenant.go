// controllers/tenant.go
package controllers

import (
	"net/http"
	"sso-jwt-abac/config"
	"sso-jwt-abac/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateTenant(c *gin.Context) {
	var input models.Tenant
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	input.ID = uuid.New()
	input.CreatedAt = time.Now()
	input.UpdatedAt = time.Now()

	if err := config.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, input)
}

func GetTenants(c *gin.Context) {
	var tenants []models.Tenant
	config.DB.Find(&tenants)
	c.JSON(http.StatusOK, tenants)
}

func GetTenant(c *gin.Context) {
	id := c.Param("id")
	var tenant models.Tenant
	if err := config.DB.First(&tenant, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tenant not found"})
		return
	}
	c.JSON(http.StatusOK, tenant)
}

func UpdateTenant(c *gin.Context) {
	id := c.Param("id")
	var tenant models.Tenant
	if err := config.DB.First(&tenant, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tenant not found"})
		return
	}

	var input models.Tenant
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input.UpdatedAt = time.Now()
	config.DB.Model(&tenant).Updates(input)
	c.JSON(http.StatusOK, tenant)
}

func DeleteTenant(c *gin.Context) {
	id := c.Param("id")
	var tenant models.Tenant
	if err := config.DB.First(&tenant, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tenant not found"})
		return
	}
	config.DB.Delete(&tenant)
	c.JSON(http.StatusOK, gin.H{"message": "Tenant deleted"})
}
