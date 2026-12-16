package handler

import (
	"errors"
	"net/http"
	"strconv"

	"agent-service-go/internal/service"

	"github.com/gin-gonic/gin"
)

// ClaimHandler 是理赔模块的接口层。三个接口都要登录，
// RegisterRoutes 里统一挂 AuthMiddleware。
type ClaimHandler struct {
	svc *service.ClaimService
}

func NewClaimHandler(svc *service.ClaimService) *ClaimHandler {
	return &ClaimHandler{svc: svc}
}

type createClaimRequest struct {
	PolicyID int64  `json:"policy_id" binding:"required"`
	Reason   string `json:"reason" binding:"required"`
	Amount   int    `json:"amount"`
}

// Create 处理 POST /api/v1/claims。
// 请求：{policy_id, reason, amount}，响应：理赔单本身，201。
//
// TODO 4（核心）：把函数体补完。方向：
//  1. 绑 JSON（老套路）。amount 该不该加 binding:"required"？
//     想想 amount=0 时 required 和 service 校验谁先拦、回什么。
//  2. 调 service，userID 从哪来（和保单模块一样）。
//  3. 错误翻译：ErrPolicyNotFound -> ?，ErrPolicyNotActive -> ?，
//     ErrInvalidAmount -> ?，剩下的走 Fail。用 errors.Is 认。
//     想想：保单已退保还来理赔，是 400 还是 409？
//     409 是「请求没错、当前状态不允许」，退保两次就是它。
func (h *ClaimHandler) Create(c *gin.Context) {
	var req createClaimRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in := service.CreateClaimInput{
		PolicyID: req.PolicyID,
		Reason:   req.Reason,
		Amount:   req.Amount,
	}
	claim, err := h.svc.CreateClaim(
		c,
		currentUserID(c),
		in,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrPolicyNotFound):
			c.JSON(http.StatusNotFound, gin.H{"detail": err.Error()})
			return
		case errors.Is(err, service.ErrPolicyNotActive):
			c.JSON(http.StatusConflict, gin.H{"detail": err.Error()})
			return
		case errors.Is(err, service.ErrInvalidAmount):
			c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
			return
		default:
			Fail(c, err) // 剩下的交给统一兜底
		}
	}
	c.JSON(http.StatusCreated, claim)

}

// List 处理 GET /api/v1/claims，只回自己的理赔记录。
// TODO 5（简单）：调 service、出错走 Fail、成功原样回。
func (h *ClaimHandler) List(c *gin.Context) {
	claims, err := h.svc.ListClaims(c.Request.Context(), currentUserID(c))
	if err != nil {
		Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, claims)
}

type reviewClaimRequest struct {
	Approved bool `json:"approved"`
}

// Review 处理 POST /api/v1/claims/:id/review。
// 请求：{approved: true/false}，响应：审核后的理赔单。
//
// TODO 6（核心）：把函数体补完。方向：
//  1. 单号从 URL 取（保单退保时写过），转数字失败回什么？
//  2. 绑 JSON 拿 approved。approved 没传时是 false，
//     也就是默认拒绝——这个默认合理吗？想想。
//  3. 错误翻译：ErrClaimNotFound -> ?，ErrClaimNotPending -> ?，
//     剩下的走 Fail。成功回 200 + 理赔单。
//     c.JSON 管写、return 管走，别再写两遍。
func (h *ClaimHandler) Review(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var req reviewClaimRequest
	err = c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	claim, err := h.svc.ReviewClaim(c.Request.Context(), id, req.Approved)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrClaimNotFound):
			c.JSON(http.StatusNotFound, gin.H{"detail": err.Error()})
			return
		case errors.Is(err, service.ErrClaimNotPending):
			c.JSON(http.StatusConflict, gin.H{"detail": err.Error()})
			return
		default:
			Fail(c, err)
			return
			// 剩下的交给统一兜底
		}
	}

	c.JSON(http.StatusOK, claim)

}

// RegisterRoutes 把理赔的三个接口挂上，整组先过 AuthMiddleware。
func (h *ClaimHandler) RegisterRoutes(rg *gin.RouterGroup, secret string) {
	g := rg.Group("", AuthMiddleware(secret))
	g.POST("/claims", h.Create)
	g.GET("/claims", h.List)
	g.POST("/claims/:id/review", h.Review)
}
