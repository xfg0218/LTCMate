package auth

import (
	"errors"
	"fmt"
	"os"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

// Token 时效（设计文档 §3.3：Access 2h + Refresh 7d）
const (
	AccessTokenTTL  = 2 * time.Hour
	RefreshTokenTTL = 7 * 24 * time.Hour

	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

// jwtSecret 仅接受 LTC_JWT_SECRET 注入（P0-4 凭据治理：源码内置回退密钥已移除）。
// 未配置时为空，main 启动校验会直接拒绝启动。
var jwtSecret = loadJWTSecret()

func loadJWTSecret() []byte {
	return []byte(os.Getenv("LTC_JWT_SECRET"))
}

// JWTSecretExternalized 返回密钥是否来自环境变量
func JWTSecretExternalized() bool {
	return os.Getenv("LTC_JWT_SECRET") != ""
}

// TokenClaims 自定义 JWT claims：typ 区分 Access/Refresh，TV 为 token 版本号
type TokenClaims struct {
	Type string `json:"typ"`
	TV   int    `json:"tv"` // token_version — 与 users.token_version 比对，登出/改密后递增即吊销旧 token
	jwt.RegisteredClaims
}

func issueToken(userID string, tokenType string, ttl time.Duration, tokenVersion int) (string, error) {
	now := time.Now()
	claims := TokenClaims{
		Type: tokenType,
		TV:   tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			Issuer:    "ltcmate",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(jwtSecret)
}

// IssueAccessToken 签发 2 小时访问令牌
func IssueAccessToken(userID string, tokenVersion int) (string, error) {
	return issueToken(userID, TokenTypeAccess, AccessTokenTTL, tokenVersion)
}

// IssueRefreshToken 签发 7 天刷新令牌
func IssueRefreshToken(userID string, tokenVersion int) (string, error) {
	return issueToken(userID, TokenTypeRefresh, RefreshTokenTTL, tokenVersion)
}

func validateTokenOfType(tokenStr, tokenType string) (userID string, tokenVersion int, err error) {
	claims := &TokenClaims{}
	parsed, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return jwtSecret, nil
	})
	if err != nil {
		return "", 0, err
	}
	if !parsed.Valid || claims.Type != tokenType {
		return "", 0, errors.New("token 类型不符")
	}
	return claims.Subject, claims.TV, nil
}

// ValidateAccessToken 校验访问令牌并返回用户 ID 和 token 版本号
func ValidateAccessToken(tokenStr string) (string, int, error) {
	return validateTokenOfType(tokenStr, TokenTypeAccess)
}

// ValidateRefreshToken 校验刷新令牌并返回用户 ID 和 token 版本号
func ValidateRefreshToken(tokenStr string) (string, int, error) {
	return validateTokenOfType(tokenStr, TokenTypeRefresh)
}

// ValidatePasswordPolicy MVP 密码策略（设计文档 §3.3）：≥8 位，含大小写字母+数字
func ValidatePasswordPolicy(pwd string) error {
	if len(pwd) < 8 {
		return errors.New("密码至少 8 位")
	}
	var upper, lower, digit bool
	for _, r := range pwd {
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case unicode.IsDigit(r):
			digit = true
		}
	}
	if !upper || !lower || !digit {
		return errors.New("密码需包含大写字母、小写字母和数字")
	}
	return nil
}

// GenerateTOTPSecret 生成 TOTP 密钥（RFC 6238，兼容 Google Authenticator）
func GenerateTOTPSecret(accountName string) (*otp.Key, error) {
	return totp.Generate(totp.GenerateOpts{
		Issuer:      "LTCMate",
		AccountName: accountName,
	})
}

// ValidateTOTP 校验一次性验证码
func ValidateTOTP(code, secret string) bool {
	if code == "" || secret == "" {
		return false
	}
	return totp.Validate(code, secret)
}
