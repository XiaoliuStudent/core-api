package router

import (
	"core-api/internal/context"
	"github.com/gin-gonic/gin"
)

func RegisterLocalRouter(svc *context.AppContext, rg *gin.RouterGroup) {
	rg.Group("/local")
}
