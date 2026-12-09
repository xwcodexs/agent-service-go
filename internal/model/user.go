package model

import "time"

// User 是登录模块的用户表（脚手架已给好，不用你写）。
//
// 三个点先说清，免得后面填 TODO 时懵：
//  1. PasswordHash 存的是 bcrypt 哈希，不是明文密码——数据库被拖走，
//     攻击者拿到的也只是一串没法反推回密码的哈希（TODO 1 会讲为什么）。
//  2. PasswordHash 的 json tag 是 "-"：它永远不会出现在接口返回里。
//     你在 handler 里直接把 User 原样返回也没事，密码哈希不会漏出去。
//  3. Username 有唯一索引：同名注册第二次会违反唯一约束，
//     service 层要先查一遍再建（TODO 3），别等数据库报错才发现。
type User struct {
	ID           int64     `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:50;uniqueIndex" json:"username"`
	Nickname     string    `gorm:"size:50" json:"nickname"`
	PasswordHash string    `gorm:"size:255" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
