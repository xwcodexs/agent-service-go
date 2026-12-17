package service

import (
	"agent-service-go/internal/model"
	"agent-service-go/internal/premium"
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

// PolicyRepository / ProductFinder 是 PolicyService 对数据层的依赖，
// 只依赖接口（老套路，接口长在 service 包，实现在 repository 包）。
type PolicyRepository interface {
	Create(ctx context.Context, p *model.Policy) error
	FindByIdempotencyKey(ctx context.Context, userID int64, key string) (*model.Policy, error)
	ListByUser(ctx context.Context, userID int64) ([]model.Policy, error)
	FindByIDAndUser(ctx context.Context, id, userID int64) (*model.Policy, error)
	Update(ctx context.Context, p *model.Policy) error
	FindActiveExpiredBefore(ctx context.Context, date string) ([]model.Policy, error)
}

type ProductFinder interface {
	FindByID(ctx context.Context, id int64) (*model.Product, error)
}

var (
	// ErrProductNotFound 下单的产品不存在。
	ErrProductNotFound = errors.New("product not found")
	// ErrPolicyNotFound 保单不存在，或者不是这个用户的（对外不区分）。
	ErrPolicyNotFound = errors.New("policy not found")
	// ErrInvalidTransition 状态不允许这么跳，比如已退保的单再退一次。
	ErrInvalidTransition = errors.New("invalid status transition")
	// ErrMissingIdempotencyKey 创建保单没带幂等键。
	ErrMissingIdempotencyKey = errors.New("idempotency key is required")
)

// 保单状态。状态机就一条边：保障中 --退保--> 已退保。
const (
	PolicyStatusActive    = "保障中"
	PolicyStatusCancelled = "已退保"
	PolicyStatusExpired   = "已过期"
)

// CreatePolicyInput 是下单要的输入。注意里面没有价格、没有险种——
// 那两样服务端自己查、自己算，不收前端的。
type CreatePolicyInput struct {
	ProductID      int64
	Holder         string
	Age            int
	Years          int
	IdempotencyKey string
}

type PolicyService struct {
	policies PolicyRepository
	products ProductFinder
}

func NewPolicyService(policies PolicyRepository, products ProductFinder) *PolicyService {
	return &PolicyService{policies: policies, products: products}
}

// CreatePolicy 下单。这一章的两个新概念都在这里：幂等和状态机起点。
//
// TODO 1（核心）：把函数体补完。这次提示只给方向，判断你自己做：
//  1. 先想顺序：幂等键为空该不该直接拒？拒的话返回哪个错误？
//  2. 幂等检查放哪一步？同一个用户拿同一个 key 第二次进来，
//     应该发生什么——报错，还是把第一次建的那张单原样还回去？
//     返回值里有个 created bool，它是给 handler 区分 201 和 200 用的，
//     想清楚两种情况各填什么。查的时候「没找到」和「数据库真出错」
//     怎么分开？（登录模块 Register 里用过同一招。想想为什么这里
//     查到了反而是好事、不用往下走。）
//  3. 产品怎么拿？前端只给了 ProductID。查不到时，
//     repository 给你的是什么错误，你要翻译成哪个业务错误？
//  4. 价格谁算？上一章的 premium.Calculate 还记得吧——
//     这就是当时说「单独拎一层以后保单要用」兑现的地方。
//     险种从哪来（产品身上），年龄年限从哪来（输入里）。
//     Calculate 报错（年龄越界之类）怎么办，原样往上抛还是翻译？
//  5. 组装 Policy 入库：状态填哪个常量？start_date 是今天、
//     end_date 是今天加 Years 年，格式 "2006-01-02"。
//     holder 为空时先空着还是拦？想想前端会不会传空。
//     想不出来再找小徐要下一档提示，别直接搜答案抄。
func (s *PolicyService) CreatePolicy(ctx context.Context, userID int64, in CreatePolicyInput) (*model.Policy, bool, error) {
	if in.IdempotencyKey == "" {
		return nil, false, ErrMissingIdempotencyKey
	}
	key, err := s.policies.FindByIdempotencyKey(ctx, userID, in.IdempotencyKey)
	if key != nil {
		return key, false, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, err // 真出错才往上抛
	}
	Product, err := s.products.FindByID(ctx, in.ProductID)
	if err != nil {
		return nil, false, ErrProductNotFound
	}
	amount, err := premium.Calculate(Product.Category, in.Age, in.Years)
	if err != nil {
		return nil, false, err
	}
	policy := &model.Policy{
		UserID:         userID,
		ProductID:      Product.ID,
		Holder:         in.Holder,
		Age:            in.Age,
		Years:          in.Years,
		IdempotencyKey: in.IdempotencyKey,
		StartDate:      time.Now().Format("2006-01-02"),
		EndDate:        time.Now().AddDate(in.Years, 0, 0).Format("2006-01-02"),
		ProductName:    Product.Name,
		Category:       Product.Category,
		Premium:        amount,
		Status:         PolicyStatusActive,
	}
	if err = s.policies.Create(ctx, policy); err != nil {
		return nil, false, err
	}
	return policy, true, nil
}

// ListPolicies 查这个用户自己的保单列表。
//
// TODO 2（简单）：一行就能完。想清楚为什么这里不用再过滤一遍——
// 「只看自己的」已经在哪一层保证了？
func (s *PolicyService) ListPolicies(ctx context.Context, userID int64) ([]model.Policy, error) {
	return s.policies.ListByUser(ctx, userID)
}

// CancelPolicy 退保：状态机唯一的一条边，保障中 -> 已退保。
//
// TODO 3（核心）：把函数体补完。方向：
//  1. 先把单查出来。查的时候为什么要带上 userID 一起查？
//     只按单号查会有什么问题？查不到翻译成哪个错误？
//  2. 状态判断放哪：什么状态能退、什么状态不能？
//     不能退时返回哪个错误（handler 会把它翻成 409）。
//     想想已退保的单再点一次退保，业务上该不该当错误——
//     这和 TODO 1 的幂等是两种不同的处理，为什么？
//  3. 改完状态怎么落库？repository 里哪个方法能用。
func (s *PolicyService) CancelPolicy(ctx context.Context, userID, policyID int64) (*model.Policy, error) {
	user, err := s.policies.FindByIDAndUser(ctx, policyID, userID)
	if err != nil {
		return nil, ErrPolicyNotFound
	}
	if user.Status != PolicyStatusActive {
		return nil, ErrInvalidTransition
	}
	user.Status = PolicyStatusCancelled
	if err := s.policies.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil

}

// ExpirePolicies 把到期未退保的保单批量改成已过期，返回改了几张。
// TODO 1（核心）：把函数体补完。方向：
//  1. today 是 "2006-01-02" 格式的日期字符串。哪些单算过期？
//     状态是保障中、且 end_date 在 today 之前的。
//     查这批单用 repository 的哪个方法（脚手架已给好）？
//  2. 逐张改状态、落库。中间某张 Update 失败怎么办——
//     全部停下，还是跳过这张继续、最后把错误带回去？想想定时任务
//     的性质：明天还会再扫一遍，漏一张明天补得上。
//  3. 已退保的单 end_date 也可能在过去，为什么不能动它？
//     状态机里已退保是终态，过期这条边只从保障中出发。
func (s *PolicyService) ExpirePolicies(ctx context.Context, today string) (int, error) {
	policies, err := s.policies.FindActiveExpiredBefore(ctx, today)
	if err != nil {
		return 0, err
	}
	var errs []error
	for i := range policies {
		if policies[i].Status == PolicyStatusActive {
			if policies[i].EndDate < today {
				policies[i].Status = PolicyStatusExpired
				err := s.policies.Update(ctx, &policies[i])
				if err != nil {
					errs = append(errs, err)
					continue
				}
			}
		}

	}
	if len(errs) > 0 {
		return len(policies), errors.Join(errs...)
	}
	return len(policies), nil


}
