package model

import "time"

// Claim 是一次理赔申请。状态流转：待审核 -> 已通过 / 已拒绝，
// 两个终态都不能再变。UserID 是申请人（保单主人），不回给前端。
type Claim struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	PolicyID  int64     `gorm:"index" json:"policy_id"`
	UserID    int64     `gorm:"index" json:"-"`
	Reason    string    `gorm:"size:500" json:"reason"`
	Amount    int       `json:"amount"` // 申请金额，单位元
	Status    string    `gorm:"size:20;default:待审核" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Claim) TableName() string { return "claims" }
