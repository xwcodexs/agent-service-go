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

// ListProducts 处理 GET /api/v1/products（第 10 章版）：
// 第 9 章的 2 秒超时链原样保留（派生 ctx、defer cancel 都还在），
// 只把调用换成了带缓存的版本：service 内部先查 Redis，
// 命中直接返回，未命中才查库——handler 这层一个字都不用改逻辑。
func (h *ProductHandler) ListProducts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	products, err := h.svc.ListProductsCached(ctx, c.Query("category"))

	if err != nil {
		Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, products)
}

func (h *ProductHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/products", h.ListProducts)
}
