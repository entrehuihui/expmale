package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	jwt "github.com/dgrijalva/jwt-go"
	"github.com/spf13/viper"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// exp JWT过期时间 默认6小时=21600秒
var exp = 21600
var hmacSampleSecret = []byte("saleAuthenticationCenter")

// SetExp 设置过期和解密字符串时间
func SetExp(sec int, hmacSample string) {
	if sec > 0 {
		exp = sec
	}
	if hmacSample != "" {
		hmacSampleSecret = []byte(hmacSample)
	}
}

// func signedString(token *jwt.Token) (string, error) {
// 	if viper.GetString("JWT.token") != "" {
// 		return token.SignedString([]byte(viper.GetString("JWT.token")))
// 	}
// 	return token.SignedString(hmacSampleSecret)
// }

// Jwtinfo .
type Jwtinfo struct {
	ID         int
	Roleid     int
	Updatetime int64
	Name       string
	Authlists  string
}

// NewJWT .
func NewJWT(jwtinfo Jwtinfo) (string, error) {

	body, err := json.Marshal(jwtinfo)
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"g":   string(body),
		"exp": time.Now().Add(time.Second * time.Duration(exp)).Unix(),
	})
	tokenString, err := token.SignedString([]byte(viper.GetString("JWT.token")))
	if err != nil {
		return "", err
	}

	// 缓存
	return tokenString, err
}

// ParseJWT .
func ParseJWT(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return []byte(viper.GetString("JWT.token")), nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	// fmt.Println(claims)
	if !ok || !token.Valid {
		return "", errors.New("not authorized")
	}
	body, err := getKeyByteValue(&claims, "g")
	if err != nil {
		return "", err
	}
	return body, err
}

// 鉴权
func Authentication(ctx context.Context, authid string) (*Jwtinfo, error) {
	info, err := GetJwtInfo(ctx)
	if err != nil {
		return nil, err
	}
	if authid == "" {
		return info, err
	}
	if info.Roleid == -99 {
		return info, err
	}
	authList := strings.Split(info.Authlists, ",")
	for _, v := range authList {
		if v == authid {
			return info, err
		}
	}
	return info, status.Error(301, "无授权")
}

func getKeyByteValue(claims *jwt.MapClaims, key string) (string, error) {
	body, ok := (*claims)[key].(string)
	if !ok {
		return "", errors.New(key + " is error")
	}
	return body, nil
}

// GetJwtInfo .
func GetJwtInfo(ctx context.Context) (*Jwtinfo, error) {
	keyString := GetTokenValue(ctx)
	jwtinfo := new(Jwtinfo)
	json.Unmarshal([]byte(keyString), jwtinfo)
	return jwtinfo, nil
}

type key string

// token ====================== token ================== //
const tokenkey key = "tokenkey"

// GetTokenValue .
func GetTokenValue(ctx context.Context) string {
	token := ctx.Value(tokenkey).(string)
	return token
}

// SetTokenValue .
func SetTokenValue(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tokenkey, token)
}

func NewTokenCtx(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(
		metadata.NewOutgoingContext(
			context.Background(), metadata.New(map[string]string{"authorization": "Bearer " + GetTokenValue(ctx)}),
		),
		time.Second*1,
	)
}
