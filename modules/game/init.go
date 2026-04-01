package game

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"github.com/mikaellpc4/meubaba_server/modules/arenas"
	"github.com/mikaellpc4/meubaba_server/modules/cameras"
)

func Init(
	r *gin.Engine,
	db *sql.DB,
	cameraService *cameras.Service,
	arenaService *arenas.Service,
) {
	service := NewService(db, cameraService, arenaService)
	handler := NewHandler(service)
	handler.RegisterRoutes(r)
}
