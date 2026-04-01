package fields

import (
	"database/sql"

	"github.com/gin-gonic/gin"
)

func Init(r *gin.Engine, db *sql.DB) {
	service := NewService(db)
	handler := NewHandler(service)
	handler.RegisterRoutes(r)
}
