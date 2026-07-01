package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/service"
	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/model"
)

type DeviceHandler struct {
	service *service.DeviceService
}

func NewDeviceHandler(s *service.DeviceService) *DeviceHandler {
	return &DeviceHandler{service: s}
}

func (h *DeviceHandler) RegisterDevice(c *gin.Context) {
	var req model.RegisterDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "невалидный запрос: " + err.Error()})
		return
	}

	result, err := h.service.RegisterDevice(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *DeviceHandler) UpdateStatus(c *gin.Context) {
	imei := c.Param("imei")

	var req model.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "невалидный запрос: " + err.Error()})
		return
	}

	result, err := h.service.UpdateDeviceStatus(c.Request.Context(), imei, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *DeviceHandler) GetDevice(c *gin.Context) {
	imei := c.Param("imei")

	device, err := h.service.GetDevice(c.Request.Context(), imei)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, device)
}

func (h *DeviceHandler) GetHistory(c *gin.Context) {
	imei := c.Param("imei")

	history, err := h.service.GetHistory(c.Request.Context(), imei)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"imei":    imei,
		"count":   len(history),
		"history": history,
	})
}

func (h *DeviceHandler) VerifyIntegrity(c *gin.Context) {
	imei := c.Param("imei")

	valid, err := h.service.VerifyIntegrity(c.Request.Context(), imei)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"imei":         imei,
		"integrity_ok": valid,
	})
}
