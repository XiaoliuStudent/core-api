package handler

import (
	"core-api/internal/response"
	"core-api/internal/service"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

func (h *UserHandler) List(c *gin.Context) {
	user, err := h.service.List()
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, user)
}
func (h *UserHandler) Create(c *gin.Context) {
}
func (h *UserHandler) Delete(c *gin.Context) {
}
func (h *UserHandler) Update(c *gin.Context) {
}
