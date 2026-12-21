package service

import (
	"agent-service-go/internal/model"
	"context"
	"errors"
)

// 理赔状态：待审核是唯一能动的，两个终态都不能再变。
const (
	ClaimStatusPending  = "待审核"
	ClaimStatusApproved = "已通过"
	ClaimStatusRejected = "已拒绝"
)

var (
	ErrClaimNotFound   = errors.New("claim not found")
	ErrPolicyNotActive = errors.New("policy is not active")
	ErrInvalidAmount   = errors.New("amount must be positive")
	ErrClaimNotPending = errors.New("claim is not pending")
)

type ClaimRepository interface {
	Create(ctx context.Context, c *model.Claim) error
	ListByUser(ctx context.Context, userID int64) ([]model.Claim, error)
	FindByID(ctx context.Context, id int64) (*model.Claim, error)
	Update(ctx context.Context, c *model.Claim) error
}

// PolicyFinder 查保单用。保单模块的 repository 已经有这个方法，
// main.go 里把同一个 policyRepo 传进来就行。
type PolicyFinder interface {
	FindByIDAndUser(ctx context.Context, id, userID int64) (*model.Policy, error)
}

type ClaimService struct {
	claims   ClaimRepository
	policies PolicyFinder
	notifier ClaimReviewedNotifier
}

func NewClaimService(claims ClaimRepository, policies PolicyFinder) *ClaimService {
	return &ClaimService{claims: claims, policies: policies}
}

type CreateClaimInput struct {
	PolicyID int64
	Reason   string
	Amount   int
}

// CreateClaim 提交理赔。TODO 1（核心）：把函数体补完。方向：
//  1. 金额合法吗？不合法返回哪个错误？
//  2. 保单查得到吗、是本人的吗？查不到翻译成哪个错误
//     （保单模块里已经有现成的，想想为什么不新造一个）。
//  3. 保单状态必须是保障中。已退保的单还能理赔吗？
//     不能的话返回哪个错误。
//  4. 组装 Claim 入库：状态填哪个常量？UserID 从哪来？
//     想不出来再找小徐要下一档提示，别直接搜答案抄。
func (s *ClaimService) CreateClaim(ctx context.Context, userID int64, in CreateClaimInput) (*model.Claim, error) {
	if in.Amount <= 0 {
		return nil, ErrInvalidAmount
	}
	policy, err := s.policies.FindByIDAndUser(ctx, in.PolicyID, userID)
	if err != nil {
		return nil, ErrPolicyNotFound
	}
	if policy.Status != PolicyStatusActive {
		return nil, ErrPolicyNotActive
	}
	claim := model.Claim{
		PolicyID: policy.ID,
		UserID:   userID,
		Amount:   in.Amount,
		Status:   ClaimStatusPending,
		Reason:   in.Reason,
	}
	if err := s.claims.Create(ctx, &claim); err != nil {
		return nil, err
	}
	return &claim, nil

}

// ListClaims 查自己的理赔记录。TODO 2（简单）：一行。
func (s *ClaimService) ListClaims(ctx context.Context, userID int64) ([]model.Claim, error) {
	return s.claims.ListByUser(ctx, userID)
}

// ReviewClaim 审核理赔：待审核 -> 已通过 / 已拒绝。
// TODO 3（核心）：把函数体补完。方向：
//  1. 先把理赔单查出来，查不到翻译成哪个错误？
//  2. 状态判断：只有什么状态能审？已通过的再审一次、
//     已拒绝的再审一次，返回哪个错误（handler 翻成 409）。
//  3. approved 为 true / false 分别改成哪个状态？改完怎么落库？
//     这和退保是同一个模式：先判状态，再改，再 Update。
//     （真实项目审核是管理员干的，这里先不分角色，练状态机本身；
//     管理员权限以后加。）
func (s *ClaimService) ReviewClaim(ctx context.Context, claimID int64, approved bool) (*model.Claim, error) {
	claim, err := s.claims.FindByID(ctx, claimID)
	if err != nil {
		return nil, ErrClaimNotFound
	}
	if claim.Status != ClaimStatusPending {
		return nil, ErrClaimNotPending
	}
	if approved == true {
		claim.Status = ClaimStatusApproved
		if err := s.claims.Update(ctx, claim); err != nil {
			return nil, err
		}
		s.publishReviewed(ctx, claim)
		return claim, nil
	}
	claim.Status = ClaimStatusRejected
	if err := s.claims.Update(ctx, claim); err != nil {
		return nil, err
	}
	s.publishReviewed(ctx, claim)
	return claim, nil

}
