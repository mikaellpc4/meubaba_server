package cameras

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func Init(r *gin.Engine, db *sql.DB) (*Service, *Handler) {
	service := NewService(db)
	handler := NewHandler(service)
	handler.RegisterRoutes(r)

	return service, handler
}
