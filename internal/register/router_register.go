package register

import (
	"core-api/internal/context"
	"core-api/internal/router"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func Routers(svc *context.AppContext, g *gin.Engine) error {
	// 注册核心路由
	api := g.Group("/api")
	router.RegisterCoreRouter(svc, api)

	// metrics 路由
	g.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// 注册本地路由
	local := g.Group("/local")
	router.RegisterLocalRouter(svc, local)

	return nil
}
