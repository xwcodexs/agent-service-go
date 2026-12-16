package handler

import (
	"agent-service-go/internal/auth"
	"encoding/hex"
	"math/rand"
	"net/http"
	"strings"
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
				zap.String("request_id", c.GetString("request_id")),
				zap.String("path", c.Request.URL.Path),
				zap.String("error", c.Errors.String()),
			)
		}
		log.Info("access",
			zap.String("request_id", c.GetString("request_id")),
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

// AuthMiddleware 是登录鉴权的关卡：只有带了有效 token 的请求才能通过。
// 挂法见 main.go：v1.GET("/me", handler.AuthMiddleware(cfg.JWTSecret), authH.Me)。
// 以后保单、理赔模块要“只看自己的单”，也是挂这个 middleware，
// 再从 c.Get("user_id") 里取当前用户——不用每个 handler 各写一遍验 token。
//
// TODO 5（核心）：把函数体补完。
// 需要补的 import：strings、agent-service-go/internal/auth
// （net/http 已经在文件头了，占位体在用它，别重复加）。
// 分步提示：
//  1. 读请求头：
//     tokenString := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
//     if tokenString == "" {
//     c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "missing token"})
//     return
//     }
//     —— 前端存的格式就是 "Bearer <token>"（见 src/api/http.js 的拦截器），
//     TrimPrefix 把 "Bearer " 这段前缀去掉，只留 token 本身；
//     请求头根本没带 Authorization 时，TrimPrefix 原样返回 ""，
//     正好和“没带 token”同一种处理。
//     —— AbortWithStatusJSON 和 c.JSON 的区别：Abort 还会拦住后面的 handler，
//     让请求到此为止；只 c.JSON 的话，后面的 handler 还会继续跑，
//     等于门没锁上。
//  2. 验 token：
//     claims, err := auth.ParseToken(secret, tokenString)
//     if err != nil {
//     c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "invalid token"})
//     return
//     }
//     —— 签名不对、过期了，ParseToken 都会返回 error，
//     这里不区分原因，统一回 401 {"detail": "invalid token"}。
//  3. 把身份放进 context，交给后面的 handler：
//     c.Set("user_id", claims.UserID)
//     c.Set("username", claims.Username)
//     c.Next()
//     —— c.Set 是 gin 的“请求内传话”：同一个请求里，后面的 handler
//     用 c.Get("user_id") 就能取到。/me 就是这么拿到当前用户的（TODO 4c）。
//     注意 user_id 是 int64，别在 handler 里把它当 string 使。
func AuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		if tokenString == "" {
			c.AbortWithStatusJSON(401, gin.H{"detail": "token is empty"})
			return
		}
		claims, err := auth.ParseToken(secret, tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"detail": "invalid token"})
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()

	}
}

// RequestID 给每个请求编一个号：前端带了 X-Request-ID 就用它的，
// 没带就自己生成一个。号码塞进 c、也写回响应头，日志里带上它，
// 出问题时拿这个号能把一次请求的日志全捞出来。
// TODO 1（核心）：把函数体补完。方向：
//  1. 先 c.GetHeader("X-Request-ID") 读前端带的。
//  2. 为空就生成：crypto/rand 读 8 个随机字节，hex.EncodeToString
//     编成 16 位十六进制字符串。
//  3. c.Set("request_id", id) 塞进档案袋（和 user_id 一个套路），
//     c.Header("X-Request-ID", id) 写回响应头让前端也能拿到。
//  4. 最后 c.Next() 放行——中间件不 Next，后面的 handler 永远不执行。
//     这个中间件要挂在 ZapLogger 前面，为什么？想想日志里
//     request_id 是谁、在什么时候读的。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("X-Request-ID")
		if header == "" {
			b := make([]byte, 8)              // 8 个空字节的切片
			rand.Read(b)                      // 往里填随机数
			header = hex.EncodeToString(b)
		}
		c.Set("request_id", header)
		c.Header("X-Request-ID", header)
		c.Next()

	}
}
