package response

import (
	"core-api/internal/schema"
	"fmt"
	"github.com/gin-gonic/gin"
)

func Error(g *gin.Context, err interface{}) {
	if err, ok := err.(error); ok {
		_ = g.Error(err)
	}
	r := schema.Response{HttpCode: 500, Code: 99999, Message: "error", Result: fmt.Sprintf("%v", err)}
	g.Set("response", r)
}

func OK(g *gin.Context, result interface{}) {
	r := schema.Response{HttpCode: 200, Code: 200, Message: "success", Result: result}
	g.Set("response", r)
}

func Common(g *gin.Context, http, code int, message string, result interface{}) {
	r := schema.Response{HttpCode: http, Code: code, Message: message, Result: fmt.Sprintf("%v", result)}
	g.Set("response", r)
}

func Unknown(err any) (int, schema.Response) {
	return 502, schema.Response{HttpCode: 502, Code: 49999, Message: "panic error", Result: fmt.Sprintf("%v", err)}
}

func Panic(err any) (int, schema.Response) {
	return 502, schema.Response{HttpCode: 502, Code: 49998, Message: "panic error", Result: fmt.Sprintf("%v", err)}
}

func Uncaught() (int, schema.Response) {
	return 501, schema.Response{HttpCode: 501, Code: 49997, Message: "uncaught error", Result: nil}
}

func Parse(err any) (int, schema.Response) {
	return 500, schema.Response{HttpCode: 500, Code: 49996, Message: "JSON解析错误", Result: fmt.Sprintf("%v", err)}
}

func Verity(err any) (int, schema.Response) {
	return 500, schema.Response{HttpCode: 500, Code: 49995, Message: "JSON解析错误", Result: fmt.Sprintf("%v", err)}
}
