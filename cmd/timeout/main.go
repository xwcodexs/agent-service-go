// 超时演示（第 9 章 TODO 1）：每次查询故意耗时 2 秒，但只给整个并发查询 1 秒。
// 如果 context 超时真的沿调用链传到了 repository，程序会在约 1 秒时拿到
// context deadline exceeded 错误返回，而不是傻等 2 秒查完。
//
// 跑法（在项目根目录）：go run ./cmd/timeout
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"agent-service-go/internal/model"
	"agent-service-go/internal/repository"
	"agent-service-go/internal/service"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func main() {
	// 用一个临时库文件，演示完就删，不动项目里的 insurance.db（和 cmd/concurrent 一样）。
	tmp, err := os.CreateTemp("", "insurance-demo-*.db")
	if err != nil {
		log.Fatal(err)
	}
	tmp.Close()
	defer os.Remove(tmp.Name())

	db, err := gorm.Open(sqlite.Open(tmp.Name()), &gorm.Config{})
	if err != nil {
		log.Fatal("打开数据库失败:", err)
	}
	if err := db.AutoMigrate(&model.Product{}); err != nil {
		log.Fatal("建表失败:", err)
	}
	min1, max1 := 199.0, 999.0
	db.Create(&[]model.Product{
		{Name: "安康重疾险", ClauseName: "安康重大疾病保险条款", Category: "重疾险",
			Insurer: "示例保险公司", MinPremium: &min1, MaxPremium: &max1,
			Highlights: model.StringList{"120 种重大疾病", "等待期 90 天"}, Status: "active"},
		{Name: "安心医疗险", ClauseName: "安心医疗保险条款", Category: "医疗险",
			Insurer:    "示例保险公司",
			Highlights: model.StringList{"住院医疗保障"}, Status: "active"},
	})

	repo := repository.NewProductRepository(db)
	// 每次查询模拟 2 秒耗时：并发查 4 个分类，不超时的话总耗时约 2 秒。
	repo.Delay = 2 * time.Second

	categories := []string{"重疾险", "医疗险", "意外险", "寿险"}

	// TODO 1（核心）：给这次并发查询派生一个 1 秒超时的 context，再往下传。
	// 分步提示：
	//   1. 把下面的占位行换成派生超时的写法：
	//      ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	//      —— context.Background() 是根（没有父），WithTimeout 在它身上派生出
	//         一个"1 秒后自动取消"的子 context。
	//   2. 紧接着写 defer cancel()
	//      —— 派生必配 cancel：main 结束时调它释放资源；漏了是内存泄漏，
	//         go vet 还会给你报 "the cancel function is not used" 类的警告。
	//   3. 下面的 FetchByCategories 调用已经写好、传的就是这个 ctx，不用改——
	//      你派生的 ctx 一到 1 秒，4 个 goroutine 会在 repository 的 select 里
	//      同时收到 ctx.Done() 信号，各自返回 ctx.Err()，错误汇总回来。
	// TODO: 在这里补完（补完后删掉下面一行占位）
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	//ctx := context.Background()

	start := time.Now()
	result, err := service.FetchByCategories(ctx, repo, categories)
	elapsed := time.Since(start).Round(time.Millisecond)
	if err != nil {
		fmt.Printf("查询失败（耗时 %v）：%v\n", elapsed, err)
		return
	}
	fmt.Printf("查询成功（耗时 %v），总计 %d 条\n", elapsed, countAll(result))
	printCounts(result)
}

func countAll(m map[string][]model.Product) int {
	n := 0
	for _, ps := range m {
		n += len(ps)
	}
	return n
}

func printCounts(m map[string][]model.Product) {
	for _, cat := range []string{"重疾险", "医疗险", "意外险", "寿险"} {
		fmt.Printf("  %s：%d 条\n", cat, len(m[cat]))
	}
}
