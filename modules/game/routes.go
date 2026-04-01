package game

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mikaellpc4/meubaba_server/helpers"
	"github.com/mikaellpc4/meubaba_server/types"
)

type Handler struct {
	Service types.GameService
}

func NewHandler(service types.GameService) *Handler {
	return &Handler{Service: service}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	v1 := helpers.GetV1Router(r)
	{
		v1.GET("/records", h.handleGetRecords)
		v1.POST("/records/schedule", h.handleScheduleRecord)
	}
}

func (h *Handler) handleGetRecords(c *gin.Context) {
	var filter types.GameFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	record, err := h.Service.Get(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch records"})
		return
	}

	c.JSON(http.StatusCreated, record)
}

func (h *Handler) handleScheduleRecord(c *gin.Context) {
	var newRecord types.Game
	if err := c.ShouldBindJSON(&newRecord); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Service.Schedule(c.Request.Context(), &newRecord); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not schedule recording"})
		return
	}

	c.JSON(http.StatusCreated, newRecord)
}
