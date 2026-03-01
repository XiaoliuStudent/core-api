package handler

import (
	"core-api/internal/response"
	"core-api/internal/schema"
	"core-api/internal/service"
	"github.com/gin-gonic/gin"
)

type MenuHandler struct {
	service *service.MenuService
}

func NewMenuHandler(service *service.MenuService) *MenuHandler {
	return &MenuHandler{service: service}
}

func (h *MenuHandler) Create(c *gin.Context) {
	var req schema.MenuReq

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	err := h.service.Save(&req)
	if err != nil {
		response.Error(c, err)
	}

	response.OK(c, "创建成功")
}

func (h *MenuHandler) Update(c *gin.Context) {
	var req schema.MenuReq

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	err := h.service.Save(&req)
	if err != nil {
		response.Error(c, err)
	}
	response.OK(c, "保存成功")
}

func (h *MenuHandler) List(c *gin.Context) {
	menus, err := h.service.List()

	if err != nil {
		response.Error(c, err)
	}

	response.OK(c, menus)
}

func (h *MenuHandler) Access(c *gin.Context) {
	menus, err := h.service.Access(1)

	if err != nil {
		response.Error(c, err)
	}

	response.OK(c, menus)
}

func (h *MenuHandler) Delete(c *gin.Context) {
	var req schema.MenuReq

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	err := h.service.Delete(&req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "删除成功")
}

func (h *MenuHandler) Sort(c *gin.Context) {
	var menus []schema.MenuReq
	if err := c.ShouldBindJSON(&menus); err != nil {
		response.Error(c, err)
		return
	}

	err := h.service.Sort(&menus)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "保存成功")
	return
}
