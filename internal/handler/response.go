package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Fail 是统一错误响应：所有 handler 出错都走这里，不要各写各的。
// 规则：gorm.ErrRecordNotFound → 404 {"detail":"resource not found"}；
// 其余错误 → 500 {"detail":"internal error"}。
//
// TODO 练习 5：把函数体补完。对照讲义 7.4。
// 提示：
//   - 用 errors.Is(err, gorm.ErrRecordNotFound) 判断是不是“没找到”这一类错误
//     （需要 import "errors" 和 "gorm.io/gorm"）
//   - c.JSON(http.StatusNotFound, gin.H{"detail": "resource not found"})，写完 return
//   - 剩下的统一 c.JSON(http.StatusInternalServerError, gin.H{"detail": "internal error"})
//     （需要 import "net/http"）
func Fail(c *gin.Context, err error) {
	// 第 9 章脚手架加的一行：把真实错误记进 gin 的错误列表，
	// ZapLogger 中间件会把它打进日志（客户端看到的响应不变，仍是笼统的 detail）。
	// 没有这一行，超时到底是不是 context deadline exceeded 就无从查证。
	c.Error(err)
	errors.Is(err, gorm.ErrRecordNotFound)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"detail": "resource not found"})
		return
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "internal error"})
	}

}
