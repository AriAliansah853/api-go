package controllers

import (
	"net/http"
	"sso-jwt-abac/controllers/outlet/service"
	"sso-jwt-abac/models"

	"github.com/gin-gonic/gin"
)

type OutletController struct {
	service service.OutletService
}

func NewOutletController(service service.OutletService) *OutletController {
	return &OutletController{service: service}
}

func (ctrl *OutletController) CreateOutlet(c *gin.Context) {
	var input models.Outlet
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ctrl.service.CreateOutlet(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Outlet created successfully",
		"data":    input,
	})
}

func (ctrl *OutletController) GetOutlets(c *gin.Context) {
	outlets, err := ctrl.service.GetAllOutlets()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Outlets retrieved successfully",
		"data":    outlets,
	})
}

func (ctrl *OutletController) GetOutlet(c *gin.Context) {
	id := c.Param("id")

	outlet, err := ctrl.service.GetOutletByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Outlet retrieved successfully",
		"data":    outlet,
	})
}

func (ctrl *OutletController) UpdateOutlet(c *gin.Context) {
	id := c.Param("id")

	var input models.Outlet
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	outlet, err := ctrl.service.UpdateOutlet(id, &input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Outlet updated successfully",
		"data":    outlet,
	})
}

func (ctrl *OutletController) DeleteOutlet(c *gin.Context) {
	id := c.Param("id")

	if err := ctrl.service.DeleteOutlet(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Outlet deleted successfully",
	})
}
