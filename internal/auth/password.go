package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// errTODO 是所有 TODO 没填完时的占位错误：
// 哪个函数返回它，就说明那个函数还没写完，验收时会如实失败。
var errTODO = errors.New("TODO 未完成：先把这个函数补完")

// HashPassword 把明文密码变成 bcrypt 哈希，存进数据库的是这个哈希，不是密码本身。
//
// TODO 1（核心）：把两个函数补完。
// 需要补的 import：golang.org/x/crypto/bcrypt（go.mod 里依赖已给你加好，直接 import 就能用）。
// 分步提示：
//  1. HashPassword 里调：
//     hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
//     return string(hash), err
//     —— []byte(password) 是把字符串转成字节切片，bcrypt 只吃 []byte；
//     DefaultCost = 10，意思是哈希要算 2^10 次，
//     故意算得慢：正常登录一次多花几十毫秒没感觉，
//     但攻击者想暴力破解就得按这个速度一个一个试，根本试不动。
//     “慢”是 bcrypt 的设计，不是缺点。
//     —— 每次调 GenerateFromPassword 结果都不一样，因为它每次随机生成一个 salt
//     混进哈希里。salt 也藏在哈希字符串本身里，所以验密码时不用你另外存 salt。
//  2. CheckPassword 里调：
//     return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
//     —— 不能拿两个哈希直接比 ==：同一个密码每次生成的哈希都不一样，== 永远是 false。
//     必须用 CompareHashAndPassword：它从 hash 里把 salt 抠出来，
//     用同一个 salt 重新算一遍，再比结果。
//     —— 返回值是 bool：对上 true，对不上 false；
//     hash 本身损坏（比如数据库里被人改了）也会返回 false，不会 panic。
//  3. 填完之后 errors 这个 import 就用不上了吗？
//     没有——errTODO 还在 password.go 顶部留着（token.go 也在用它），
//     所以 import "errors" 不用删，留着就行。
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// CheckPassword 验密码：明文密码和数据库里的哈希对不对得上。
// 对上返回 true，对不上返回 false。
func CheckPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
