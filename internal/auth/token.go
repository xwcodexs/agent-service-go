package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 是 token 里装的东西（payload）。
// 除了 user_id 和 username，还嵌了 jwt.RegisteredClaims，
// 里面自带 ExpiresAt（过期时间）、IssuedAt（签发时间）这些标准字段，
// 解析时库会自动帮你校验过期。
//
// 先说清 token 的样子，免得后面填的时候晕：
// token 是三段用点连起来的字符串：header.payload.signature
//
//	header：{"alg":"HS256","typ":"JWT"}，说明用的算法
//	payload：上面这个 Claims 的 JSON 再 base64——注意只是 base64 编码，
//	  谁拿到 token 都能解开看到 user_id 和 username，
//	  所以别往 Claims 里放密码、手机号这类敏感信息。
//	signature：服务端用 secret 对前两段做的 HMAC-SHA256 签名，
//	  只有拿着同一把 secret 才能签出同一个签名——
//	  别人改了 payload 里的 user_id，签名就对不上了，服务端直接拒收。
type Claims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// GenerateToken 登录成功后发 token：把用户身份签进 token 里。
//
// TODO 2（核心）：把两个函数补完。
// 需要补的 import：time（jwt 那个已经在文件头了，Claims 结构在用它，
// 填完 GenerateToken 记得把 time 加进来，不然 time.Now() 没地方找）。
// 分步提示：
//  1. GenerateToken 里：
//     claims := &Claims{
//     UserID:   userID,
//     Username: username,
//     RegisteredClaims: jwt.RegisteredClaims{
//     ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
//     IssuedAt:  jwt.NewNumericDate(time.Now()),
//     },
//     }
//     token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
//     return token.SignedString([]byte(secret))
//     —— ExpiresAt 是 24 小时后过期：token 不是永久有效的，
//     24 小时后前端拿旧 token 再请求，ParseToken 会报过期，
//     用户重新登录拿新 token。有效期越短越安全、越长越省事，
//     24 小时是练手项目的折中值（生产上常配 access token 15 分钟 + refresh token）。
//     —— SignedString 的参数是 []byte(secret)：secret 是签名的钥匙，
//     只有服务端知道，丢了钥匙等于所有 token 都能被伪造，所以上线前必须换掉默认值。
//  2. ParseToken 里：
//     token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
//     return []byte(secret), nil
//     })
//     if err != nil {
//     return nil, err
//     }
//     claims, ok := token.Claims.(*Claims)
//     if !ok || !token.Valid {
//     return nil, jwt.ErrTokenInvalidClaims
//     }
//     return claims, nil
//     —— ParseWithClaims 做了三件事：按点切三段、拿 secret 验签名、
//     按 Claims 的结构解 payload，过期也会在这里报出来。
//     你只管把 secret 交给它那个回调函数，剩下的都是库的活。
//     —— token.Valid 是最后一道关：签名对了、没过期，才是 true。
//     光解析成功不够，必须再查它。
func GenerateToken(secret string, userID int64, username string) (string, error) {
	claims := &Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseToken 收到请求时验 token：签名对不对、过没过期。
// 验过返回 Claims（里面就是 user_id 和 username），验不过返回 error。
func ParseToken(secret, tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}
