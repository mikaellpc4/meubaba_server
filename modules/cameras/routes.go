package cameras

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mikaellpc4/meubaba_server/helpers"
	"github.com/mikaellpc4/meubaba_server/types"
)

type Handler struct {
	Service types.CameraService
}

func NewHandler(service types.CameraService) *Handler {
	return &Handler{Service: service}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	v1 := helpers.GetV1Router(r)
	{
		v1.GET("/cameras", h.handleGetCameras)
		v1.POST("/cameras", h.handleCreateCamera)
		v1.PATCH("/cameras", h.handleUpdateCamera)
	}
}

func (h *Handler) handleGetCameras(c *gin.Context) {
	var filter types.CameraFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cameras, err := h.Service.Get(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch cameras"})
		return
	}
	c.JSON(http.StatusOK, cameras)
}

func (h *Handler) handleCreateCamera(c *gin.Context) {
	var camera types.Camera
	if err := c.ShouldBindJSON(&camera); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	if err := h.Service.Create(&camera); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create camera"})
		return
	}
	c.JSON(http.StatusCreated, camera)
}

func (h *Handler) handleUpdateCamera(c *gin.Context) {
	var camera types.Camera
	if err := c.ShouldBindJSON(&camera); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	if err := h.Service.Update(&camera); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update camera"})
		return
	}
	c.JSON(http.StatusOK, camera)
}
