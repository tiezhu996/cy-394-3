package handler

import (
	"fitnessapi/internal/constants"
	"fitnessapi/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type StatsHandler struct {
	recordSvc service.RecordService
	userSvc   service.UserService
}

func NewStatsHandler(recordSvc service.RecordService, userSvc service.UserService) StatsHandler {
	return StatsHandler{recordSvc: recordSvc, userSvc: userSvc}
}
func (h StatsHandler) Types(c *gin.Context) { c.JSON(http.StatusOK, constants.METValues) }
func (h StatsHandler) Stats(c *gin.Context) {
	userID, _ := strconv.Atoi(c.DefaultQuery("user_id", "1"))
	age := h.userSvc.GetAge(uint(userID))
	records, err := h.recordSvc.List(uint(userID), nil, nil)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, service.BuildSummary(records, age))
}
func (h StatsHandler) PR(c *gin.Context) {
	userID, _ := strconv.Atoi(c.DefaultQuery("user_id", "1"))
	records, err := h.recordSvc.List(uint(userID), nil, nil)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, service.PersonalRecords(records))
}
