package api

import (
	"log"
	"net/http"
	"time"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func Init(pass, secret string) {
	http.HandleFunc("/api/nextdate", nextDateHandle)
	http.HandleFunc("/api/task", auth(pass, secret, taskRouter))
	http.HandleFunc("/api/tasks", auth(pass, secret, tasksHandler))
	http.HandleFunc("/api/task/done", auth(pass, secret, doneTaskHandler))
	http.HandleFunc("/api/signin", signinHandler(pass, secret))
}

func nextDateHandle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte("Метод не поддерживается"))
		return
	}

	now, err := time.Parse(dateLayout, r.FormValue("now"))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка преобразования " + err.Error()))
		return
	}
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	data, err := NextDate(now, date, repeat)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Ошибка обработки данных " + err.Error()))
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(data)); err != nil {
		log.Printf("write response error: %v", err)
	}
}
