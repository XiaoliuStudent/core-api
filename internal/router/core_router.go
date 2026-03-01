package router

import (
	"core-api/internal/context"
	"core-api/internal/handler"
	"core-api/internal/repo"
	"core-api/internal/service"
	"github.com/gin-gonic/gin"
)

func RegisterCoreRouter(svc *context.AppContext, rg *gin.RouterGroup) {
	{
		h := handler.NewUserHandler(service.NewUserService(repo.NewUserRepo(svc.DB)))
		rg.POST("/user/create", h.Create)
		rg.POST("/user/delete", h.Delete)
		rg.POST("/user/update", h.Update)
		rg.POST("/user/list", h.List)
	}
	{
		h := handler.NewMenuHandler(service.NewMenuService(repo.NewMenuRepo(svc.DB)))
		rg.POST("/menu/create", h.Create)
		rg.POST("/menu/delete", h.Delete)
		rg.POST("/menu/update", h.Update)
		rg.POST("/menu/sort", h.Sort)
		rg.POST("/menu/list", h.List)
	}
	{
		h := handler.NewMenuHandler(service.NewMenuService(repo.NewMenuRepo(svc.DB)))
		rg.POST("/access/menu/list", h.Access)
	}

}
