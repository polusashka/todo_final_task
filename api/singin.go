package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func singinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJson(w, struct {
			ERROR string `json:"error"`
		}{ERROR: "Метод не поддерживается"})
		return
	}
	pass := os.Getenv("TODO_PASSWORD")
	secret := []byte(os.Getenv("JWT_SECRET"))
	var creds struct {
		Password string
	}
	var buf bytes.Buffer
	_, err := buf.ReadFrom(r.Body)
	if err != nil {
		writeError(w, err)
		return
	}
	if err = json.Unmarshal(buf.Bytes(), &creds); err != nil {
		writeError(w, err)
		return
	}

	if creds.Password != pass {
		writeJson(w, struct {
			ERROR string `json:"error"`
		}{ERROR: "Неправильный пароль"})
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
		writeError(w, err)
		return
	}

	writeJson(w, struct {
		Token string `json:"token"`
	}{Token: signedToken})

}
