// 并发演示：同一组分类，先串行查一遍、再并发查一遍，对比总耗时。
//
// 跑法（在项目根目录）：go run ./cmd/concurrent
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
	// 用一个临时库文件，演示完就删，不动项目里的 insurance.db。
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
			Insurer: "示例保险公司",
			Highlights: model.StringList{"住院医疗保障"}, Status: "active"},
	})

	repo := repository.NewProductRepository(db)
	// 每次查询模拟 200ms 耗时：串行 4 个分类 ≈ 800ms，并发 ≈ 200ms。
	repo.Delay = 200 * time.Millisecond

	categories := []string{"重疾险", "医疗险", "意外险", "寿险"}
	ctx := context.Background()

	start := time.Now()
	serial, err := service.FetchByCategoriesSerial(ctx, repo, categories)
	if err != nil {
		log.Fatal("串行查询失败:", err)
	}
	fmt.Printf("串行：%v，总计 %d 条\n", time.Since(start).Round(time.Millisecond), countAll(serial))
	printCounts(serial)

	start = time.Now()
	concurrent, err := service.FetchByCategories(ctx, repo, categories)
	if err != nil {
		log.Fatal("并发查询失败:", err)
	}
	fmt.Printf("并发：%v，总计 %d 条\n", time.Since(start).Round(time.Millisecond), countAll(concurrent))
	printCounts(concurrent)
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
