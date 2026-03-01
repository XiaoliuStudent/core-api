package middleware

import (
	"core-api/internal/response"
	"core-api/internal/schema"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"net/http"
)

func ResponseMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 捕获 panic 错误
		defer func() {
			if err := recover(); err != nil {
				c.JSON(response.Panic(err))
			}
		}()

		// 执行后续的handler
		c.Next()

		// handler自行处理无需封装
		if c.Writer.Written() {
			return
		}

		// 优先处理错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			// 解析错误
			var unmarshalTypeError *json.UnmarshalTypeError
			if errors.As(err, &unmarshalTypeError) {
				c.JSON(response.Parse(err))
				return
			}

			// 校验错误
			var validationErrors validator.ValidationErrors
			if errors.As(err, &validationErrors) {
				c.JSON(response.Verity(err))
				return
			}

			// 未知错误
			c.JSON(response.Unknown(err))
			return
		}

		// 封装业务状态
		resp, exists := c.Get("response")
		if exists {
			r, ok := resp.(*schema.Response)
			if ok {
				c.JSON(r.Code, resp)
				return
			}
			c.JSON(http.StatusOK, resp)
			return
		}

		// 空接口
		c.JSON(response.Uncaught())
	}
}
