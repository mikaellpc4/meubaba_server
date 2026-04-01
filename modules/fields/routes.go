package fields

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mikaellpc4/meubaba_server/helpers"
	"github.com/mikaellpc4/meubaba_server/types"
)

type Handler struct {
	Service types.FieldService
}

func NewHandler(service types.FieldService) *Handler {
	return &Handler{Service: service}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	v1 := helpers.GetV1Router(r)
	{
		v1.GET("/fields", h.handleGetFields)
		v1.POST("/fields", h.handleCreateFields)
		v1.PATCH("/fields", h.handleUpdateFields)
	}
}

func (h *Handler) handleGetFields(c *gin.Context) {
	field, err := h.Service.Get()
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch fields"})
		return
	}

	c.JSON(200, field)
}

func (h *Handler) handleCreateFields(c *gin.Context) {
	var newField types.Field
	if err := c.ShouldBindJSON(&newField); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	if err := h.Service.Create(&newField); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create field"})
		return
	}

	c.JSON(http.StatusCreated, newField)
}

func (h *Handler) handleUpdateFields(c *gin.Context) {
	var updatedField types.Field
	if err := c.ShouldBindJSON(&updatedField); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	if err := h.Service.Update(&updatedField); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update field"})
		return
	}

	c.JSON(http.StatusCreated, updatedField)
}
