package helpers

import "github.com/gin-gonic/gin"

func GetV1Router(r *gin.Engine) *gin.RouterGroup {
	return r.Group("/api/v1")
}
