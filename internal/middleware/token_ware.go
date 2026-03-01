package middleware

import "github.com/gin-gonic/gin"

func TokenMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("trace_id")
		if token == "" {
			//c.Abort()
		}
	}
}
