package premium

import "testing"

// 验收表：每一行都是一组你能手算的数。
// 算法和前端演示版是同一套（src/api/index.js 里的 calcPremium），
// 所以这里的期望值，就是你现在在保费试算页点出来的演示数字——
// 后端做完，页面上的数字不变，只是角标消失。
func TestCalculate(t *testing.T) {
	cases := []struct {
		name     string
		category string
		age      int
		years    int
		want     int
		wantErr  bool
	}{
		// 正常算价：基础费率 × 年龄系数 × 年限系数
		{"重疾险28岁20年", "重疾险", 28, 20, 600, false},   // 300 × 1.0 × 2.0
		{"医疗险40岁10年", "医疗险", 40, 10, 300, false},   // 200 × 1.5 × 1.0
		{"意外险50岁5年", "意外险", 50, 5, 110, false},    // 100 × 2.2 × 0.5
		{"寿险25岁30年", "寿险", 25, 30, 15000, false},   // 5000 × 1.0 × 3.0
		// 边界值：30 岁还是 1.0，31 岁跳到 1.5；45 岁还是 1.5，46 岁跳到 2.2
		{"医疗险30岁边界", "医疗险", 30, 10, 200, false},   // 200 × 1.0 × 1.0
		{"医疗险31岁边界", "医疗险", 31, 10, 300, false},   // 200 × 1.5 × 1.0
		{"医疗险45岁边界", "医疗险", 45, 10, 300, false},   // 200 × 1.5 × 1.0
		{"医疗险46岁边界", "医疗险", 46, 10, 440, false},   // 200 × 2.2 × 1.0
		// 非法输入：必须返回 error，不能给一个数蒙混过去
		{"不存在的险种", "车险", 30, 10, 0, true},
		{"年龄为负", "重疾险", -1, 10, 0, true},
		{"年龄超100", "重疾险", 101, 10, 0, true},
		{"年限为0", "重疾险", 30, 0, 0, true},
		{"年限超50", "重疾险", 30, 51, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Calculate(tc.category, tc.age, tc.years)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("期望返回 error，实际没报错，got = %d", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("不该报错：%v", err)
			}
			if got != tc.want {
				t.Fatalf("Calculate(%q, %d, %d) = %d，期望 %d", tc.category, tc.age, tc.years, got, tc.want)
			}
		})
	}
}
