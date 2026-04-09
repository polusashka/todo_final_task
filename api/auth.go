package api

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		secretKey := os.Getenv("JWT_SECRET")

		if len(pass) > 0 {

			cookie, err := r.Cookie("token")
			if err != nil {
				http.Error(w, "Cookie error", http.StatusInternalServerError)
				return
			}
			tokenString := cookie.Value
			var valid bool
			valid = true
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {

				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("неверный метод подписи")
				}
				return []byte(secretKey), nil
			})

			if err != nil || !token.Valid {
				valid = false
			}

			claims := token.Claims.(jwt.MapClaims)
			passHash := sha256.Sum256([]byte(pass))
			passHashString := hex.EncodeToString(passHash[:])

			if claims["hash"].(string) != passHashString {
				valid = false
			}
			if !valid {
				// возвращаем ошибку авторизации 401
				http.Error(w, "Authentification required", http.StatusUnauthorized)
				return
			}
		}

		next(w, r)
	})
}
