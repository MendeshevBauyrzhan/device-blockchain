package api

import (
	"github.com/gin-gonic/gin"

	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/service"
)

// NewRouter собирает все маршруты. Контроль ролей выполняется
// смарт-контрактом DeviceRegistry (OPERATOR_ROLE и т.д.) —
// HTTP-слой в этом MVP не требует аутентификации.
func NewRouter(deviceService *service.DeviceService) *gin.Engine {
	r := gin.Default()

	deviceHandler := NewDeviceHandler(deviceService)

	v1 := r.Group("/api/v1")
	{
		devices := v1.Group("/devices")
		{
			devices.POST("", deviceHandler.RegisterDevice)
			devices.PUT("/:imei/status", deviceHandler.UpdateStatus)
			devices.GET("/:imei", deviceHandler.GetDevice)
			devices.GET("/:imei/history", deviceHandler.GetHistory)
			devices.GET("/:imei/verify", deviceHandler.VerifyIntegrity)
		}
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}
