package handler

import (
	"agent-service-go/internal/premium"
	"net/http"

	"github.com/gin-gonic/gin"
)

// PremiumHandler 是保费试算的接口层：收 JSON、调 premium.Calculate、按约定回 JSON。
type PremiumHandler struct{}

func NewPremiumHandler() *PremiumHandler {
	return &PremiumHandler{}
}

// Calculate 处理 POST /api/v1/premium/calculate。
// 前端要的就是这个形状：请求 {category, age, years}，响应 {premium}。
// 这个接口不用登录就能调（试算页是公开的），所以没挂 AuthMiddleware。
//
// TODO 2（核心）：把函数体补完。
// 分步提示：
//  1. 先定义请求结构（写在函数上面）：
//     var req struct {
//     Category string `json:"category" binding:"required"`
//     Age      int    `json:"age"`
//     Years    int    `json:"years"`
//     }
//     —— 只有 category 加 binding:"required"：Age 和 Years 不能加，
//     因为 age = 0（新生儿）是合法值，gin 的 required 会把 0 当成“没传”；
//     年龄和年限的合法范围由 premium.Calculate 里验（TODO 1 的第 2 步），
//     handler 不重复写一遍。
//  2. 绑 JSON：
//     if err := c.ShouldBindJSON(&req); err != nil {
//     c.JSON(http.StatusBadRequest, gin.H{"detail": "invalid request"})
//     return
//     }
//     —— 和登录模块的 handler 同一个套路（TODO 4a/4b 的第 2 步）。
//  3. 调计算层：
//     amount, err := premium.Calculate(req.Category, req.Age, req.Years)
//     —— 需要补的 import：agent-service-go/internal/premium（填完 TODO 1 再加，
//     没填之前加了也用不上；和登录模块“填完 TODO 1 再 tidy”是同一个道理）。
//     if err != nil {
//     c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
//     return
//     }
//     —— 险种不存在、年龄/年限越界，都是调用方传错了数，所以回 400，
//     不是 500；detail 里直接放 err 的原话（"unknown category" 这种），
//     前端能看懂，调试时也一眼知道错在哪。
//  4. 成功回 200：
//     c.JSON(http.StatusOK, gin.H{"premium": amount})
func (h *PremiumHandler) Calculate(c *gin.Context) {
	var req struct {
		Category string `form:"category" binding:"required"`
		Age      int    `json:"age"`
		Years    int    `json:"years"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"detail": "invalid request"})
		return
	}
	amount, err := premium.Calculate(req.Category, req.Age, req.Years)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"premium": amount})

}

// RegisterRoutes 把保费试算接口挂到路由上。
func (h *PremiumHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/premium/calculate", h.Calculate)
}
