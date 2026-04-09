package api

import (
	"go_final_project/db"
	"net/http"
	"time"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJson(w, struct {
			ERROR string `json:"error"`
		}{ERROR: "Метод не поддерживается"})
		return
	}
	id := r.FormValue("id")
	if id == "" {
		writeJson(w, struct {
			ERROR string `json:"error"`
		}{ERROR: "Не указан индентификатор"})
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, err)
		return
	}

	if task.Repeat == "" {
		err := db.DeleteTask(id)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJson(w, struct{}{})
		return
	}

	now := time.Now()
	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeError(w, err)
		return
	}
	err = db.UpdateDate(next, id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJson(w, struct{}{})
}
