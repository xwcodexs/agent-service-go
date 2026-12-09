package handler

import (
	"errors"
	"net/http"

	"agent-service-go/internal/service"

	"github.com/gin-gonic/gin"
)

// AuthHandler 是登录模块的接口层：收 JSON、调 service、按约定回 JSON。
type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// Register 处理 POST /api/v1/auth/register。
//
// TODO 4a（核心）：把函数体补完。
// 需要补的 import：errors（用 errors.Is 认 service 的 ErrUserExists）。
// 分步提示：
//  1. 先定义请求结构（写在函数上面，别放文件底）：
//     var req struct {
//     Username string `json:"username" binding:"required"`
//     Password string `json:"password" binding:"required"`
//     Nickname string `json:"nickname"`
//     }
//     —— binding:"required" 是 gin 的校验：username 或 password 没传，
//     c.ShouldBindJSON 直接报错，不用你手写 if req.Username == ""。
//  2. 绑 JSON：
//     if err := c.ShouldBindJSON(&req); err != nil {
//     c.JSON(http.StatusBadRequest, gin.H{"detail": "invalid request"})
//     return
//     }
//  3. 调 service：
//     user, err := h.svc.Register(c.Request.Context(), req.Username, req.Password, req.Nickname)
//     if errors.Is(err, service.ErrUserExists) {
//     c.JSON(http.StatusConflict, gin.H{"detail": "user already exists"})
//     return
//     }
//     if err != nil {
//     Fail(c, err)
//     return
//     }
//     —— 用户名已存在是 409（Conflict），不是 500：
//     这是调用方能理解、能处理的业务错误，不是服务端挂了。
//     用 errors.Is 认它（第 7 章 Fail 里就是这么认 ErrRecordNotFound 的）。
//  4. 成功回 201：
//     if user.Nickname == "" {
//     user.Nickname = user.Username
//     }
//     c.JSON(http.StatusCreated, gin.H{"id": user.ID, "username": user.Username, "nickname": user.Nickname})
//     —— 201 是“建好了”的专用状态码，注册成功不用 200；
//     PasswordHash 的 json tag 是 "-"，就算顺手把 user 整个返回也不会漏密码，
//     但这里还是只挑三个字段回，显式比隐式稳。

func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Nickname string `json:"nickname"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "invalid request"})
		return
	}
	user, err := h.svc.Register(c.Request.Context(), req.Username, req.Password, req.Nickname)
	if errors.Is(err, service.ErrUserExists) {
		c.JSON(http.StatusConflict, gin.H{"detail": "user already exists"})
		return
	}
	if err != nil {
		Fail(c, err)
		return
	}
	if user.Nickname == "" {
		user.Nickname = user.Username
	}
	c.JSON(http.StatusCreated, gin.H{"id": user.ID, "username": user.Username, "nickname": user.Nickname})

}

// Login 处理 POST /api/v1/auth/login。
// 前端要的就是这个形状：请求 {username, password}，响应 {token, nickname}，
// 拿到 token 存 localStorage，之后每次请求自动带 Authorization: Bearer <token>。
//
// TODO 4b（核心）：把函数体补完。
// 需要补的 import：errors（和 4a 同一个，填完 4a 就已经加进来了）。
// 分步提示：
//  1. 绑 JSON：结构和 Register 一样，只是 Nickname 不用要：
//     var req struct {
//     Username string `json:"username" binding:"required"`
//     Password string `json:"password" binding:"required"`
//     }
//     绑失败同样回 400 {"detail": "invalid request"}。
//  2. 调 service：
//     token, user, err := h.svc.Login(c.Request.Context(), req.Username, req.Password)
//     if errors.Is(err, service.ErrInvalidCredentials) {
//     c.JSON(http.StatusUnauthorized, gin.H{"detail": "invalid username or password"})
//     return
//     }
//     if err != nil {
//     Fail(c, err)
//     return
//     }
//     —— 登录失败是 401（Unauthorized），不是 400：
//     请求格式没问题，是身份不对。状态码本身就是一种回答，
//     前端靠它区分“你填错了”和“服务端挂了”。
//  3. 成功回 200：
//     nickname := user.Nickname
//     if nickname == "" {
//     nickname = user.Username
//     }
//     c.JSON(http.StatusOK, gin.H{"token": token, "nickname": nickname})

func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "invalid request"})
		return
	}
	token, user, err := h.svc.Login(c.Request.Context(), req.Username, req.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "invalid username or password"})
		return
	}
	if err != nil {
		Fail(c, err)
		return
	}
	nickname := user.Nickname
	if nickname == "" {
		nickname = user.Username
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "nickname": nickname})

}

// Me 处理 GET /api/v1/me：返回当前登录的是谁。
// 只有带了有效 token 的请求才能到这里（middleware 在 TODO 5 里拦），
// middleware 已经把 user_id 和 username 放进 gin 的 context 了，
// 所以这里不用再查库，直接从 context 里取出来返回。
//
// TODO 4c（核心）：把函数体补完。
// 分步提示：
//  1. 取值：
//     userID, _ := c.Get("user_id")
//     username, _ := c.Get("username")
//     —— c.Get 返回 (any, bool)，这里直接取；
//     middleware 保证了这两个值一定在（没值说明 middleware 有 bug，
//     那是 TODO 5 的问题，不是这里的）。
//  2. 返回：
//     c.JSON(http.StatusOK, gin.H{"id": userID, "username": username})
func (h *AuthHandler) Me(c *gin.Context) {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	c.JSON(http.StatusOK, gin.H{"id": userID, "username": username})

}

// RegisterRoutes 把登录模块的三个接口挂到路由上。
// 注意：/me 的 middleware 不在这里挂，在 main.go 里挂——
// 因为 middleware 要吃 config 里的 secret，而 handler 手里没有 config，
// 路由的“组装”活统一归 main.go 管（第 7 章的 RegisterRoutes 也是一样的分工）。
func (h *AuthHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/auth/register", h.Register)
	rg.POST("/auth/login", h.Login)
}
