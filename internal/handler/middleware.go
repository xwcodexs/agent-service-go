package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func ZapLogger(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		// 第 9 章脚手架加的：handler 走 Fail 时会把真实错误记进 c.Errors，
		// 这里统一打进日志——不然客户端只看到笼统的 500，服务端日志里也找不到
		// 到底错在哪（比如超时的 context deadline exceeded 就藏在这里）。
		if len(c.Errors) > 0 {
			log.Error("request error",
				zap.String("path", c.Request.URL.Path),
				zap.String("error", c.Errors.String()),
			)
		}
		log.Info("access",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
		)
	}
}

func ZapRecovery(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("panic recovered", zap.Any("panic", r))
				c.AbortWithStatusJSON(500, gin.H{"detail": "internal error"})
			}
		}()
		c.Next()
	}
}
