// Package premium 是保费试算的纯计算层：不碰数据库、不碰 HTTP，
// 只负责一件事——给定险种、年龄、保障年限，算出一年要交多少钱。
//
// 为什么单独拎一层：这段逻辑以后保单模块也要用（下单时要先算价再入库），
// 放在 handler 里就没法复用；抽出来之后 handler 只负责收发 JSON，
// 计算只在这里测一遍就够了（见 calculator_test.go）。
//
// 公式和前端演示版完全一致（src/api/index.js 里的 calcPremium 演示公式）：
// 保单页做完之前，前端先用这套数顶着；后端做完，数字不变，角标消失。
package premium

import (
	"errors"
	"math"
)

// baseRates 是每个险种的基础费率（单位：元/年，保障 10 年、30 岁及以下时的基准）。
var baseRates = map[string]float64{
	"重疾险": 300,
	"医疗险": 200,
	"意外险": 100,
	"寿险":  5000,
}

var (
	// ErrUnknownCategory 险种不在表里：前端只会发这四个，拼错了就该 400。
	ErrUnknownCategory = errors.New("unknown category")
	// ErrInvalidAge 年龄超出 0–100：前端输入框已经限了 min 0 max 100，
	// 服务端再拦一道，别信任何从客户端传来的数。
	ErrInvalidAge = errors.New("age must be between 0 and 100")
	// ErrInvalidYears 保障年限超出 1–50：同理，前端限了 min 1 max 50。
	ErrInvalidYears = errors.New("years must be between 1 and 50")
)

// Calculate 算一年保费：基础费率 × 年龄系数 × 保障年限系数。
//
// TODO 1（核心）：把函数体补完。
// 分步提示：
//  1. 先查表拿基础费率：
//     base, ok := baseRates[category]
//     if !ok {
//     return 0, ErrUnknownCategory
//     }
//     —— 查 map 的“逗号 ok”写法（第 7 章 FindByCategory 里用过同一招判断
//     category 在不在）：ok 是 false 就说明这个险种表里没有。
//  2. 再验年龄和年限，顺序无所谓，先拦住再算：
//     if age < 0 || age > 100 {
//     return 0, ErrInvalidAge
//     }
//     if years < 1 || years > 50 {
//     return 0, ErrInvalidYears
//     }
//     —— 返回 0 配一个 error：调用方看到 error 就知道这笔没算出来，
//     0 只是占位，别把 0 当成“免费”发出去（handler 里只会在没 error 时才回 premium）。
//  3. 年龄系数：30 岁及以下 1.0，31–45 岁 1.5，46 岁以上 2.2：
//     var ageFactor float64
//     switch {
//     case age <= 30:
//     ageFactor = 1.0
//     case age <= 45:
//     ageFactor = 1.5
//     default:
//     ageFactor = 2.2
//     }
//     —— 边界值要卡准：30 岁是 1.0，31 岁才是 1.5；
//     测试里有 30/31 岁的两组对照，写反了立刻红。
//  4. 保障年限系数 = 年数 / 10.0：
//     yearFactor := float64(years) / 10.0
//     —— 注意 float64(years) 这个转换：years 是 int，int / 10 是整数除法，
//     5 年会算成 0；先转 float64 再除，5 年才是 0.5。
//     这是 Go 里最常见的坑之一：整数除法会悄悄丢掉小数。
//  5. 最后相乘再四舍五入成整数元：
//     return int(math.Round(base * ageFactor * yearFactor)), nil
//     —— 需要补的 import：math。Round 是四舍五入，
//     直接 int(...) 是截断（110.9 会变成 110），别混了。
func Calculate(category string, age, years int) (int, error) {
	base, ok := baseRates[category]
	if !ok {
		return 0, ErrUnknownCategory
	}
	if age < 0 || age > 100 {
		return 0, ErrInvalidAge
	}
	if years < 1 || years > 50 {
		return 0, ErrInvalidYears
	}
	var ageFactor float64
	switch {
	case age <= 30:
		ageFactor = 1.0
	case age <= 45:
		ageFactor = 1.5
	default:
		ageFactor = 2.2
	}
	yearFactor := float64(years) / 10.0
	return int(math.Round(base * ageFactor * yearFactor)), nil
}
