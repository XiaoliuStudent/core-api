package app

import (
	"core-api/internal/context"
	"core-api/internal/register"
	"github.com/gin-gonic/gin"
)

type GinEngine struct {
	Ctx    *context.AppContext
	Engine *gin.Engine
}

func NewEngine(ctx *context.AppContext) *GinEngine {
	return &GinEngine{Ctx: ctx, Engine: gin.Default()}
}

func (e *GinEngine) Run() error {
	// 创建模型
	err := register.Models(e.Ctx)
	if err != nil {
		return err
	}

	// 注册中间件
	err = register.Middlewares(e.Engine)
	if err != nil {
		return err
	}

	// 注册路由
	err = register.Routers(e.Ctx, e.Engine)
	if err != nil {
		return err
	}

	// 启动服务
	return e.Engine.Run(e.Ctx.Cfg.Server.Addr)
}
