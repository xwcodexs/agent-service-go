package handler

import (
	"agent-service-go/internal/model"
	"errors"
	"net/http"
	"strconv"

	"agent-service-go/internal/service"

	"github.com/gin-gonic/gin"
)

// PolicyHandler 是保单模块的接口层。这三个接口都要登录，
// RegisterRoutes 里统一挂 AuthMiddleware——没带有效 token 的请求
// 到不了下面的函数，到了的，c 里已经有 user_id 了。
type PolicyHandler struct {
	svc *service.PolicyService
}
type createPolicyRequest struct {
	ProductID int64  `json:"product_id" binding:"required"`
	Holder    string `json:"holder" binding:"required"`
	Age       int    `json:"age"`
	Years     int    `json:"years"`
}

func NewPolicyHandler(svc *service.PolicyService) *PolicyHandler {
	return &PolicyHandler{svc: svc}
}

// currentUserID 从 context 里取 middleware 放进来的 user_id（脚手架已给好）。
func currentUserID(c *gin.Context) int64 {
	v, _ := c.Get("user_id")
	id, _ := v.(int64)
	return id
}

// Create 处理 POST /api/v1/policies。
// 请求：{product_id, holder, age, years}，幂等键走请求头 Idempotency-Key。
// 响应：保单本身。第一次建回 201，同一个幂等键重复提交回 200 + 原来那张单。
//
// TODO 4（核心）：把函数体补完。方向：
//  1. 绑 JSON（老套路）。product_id 和 holder 该不该加 binding:"required"？
//     age / years 呢——回想保费 handler 里为什么 age 不加 required。
//  2. 幂等键从哪读？c.GetHeader 读哪个头？读不到时是 handler 拦，
//     还是交给 service 拦？（service 里已经有对应错误了，想想分工。）
//  3. 调 service 时 userID 从哪来？千万别从请求体里收 user_id——为什么？
//  4. 错误翻译：ErrProductNotFound -> 找不到对应得，ErrMissingIdempotencyKey -> ?，
//     premium 那几个校验错误（年龄越界等）-> ?，剩下的走 Fail。
//     用 errors.Is 认，别拿字符串比。
//  5. 成功时 created 是 true / false 分别回哪个状态码？为什么重复提交
//     不回 409？（和注册重名回 409 对比一下：那次是真冲突，这次呢？）
func (h *PolicyHandler) Create(c *gin.Context) {
	var req createPolicyRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "invalid request"})
		return
	}
	key := c.GetHeader("Idempotency-Key")
	policy, created, err := h.svc.CreatePolicy(
		c.Request.Context(),
		currentUserID(c),
		service.CreatePolicyInput{
			ProductID:      req.ProductID,
			Holder:         req.Holder,
			Age:            req.Age,
			Years:          req.Years,
			IdempotencyKey: key,
		},
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrProductNotFound):
			c.JSON(http.StatusNotFound, gin.H{"detail": err.Error()})
		case errors.Is(err, service.ErrMissingIdempotencyKey):
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		default:
			Fail(c, err) // 剩下的交给统一兜底
		}
		return
	}
	if created {
		c.JSON(http.StatusCreated, policy)
		return
	}
	c.JSON(http.StatusOK, policy)

}

// List 处理 GET /api/v1/policies，只回当前用户自己的单。
//
// TODO 5（简单）：调 service、出错走 Fail、成功把列表原样回出去。
// 想想：列表为空时回 [] 还是 null？前端拿到 null 会怎么样？
// （service / repository 那边已经保证了非 nil，你确认一下在哪。）
func (h *PolicyHandler) List(c *gin.Context) {
	policies, err := h.svc.ListPolicies(c.Request.Context(), currentUserID(c))
	if err != nil {
		policies = []model.Policy{}
	}
	c.JSON(http.StatusOK, policies)

}

// Cancel 处理 POST /api/v1/policies/:id/cancel，退保。
//
// TODO 6（核心）：把函数体补完。方向：
//  1. 单号从哪来？URL 里的 :id 用什么取，取出来是 string 还是数字？
//     转数字失败（比如传了 abc）回什么状态码？
//  2. 调 service 退保。ErrPolicyNotFound -> ?，
//     ErrInvalidTransition -> ?（想想 409 的含义：请求没错，
//     是当前状态不允许。注册重名也是这个码。）
//  3. 成功回什么？把退保后的单回出去，前端能直接刷新状态。
func (h *PolicyHandler) Cancel(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}
	policy, err := h.svc.CancelPolicy(c.Request.Context(), currentUserID(c), id)
	if err != nil {
		switch {
		case
		errors.Is(err, service.ErrPolicyNotFound):
			c.JSON(http.StatusNotFound, gin.H{"detail": err.Error()})
			return
		case errors.Is(err, service.ErrInvalidTransition):
			c.JSON(http.StatusConflict, gin.H{"detail": err.Error()})
			return
		default:
			Fail(c, err) // 剩下的交给统一兜底
		}
	}
	c.JSON(http.StatusOK, policy)

}

// RegisterRoutes 把保单的三个接口挂上，整组先过 AuthMiddleware。
// secret 从 main.go 传进来（config 里的 jwt.secret），和 /me 同一个。
func (h *PolicyHandler) RegisterRoutes(rg *gin.RouterGroup, secret string) {
	g := rg.Group("", AuthMiddleware(secret))
	g.POST("/policies", h.Create)
	g.GET("/policies", h.List)
	g.POST("/policies/:id/cancel", h.Cancel)
}

// 下面两个 import 先占位，填 TODO 时会用到；填完记得删掉这两行占位。
var (
	_ = errors.Is
	_ = strconv.ParseInt
)
