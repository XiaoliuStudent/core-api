package register

import (
	"core-api/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Middlewares(g *gin.Engine) error {
	g.Use(middleware.TraceMiddleware())
	g.Use(middleware.TokenMiddleware())
	g.Use(middleware.ResponseMiddleware())
	g.Use(middleware.PromMiddleware())
	return nil
}
