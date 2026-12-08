package cache

import (
	"context"
	"testing"

	"agent-service-go/internal/model"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

// 这个测试文件是给好的，不用你写：它用 miniredis 在内存里模拟一个真 Redis，
// 所以不用在本机装 Redis 就能跑通。验收标准：go test ./... 全绿。
// TODO 2 的两半没填完之前，这两个测试会红——红是正常的，填完再跑就绿了。
func newTestCache(t *testing.T) (*ProductCache, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("启动内存 Redis 失败：%v", err)
	}
	t.Cleanup(mr.Close)
	c := &ProductCache{rdb: redis.NewClient(&redis.Options{Addr: mr.Addr()})}
	// 先 Ping 一下把连接真正建立起来：go-redis 是懒连接，第一次命令才拨号；
	// 不提前确认，连接失败会被 Get 误当成“缓存未命中”，测试就测不准了。
	if err := c.rdb.Ping(context.Background()).Err(); err != nil {
		t.Fatalf("连不上内存 Redis：%v", err)
	}
	return c, mr
}

func TestGetCategoryMissThenHit(t *testing.T) {
	ctx := context.Background()
	c, _ := newTestCache(t)

	// 还没存过：必须是未命中。
	if _, ok := c.GetCategory(ctx, "医疗险"); ok {
		t.Fatalf("空缓存查到了命中，应该是未命中")
	}

	// 存进去再查：必须命中，且内容原样回来。
	want := []model.Product{
		{Name: "安心医疗险", Category: "医疗险", Status: "active"},
	}
	c.SetCategory(ctx, "医疗险", want)
	got, ok := c.GetCategory(ctx, "医疗险")
	if !ok {
		t.Fatalf("刚存进去的分类查不到，应该是命中")
	}
	if len(got) != 1 || got[0].Name != "安心医疗险" || got[0].Category != "医疗险" {
		t.Fatalf("取回来的产品不对：%+v", got)
	}

	// 不同分类互不干扰。
	if _, ok := c.GetCategory(ctx, "重疾险"); ok {
		t.Fatalf("重疾险没存过，应该是未命中")
	}
}

func TestSetCategoryExpires(t *testing.T) {
	ctx := context.Background()
	c, mr := newTestCache(t)

	c.SetCategory(ctx, "医疗险", []model.Product{{Name: "安心医疗险", Category: "医疗险"}})
	if _, ok := c.GetCategory(ctx, "医疗险"); !ok {
		t.Fatalf("刚存的查不到")
	}
	// 把内存 Redis 的时间快进 11 分钟，超过 10 分钟 TTL：必须过期。
	mr.FastForward(11 * 60 * 1000000000)
	if _, ok := c.GetCategory(ctx, "医疗险"); ok {
		t.Fatalf("过期 11 分钟后还命中，TTL 没生效")
	}
}
