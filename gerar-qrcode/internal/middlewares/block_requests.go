package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func BlockRequestWithoutHeader() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		reverseProxyHeader := ctx.GetHeader("X-Reverse-Proxy-QRCF")

		if reverseProxyHeader == "" {
			ctx.AbortWithStatus(http.StatusForbidden)
		}

		ctx.Next()
	}
}
