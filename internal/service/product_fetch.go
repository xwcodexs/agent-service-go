package service

import (
	"agent-service-go/internal/model"
	"agent-service-go/internal/repository"
	"context"
	"sync"
)

// FetchByCategoriesSerial 串行版：已写好，作为对照组。
// 一个分类一个分类地查，4 个分类 × 每次 200ms ≈ 800ms。
func FetchByCategoriesSerial(ctx context.Context, repo *repository.ProductRepository, categories []string) (map[string][]model.Product, error) {
	result := make(map[string][]model.Product, len(categories))
	for _, cat := range categories {
		products, err := repo.FindByCategoryContext(ctx, cat)
		if err != nil {
			return nil, err
		}
		result[cat] = products
	}
	return result, nil
}

// FetchByCategories 并发版：同时查多个分类，再汇总成一个 map。
// 对照讲义 8.5（讲义里用 errgroup，这里用标准库手写同一套机制，
// 学完再看 errgroup 就知道它只是把下面这套包了一层）。
//
// TODO 练习 1（核心）：为每个分类起一个 goroutine 去查，查到的结果写进 result。
// 提示：
//   - var mu sync.Mutex：普通 map 并发写会 panic，写 result[cat] 前后要加锁
//   - var wg sync.WaitGroup：循环里先 wg.Add(1)，再 go func(cat string) { ... }(cat)
//     注意把 cat 当参数传进 goroutine，别让所有 goroutine 共用同一个循环变量
//   - goroutine 里：调 repo.FindByCategoryContext(ctx, cat)；出错就往 errCh 发一个 err；
//     成功就加锁、写 result[cat]、解锁；最后 wg.Done()（用 defer 最稳）
//   - errCh := make(chan error, len(categories))：带缓冲，一个分类一个位置，发送不阻塞
//
// TODO 练习 2（核心）：等全部查完，收错误。
// 提示：
//   - wg.Wait() 之后 close(errCh)，再 for range errCh 取第一个非 nil 的错误返回；
//     没有错误就 return result, nil
//   - 注意：先 Wait 再 close，顺序不能反——还有 goroutine 没发完就关 channel 会 panic
func FetchByCategories(ctx context.Context, repo *repository.ProductRepository, categories []string) (map[string][]model.Product, error) {
	result := make(map[string][]model.Product, len(categories))
	var mu sync.Mutex
	var wg sync.WaitGroup
	errCh := make(chan error, len(categories))
	for _, cat := range categories {
		wg.Add(1)
		go func(cat string) {
			defer wg.Done()
			products, err := repo.FindByCategoryContext(ctx, cat)
			if err != nil {
				errCh <- err
				return
			}
			mu.Lock()
			result[cat] = products
			mu.Unlock()
		}(cat)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		return nil, err
	}
	return result, nil

}
