package arenas

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mikaellpc4/meubaba_server/helpers"
	"github.com/mikaellpc4/meubaba_server/types"
)

type Handler struct {
	Service types.ArenaService
}

func NewHandler(service types.ArenaService) *Handler {
	return &Handler{Service: service}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	v1 := helpers.GetV1Router(r)
	{
		v1.GET("/arenas", h.handleGetArenas)
		v1.POST("/arenas", h.handleCreateArena)
		v1.PATCH("/arenas", h.handleUpdateArena)
	}
}

func (h *Handler) handleGetArenas(c *gin.Context) {
	arenas, err := h.Service.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch arenas"})
		return
	}
	c.JSON(http.StatusOK, arenas)
}

func (h *Handler) handleCreateArena(c *gin.Context) {
	var arena types.Arena
	if err := c.ShouldBindJSON(&arena); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	if err := h.Service.Create(&arena); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create arena"})
		return
	}
	c.JSON(http.StatusCreated, arena)
}

func (h *Handler) handleUpdateArena(c *gin.Context) {
	var arena types.Arena
	if err := c.ShouldBindJSON(&arena); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	if err := h.Service.Update(&arena); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update arena"})
		return
	}
	c.JSON(http.StatusOK, arena)
}
