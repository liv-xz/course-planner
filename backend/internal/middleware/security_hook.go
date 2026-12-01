package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
)

// ForbiddenLogger 越权访问日志钩子，由 router 注入，避免 middleware 直接依赖 service。
type ForbiddenLogger func(ctx context.Context, userID int64, role, path, reason string)

var forbiddenLogger ForbiddenLogger

// SetForbiddenLogger 设置越权日志记录器。
func SetForbiddenLogger(fn ForbiddenLogger) {
	forbiddenLogger = fn
}

func logForbidden(c *gin.Context, reason string) {
	if forbiddenLogger == nil {
		return
	}
	forbiddenLogger(c.Request.Context(), c.GetInt64(CtxUserID), c.GetString(CtxRole), c.FullPath(), reason)
}
