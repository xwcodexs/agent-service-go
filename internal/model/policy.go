package model

import "time"

// Policy 是保单表（脚手架已给好，不用你写）。
//
// 字段分三组看：
//  1. 前端「我的保单」页要的：id / product_name / holder /
//     start_date / end_date / premium / status，json 名和前端对齐了。
//  2. 业务要的：UserID（这张单是谁的，查列表时只查自己的）、
//     ProductID + Category（买的哪个产品）、Age + Years（算价的输入，留档）。
//  3. 幂等要的：IdempotencyKey。UserID 和它组成联合唯一索引——
//     同一个用户拿同一个 key 只能建出一张单，数据库层面兜底。
//     它的 json 是 "-"，不回给前端。
//
// Status 是状态机，现在只有两个状态：
//   保障中 --退保--> 已退保
// 已退保是终点，不能再变回保障中。以后加「已过期」也是往这里加状态，
// 规矩都写在 service 层，不许 handler 随手改 Status。
type Policy struct {
	ID             int64     `gorm:"primaryKey" json:"id"`
	UserID         int64     `gorm:"index;uniqueIndex:idx_user_idem,priority:1" json:"-"`
	ProductID      int64     `json:"product_id"`
	ProductName    string    `gorm:"size:200" json:"product_name"`
	Category       string    `gorm:"size:50" json:"category"`
	Holder         string    `gorm:"size:50" json:"holder"`
	Age            int       `json:"age"`
	Years          int       `json:"years"`
	Premium        int       `json:"premium"`
	StartDate      string    `gorm:"size:10" json:"start_date"`
	EndDate        string    `gorm:"size:10;index:idx_policies_status_end_date,priority:2" json:"end_date"`
	Status         string    `gorm:"size:20;default:保障中;index:idx_policies_status_end_date,priority:1" json:"status"`
	IdempotencyKey string    `gorm:"size:100;uniqueIndex:idx_user_idem,priority:2" json:"-"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (Policy) TableName() string { return "policies" }
