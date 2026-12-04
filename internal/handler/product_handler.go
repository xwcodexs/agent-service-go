package handler

import (
	"agent-service-go/internal/service"
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	svc *service.ProductService
}

func NewProductHandler(svc *service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// ListProducts 处理 GET /api/v1/products（第 9 章版）：
// 给这次请求派生一个 2 秒超时的 context，一路传到 repository，
// 查询超过 2 秒就被掐断返回错误，不再傻等数据库。
//
// TODO 2（核心·上半）：派生超时 ctx，并改调带 context 的 service 方法。
// 分步提示：
//  1. ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
//     —— 父 ctx 用 c.Request.Context()，不要用 context.Background()：
//     客户端中途断开时，请求自带的 ctx 会自动取消，你的超时 ctx 跟着一起取消；
//     用 Background() 当父就丢了这条信号。
//  2. defer cancel()
//     —— 派生必配 cancel，写在派生的下一行，别漏。
//  3. 把下面占位那行调用换成：
//     products, err := h.svc.ListProductsWithContext(ctx, c.Query("category"))
//  4. 出错分支和成功分支不用动（Fail 和 c.JSON 已经写好）。
//     需要补的 import：context、time（补完占位后如果先写派生行再补 import，编辑器会短暂标红，补上就好）。
func (h *ProductHandler) ListProducts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	products, err := h.svc.ListProductsWithContext(ctx, c.Query("category"))

	if err != nil {
		Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, products)
}

func (h *ProductHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/products", h.ListProducts)
}
