package service

import (
	"context"
	"errors"
	"testing"

	"agent-service-go/internal/model"

	"gorm.io/gorm"
)

type fakeClaimRepo struct {
	claims []model.Claim
	nextID int64
}

func (f *fakeClaimRepo) Create(_ context.Context, c *model.Claim) error {
	f.nextID++
	c.ID = f.nextID
	f.claims = append(f.claims, *c)
	return nil
}

func (f *fakeClaimRepo) ListByUser(_ context.Context, userID int64) ([]model.Claim, error) {
	out := []model.Claim{}
	for _, c := range f.claims {
		if c.UserID == userID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (f *fakeClaimRepo) FindByID(_ context.Context, id int64) (*model.Claim, error) {
	for i := range f.claims {
		if f.claims[i].ID == id {
			return &f.claims[i], nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (f *fakeClaimRepo) Update(_ context.Context, c *model.Claim) error {
	for i := range f.claims {
		if f.claims[i].ID == c.ID {
			f.claims[i] = *c
			return nil
		}
	}
	return gorm.ErrRecordNotFound
}

type fakePolicyFinder struct {
	policies map[int64]*model.Policy
}

func (f fakePolicyFinder) FindByIDAndUser(_ context.Context, id, userID int64) (*model.Policy, error) {
	p, ok := f.policies[id]
	if !ok || p.UserID != userID {
		return nil, gorm.ErrRecordNotFound
	}
	return p, nil
}

func newClaimSvc() *ClaimService {
	return NewClaimService(&fakeClaimRepo{}, fakePolicyFinder{policies: map[int64]*model.Policy{
		1: {ID: 1, UserID: 7, Status: PolicyStatusActive},
		2: {ID: 2, UserID: 7, Status: PolicyStatusCancelled},
		3: {ID: 3, UserID: 8, Status: PolicyStatusActive},
	}})
}

func TestCreateClaim(t *testing.T) {
	svc := newClaimSvc()
	c, err := svc.CreateClaim(context.Background(), 7, CreateClaimInput{PolicyID: 1, Reason: "住院", Amount: 5000})
	if err != nil {
		t.Fatalf("CreateClaim err = %v", err)
	}
	if c.Status != ClaimStatusPending || c.UserID != 7 {
		t.Fatalf("claim = %+v, want 待审核 and user 7", c)
	}
}

func TestCreateClaimInvalidAmount(t *testing.T) {
	svc := newClaimSvc()
	_, err := svc.CreateClaim(context.Background(), 7, CreateClaimInput{PolicyID: 1, Reason: "住院", Amount: 0})
	if !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("err = %v, want ErrInvalidAmount", err)
	}
}

func TestCreateClaimCancelledPolicy(t *testing.T) {
	svc := newClaimSvc()
	_, err := svc.CreateClaim(context.Background(), 7, CreateClaimInput{PolicyID: 2, Reason: "住院", Amount: 5000})
	if !errors.Is(err, ErrPolicyNotActive) {
		t.Fatalf("err = %v, want ErrPolicyNotActive", err)
	}
}

func TestCreateClaimOthersPolicy(t *testing.T) {
	svc := newClaimSvc()
	_, err := svc.CreateClaim(context.Background(), 7, CreateClaimInput{PolicyID: 3, Reason: "住院", Amount: 5000})
	if !errors.Is(err, ErrPolicyNotFound) {
		t.Fatalf("err = %v, want ErrPolicyNotFound", err)
	}
}

func TestReviewClaimApprove(t *testing.T) {
	svc := newClaimSvc()
	c, _ := svc.CreateClaim(context.Background(), 7, CreateClaimInput{PolicyID: 1, Reason: "住院", Amount: 5000})
	got, err := svc.ReviewClaim(context.Background(), c.ID, true)
	if err != nil {
		t.Fatalf("ReviewClaim err = %v", err)
	}
	if got.Status != ClaimStatusApproved {
		t.Fatalf("status = %s, want 已通过", got.Status)
	}
}

func TestReviewClaimReject(t *testing.T) {
	svc := newClaimSvc()
	c, _ := svc.CreateClaim(context.Background(), 7, CreateClaimInput{PolicyID: 1, Reason: "住院", Amount: 5000})
	got, err := svc.ReviewClaim(context.Background(), c.ID, false)
	if err != nil {
		t.Fatalf("ReviewClaim err = %v", err)
	}
	if got.Status != ClaimStatusRejected {
		t.Fatalf("status = %s, want 已拒绝", got.Status)
	}
}

func TestReviewClaimTwice(t *testing.T) {
	svc := newClaimSvc()
	c, _ := svc.CreateClaim(context.Background(), 7, CreateClaimInput{PolicyID: 1, Reason: "住院", Amount: 5000})
	if _, err := svc.ReviewClaim(context.Background(), c.ID, true); err != nil {
		t.Fatalf("first review err = %v", err)
	}
	_, err := svc.ReviewClaim(context.Background(), c.ID, false)
	if !errors.Is(err, ErrClaimNotPending) {
		t.Fatalf("second review err = %v, want ErrClaimNotPending", err)
	}
}

func TestReviewClaimNotFound(t *testing.T) {
	svc := newClaimSvc()
	_, err := svc.ReviewClaim(context.Background(), 999, true)
	if !errors.Is(err, ErrClaimNotFound) {
		t.Fatalf("err = %v, want ErrClaimNotFound", err)
	}
}
