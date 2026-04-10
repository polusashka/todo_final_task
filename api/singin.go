package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

func signinHandler(pass, jwtSecret string) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJson(w, http.StatusMethodNotAllowed, ErrorResponse{
				Error: "Метод не поддерживается",
			})
			return
		}

		secret := []byte(jwtSecret)
		var creds struct {
			Password string
		}
		var buf bytes.Buffer
		_, err := buf.ReadFrom(r.Body)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		if err = json.Unmarshal(buf.Bytes(), &creds); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}

		if creds.Password != pass {
			writeJson(w, http.StatusUnauthorized, ErrorResponse{
				Error: "Неправильный пароль",
			})
			return
		}

		hash := sha256.Sum256([]byte(creds.Password))
		hashString := hex.EncodeToString(hash[:])
		claims := jwt.MapClaims{
			"hash": hashString,
		}
		jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signedToken, err := jwtToken.SignedString(secret)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}

		writeJson(w, http.StatusOK, struct {
			Token string `json:"token"`
		}{Token: signedToken})
	})
}
