package cache

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/redis/go-redis/v9"
)

// DistributedLock 是 Redis 分布式锁：多个进程抢同一把锁，
// 靠 SET NX（key 不存在才设置成功）保证只有一个抢到。
// value 是随机唯一值，解锁时验明是自己的锁才删，防误删别人的锁。
type DistributedLock struct {
	rdb   *redis.Client
	key   string
	value string
}

func NewDistributedLock(addr, key string) *DistributedLock {
	b := make([]byte, 16)
	rand.Read(b)
	return &DistributedLock{
		rdb:   redis.NewClient(&redis.Options{Addr: addr}),
		key:   key,
		value: hex.EncodeToString(b),
	}
}

// TODO 1（核心）：TryLock 抢锁。方向：
//  1. 用 SetNX：c.rdb.SetNX(ctx, key, value, 过期时间)
//     NX = 不存在才设，PX = 带过期防死锁，go-redis 把两个合成一个调用。
//  2. 返回 (bool, error)：抢到 true，没抢到 false，Redis 故障 error。
//     想想为什么过期时间不能太短也不能太长。
func (l *DistributedLock) TryLock(ctx context.Context, ttl time.Duration) (bool, error) {
	nx := l.rdb.SetNX(ctx, l.key, l.value, ttl)
	return nx.Val(), nx.Err()

}

var unlockScript = redis.NewScript(`
if redis.call("get", KEYS[1]) == ARGV[1] then
	return redis.call("del", KEYS[1])
else
	return 0
end`)

// Unlock 解锁：Lua 脚本验 value 再删，两步原子完成。
// 为什么不能先 GET 比对再 DEL 两条命令？中间锁可能过期被别人拿到，
// 你删的就是别人的锁了。脚手架给好，理解即可。
func (l *DistributedLock) Unlock(ctx context.Context) error {
	return unlockScript.Run(ctx, l.rdb, []string{l.key}, l.value).Err()
}
