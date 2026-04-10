package api

import (
	"go_final_project/db"
	"net/http"
	"time"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJson(w, http.StatusMethodNotAllowed, ErrorResponse{
			Error: "Метод не поддерживается",
		})
		return
	}
	id := r.FormValue("id")
	if id == "" {
		writeJson(w, http.StatusMethodNotAllowed, ErrorResponse{
			Error: "Не указан id",
		})
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	if task.Repeat == "" {
		err := db.DeleteTask(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJson(w, http.StatusOK, struct{}{})
		return
	}

	now := time.Now()
	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	err = db.UpdateDate(next, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJson(w, http.StatusOK, struct{}{})
}
