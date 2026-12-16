package service

import (
	"context"
	"errors"
	"testing"

	"agent-service-go/internal/model"

	"gorm.io/gorm"
)

// 验收测试（脚手架已给好，不用你改）：用内存假仓库测 service 的规矩，
// 不连真数据库。跑法：go test ./internal/service/ -run Policy -v
// 6 个 TODO 全填对，这里应该全绿；然后还要真起服务 curl 一遍（见 README）。

type fakePolicyRepo struct {
	policies []*model.Policy
	nextID   int64
}

func (f *fakePolicyRepo) Create(_ context.Context, p *model.Policy) error {
	f.nextID++
	p.ID = f.nextID
	f.policies = append(f.policies, p)
	return nil
}

func (f *fakePolicyRepo) FindByIdempotencyKey(_ context.Context, userID int64, key string) (*model.Policy, error) {
	for _, p := range f.policies {
		if p.UserID == userID && p.IdempotencyKey == key {
			return p, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (f *fakePolicyRepo) ListByUser(_ context.Context, userID int64) ([]model.Policy, error) {
	out := []model.Policy{}
	for _, p := range f.policies {
		if p.UserID == userID {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (f *fakePolicyRepo) FindByIDAndUser(_ context.Context, id, userID int64) (*model.Policy, error) {
	for _, p := range f.policies {
		if p.ID == id && p.UserID == userID {
			return p, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (f *fakePolicyRepo) Update(_ context.Context, p *model.Policy) error { return nil }

func (f *fakePolicyRepo) FindActiveExpiredBefore(_ context.Context, date string) ([]model.Policy, error) {
	out := []model.Policy{}
	for _, p := range f.policies {
		if p.Status == PolicyStatusActive && p.EndDate < date {
			out = append(out, *p)
		}
	}
	return out, nil
}

type fakeProductFinder struct{}

func (fakeProductFinder) FindByID(_ context.Context, id int64) (*model.Product, error) {
	if id == 1 {
		return &model.Product{ID: 1, Name: "安康重疾险", Category: "重疾险", Status: "active"}, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func newPolicyServiceForTest() (*PolicyService, *fakePolicyRepo) {
	repo := &fakePolicyRepo{}
	return NewPolicyService(repo, fakeProductFinder{}), repo
}

func validInput() CreatePolicyInput {
	return CreatePolicyInput{ProductID: 1, Holder: "徐旺", Age: 28, Years: 20, IdempotencyKey: "key-1"}
}

func TestCreatePolicyCalculatesPremium(t *testing.T) {
	svc, _ := newPolicyServiceForTest()
	p, created, err := svc.CreatePolicy(context.Background(), 7, validInput())
	if err != nil {
		t.Fatalf("CreatePolicy err = %v", err)
	}
	if !created {
		t.Fatal("第一次创建 created 应为 true")
	}
	// 重疾险 28 岁 20 年，和保费模块同一个数：600
	if p.Premium != 600 {
		t.Fatalf("Premium = %d, want 600", p.Premium)
	}
	if p.Status != PolicyStatusActive {
		t.Fatalf("Status = %q, want %q", p.Status, PolicyStatusActive)
	}
	if p.ProductName != "安康重疾险" || p.UserID != 7 {
		t.Fatalf("ProductName/UserID 不对: %+v", p)
	}
	if len(p.StartDate) != 10 || len(p.EndDate) != 10 || p.EndDate <= p.StartDate {
		t.Fatalf("保障期间不对: %s 至 %s", p.StartDate, p.EndDate)
	}
}

func TestCreatePolicyIdempotent(t *testing.T) {
	svc, repo := newPolicyServiceForTest()
	first, _, err := svc.CreatePolicy(context.Background(), 7, validInput())
	if err != nil {
		t.Fatal(err)
	}
	second, created, err := svc.CreatePolicy(context.Background(), 7, validInput())
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("同幂等键第二次 created 应为 false")
	}
	if second.ID != first.ID {
		t.Fatalf("同幂等键应返回同一张单: %d vs %d", second.ID, first.ID)
	}
	if len(repo.policies) != 1 {
		t.Fatalf("库里应只有 1 张单，实际 %d", len(repo.policies))
	}
}

func TestCreatePolicyDifferentKeyCreatesNew(t *testing.T) {
	svc, repo := newPolicyServiceForTest()
	if _, _, err := svc.CreatePolicy(context.Background(), 7, validInput()); err != nil {
		t.Fatal(err)
	}
	in := validInput()
	in.IdempotencyKey = "key-2"
	if _, created, err := svc.CreatePolicy(context.Background(), 7, in); err != nil || !created {
		t.Fatalf("换个幂等键应新建: created=%v err=%v", created, err)
	}
	if len(repo.policies) != 2 {
		t.Fatalf("库里应有 2 张单，实际 %d", len(repo.policies))
	}
}

func TestCreatePolicyMissingKey(t *testing.T) {
	svc, _ := newPolicyServiceForTest()
	in := validInput()
	in.IdempotencyKey = ""
	if _, _, err := svc.CreatePolicy(context.Background(), 7, in); !errors.Is(err, ErrMissingIdempotencyKey) {
		t.Fatalf("err = %v, want ErrMissingIdempotencyKey", err)
	}
}

func TestCreatePolicyProductNotFound(t *testing.T) {
	svc, _ := newPolicyServiceForTest()
	in := validInput()
	in.ProductID = 999
	if _, _, err := svc.CreatePolicy(context.Background(), 7, in); !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("err = %v, want ErrProductNotFound", err)
	}
}

func TestCreatePolicyInvalidAge(t *testing.T) {
	svc, repo := newPolicyServiceForTest()
	in := validInput()
	in.Age = 200
	if _, _, err := svc.CreatePolicy(context.Background(), 7, in); err == nil {
		t.Fatal("年龄 200 应报错")
	}
	if len(repo.policies) != 0 {
		t.Fatal("算价失败不该建单")
	}
}

func TestListPoliciesOnlyOwn(t *testing.T) {
	svc, _ := newPolicyServiceForTest()
	if _, _, err := svc.CreatePolicy(context.Background(), 7, validInput()); err != nil {
		t.Fatal(err)
	}
	in := validInput()
	in.IdempotencyKey = "key-other"
	if _, _, err := svc.CreatePolicy(context.Background(), 8, in); err != nil {
		t.Fatal(err)
	}
	list, err := svc.ListPolicies(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].UserID != 7 {
		t.Fatalf("只应看到自己的 1 张单: %+v", list)
	}
}

func TestCancelPolicy(t *testing.T) {
	svc, _ := newPolicyServiceForTest()
	p, _, err := svc.CreatePolicy(context.Background(), 7, validInput())
	if err != nil {
		t.Fatal(err)
	}
	cancelled, err := svc.CancelPolicy(context.Background(), 7, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.Status != PolicyStatusCancelled {
		t.Fatalf("Status = %q, want %q", cancelled.Status, PolicyStatusCancelled)
	}
	// 已退保再退一次：状态机不允许
	if _, err := svc.CancelPolicy(context.Background(), 7, p.ID); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("重复退保 err = %v, want ErrInvalidTransition", err)
	}
}

func TestCancelOthersPolicy(t *testing.T) {
	svc, _ := newPolicyServiceForTest()
	p, _, err := svc.CreatePolicy(context.Background(), 7, validInput())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CancelPolicy(context.Background(), 8, p.ID); !errors.Is(err, ErrPolicyNotFound) {
		t.Fatalf("退别人的单 err = %v, want ErrPolicyNotFound", err)
	}
}

func TestExpirePolicies(t *testing.T) {
	svc, repo := newPolicyServiceForTest()
	repo.policies = []*model.Policy{
		{ID: 1, Status: PolicyStatusActive, EndDate: "2026-12-01"},    // 到期，应过期
		{ID: 2, Status: PolicyStatusActive, EndDate: "2027-12-01"},    // 没到期，不动
		{ID: 3, Status: PolicyStatusCancelled, EndDate: "2026-12-01"}, // 已退保终态，不动
	}
	n, err := svc.ExpirePolicies(context.Background(), "2026-12-16")
	if err != nil {
		t.Fatalf("ExpirePolicies err = %v", err)
	}
	if n != 1 {
		t.Fatalf("expired = %d, want 1", n)
	}
}
