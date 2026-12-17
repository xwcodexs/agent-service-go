package cache

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

func TestDistributedLock(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()
	ctx := context.Background()
	a := NewDistributedLock(mr.Addr(), "lock:test")
	b := NewDistributedLock(mr.Addr(), "lock:test")

	ok, err := a.TryLock(ctx, time.Minute)
	if err != nil || !ok {
		t.Fatalf("a 应该抢到锁 ok=%v err=%v", ok, err)
	}
	ok, err = b.TryLock(ctx, time.Minute)
	if err != nil || ok {
		t.Fatalf("b 不应该抢到锁 ok=%v err=%v", ok, err)
	}
	// b 解锁不能删掉 a 的锁
	b.Unlock(ctx)
	ok, _ = b.TryLock(ctx, time.Minute)
	if ok {
		t.Fatal("b 误删了 a 的锁")
	}
	a.Unlock(ctx)
	ok, err = b.TryLock(ctx, time.Minute)
	if err != nil || !ok {
		t.Fatalf("a 解锁后 b 应该抢到 ok=%v err=%v", ok, err)
	}
}

func TestLoginLimiter(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()
	ctx := context.Background()
	lim := NewLoginLimiter(mr.Addr())

	blocked, _ := lim.IsBlocked(ctx, "xu", 3)
	if blocked {
		t.Fatal("没失败过不该被拦")
	}
	for i := 1; i <= 3; i++ {
		n, err := lim.RecordFailure(ctx, "xu")
		if err != nil || n != int64(i) {
			t.Fatalf("第 %d 次失败计数应为 %d，得到 %d err=%v", i, i, n, err)
		}
	}
	blocked, _ = lim.IsBlocked(ctx, "xu", 3)
	if !blocked {
		t.Fatal("失败 3 次应被拦")
	}
	blocked, _ = lim.IsBlocked(ctx, "other", 3)
	if blocked {
		t.Fatal("别人不该被拦")
	}
}
