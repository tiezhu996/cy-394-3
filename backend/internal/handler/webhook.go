package handler

import (
	"fitnessapi/internal/model"
	"fitnessapi/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type WebhookHandler struct {
	recordSvc service.RecordService
	userSvc   service.UserService
}

func NewWebhookHandler(recordSvc service.RecordService, userSvc service.UserService) WebhookHandler {
	return WebhookHandler{recordSvc: recordSvc, userSvc: userSvc}
}
func (h WebhookHandler) Device(c *gin.Context) {
	var record model.WorkoutRecord
	if err := c.ShouldBindJSON(&record); err != nil {
		c.Error(err)
		return
	}
	if err := h.recordSvc.Create(&record); err != nil {
		c.Error(err)
		return
	}
	age := h.userSvc.GetAge(record.UserID)
	service.DecorateRecordZone(&record, age)
	c.JSON(http.StatusAccepted, gin.H{"accepted": true, "record_id": record.ID, "heart_rate_zone": record.HeartRateZone, "zone_label": record.ZoneLabel})
}
