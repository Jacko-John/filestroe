package middleware

import (
	"context"
	"filestore/constant"
	"filestore/types"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTClaims struct {
	jwt.RegisteredClaims
	UserName string `json:"username"`
	UserID   int    `json:"user_id"`
}

func GenerateToken(username string, userID int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, JWTClaims{
		UserName: username,
		UserID:   userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "filestore",
		},
	})
	return token.SignedString([]byte(constant.JWTSecret))
}

func AuthJWT(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// fmt.Println("[Info] in jwt middleware")
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenStr == authHeader {
			http.Error(w, "Bearer token required", http.StatusUnauthorized)
			return
		}

		// 解析 Token
		claims := JWTClaims{}
		token, err := jwt.ParseWithClaims(tokenStr, &claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(constant.JWTSecret), nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		// 将用户信息传递给后续处理函数
		ctx := context.WithValue(r.Context(), constant.CtxUser, &types.UserClaims{ID: claims.UserID, Name: claims.UserName})
		// fmt.Println("add user id to context", claims.UserID)
		next(w, r.WithContext(ctx))
	}
}
