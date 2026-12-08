package service

import (
	"context"
	"testing"

	"agent-service-go/internal/cache"
	"agent-service-go/internal/model"

	"github.com/alicebob/miniredis/v2"
)

// countingRepo 是个假 repository：不连真数据库，只数 service 调了它几次。
// 这样就能证明缓存真的生效了——第二次同分类查询如果还调库，计数就会涨。
type countingRepo struct {
	calls int
	rows  map[string][]model.Product
}

func (f *countingRepo) FindByCategory(category string) ([]model.Product, error) {
	return f.FindByCategoryContext(context.Background(), category)
}

func (f *countingRepo) FindByCategoryContext(ctx context.Context, category string) ([]model.Product, error) {
	f.calls++
	if p, ok := f.rows[category]; ok {
		return p, nil
	}
	return []model.Product{}, nil
}

func newTestService(t *testing.T, repo *countingRepo) (*ProductService, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("启动内存 Redis 失败：%v", err)
	}
	t.Cleanup(mr.Close)
	c := cache.NewProductCache(mr.Addr())
	// 先确认连通（同 cache 测试里的原因：懒连接失败会被误当成“未命中”）。
	if err := c.Ping(context.Background()); err != nil {
		t.Fatalf("连不上内存 Redis：%v", err)
	}
	return NewProductServiceWithCache(repo, c), mr
}

// 第二次查同一分类，库只应被问一次——第二次走缓存。
func TestListProductsCachedHitsCache(t *testing.T) {
	ctx := context.Background()
	repo := &countingRepo{rows: map[string][]model.Product{
		"医疗险": {{Name: "安心医疗险", Category: "医疗险", Status: "active"}},
	}}
	svc, _ := newTestService(t, repo)

	if _, err := svc.ListProductsCached(ctx, "医疗险"); err != nil {
		t.Fatalf("第一次查询失败：%v", err)
	}
	if repo.calls != 1 {
		t.Fatalf("第一次查询应查库 1 次，实际 %d 次", repo.calls)
	}
	products, err := svc.ListProductsCached(ctx, "医疗险")
	if err != nil {
		t.Fatalf("第二次查询失败：%v", err)
	}
	if repo.calls != 1 {
		t.Fatalf("第二次同分类查询还去查库了（共 %d 次），缓存没命中", repo.calls)
	}
	if len(products) != 1 || products[0].Name != "安心医疗险" {
		t.Fatalf("缓存返回的产品不对：%+v", products)
	}

	// 换个分类：缓存里没有，必须再查一次库。
	if _, err := svc.ListProductsCached(ctx, "重疾险"); err != nil {
		t.Fatalf("换分类查询失败：%v", err)
	}
	if repo.calls != 2 {
		t.Fatalf("换分类后查库次数应为 2，实际 %d", repo.calls)
	}
}

// 没配 Redis（cache 是 nil）时，行为和以前一模一样：每次都查库，不能 panic。
func TestListProductsCachedWithoutCache(t *testing.T) {
	ctx := context.Background()
	repo := &countingRepo{rows: map[string][]model.Product{
		"医疗险": {{Name: "安心医疗险", Category: "医疗险", Status: "active"}},
	}}
	svc := NewProductService(repo) // 老构造器：cache 字段是 nil

	for i := 0; i < 2; i++ {
		if _, err := svc.ListProductsCached(ctx, "医疗险"); err != nil {
			t.Fatalf("第 %d 次查询失败：%v", i+1, err)
		}
	}
	if repo.calls != 2 {
		t.Fatalf("无缓存时两次查询应查库 2 次，实际 %d 次", repo.calls)
	}
}
