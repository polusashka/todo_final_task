package api

import (
	"bytes"
	"encoding/json"
	"go_final_project/db"
	"log"
	"net/http"
	"time"
)

func writeJson(w http.ResponseWriter, status int, data any) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Ошибка сериализации JSON"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	if _, err := w.Write(jsonData); err != nil {
		log.Printf("failed to write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	response := map[string]string{"error": err.Error()}
	jsonData, err := json.Marshal(response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Ошибка сериализации JSON"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	if _, err := w.Write(jsonData); err != nil {
		log.Printf("failed to write JSON response: %v", err)
	}
}

func checkDate(task *db.Task) error {
	now := time.Now()
	if len(task.Date) == 0 || task.Date == now.Format(dateLayout) { //проверка на сегодняшнее число
		task.Date = now.Format(dateLayout)
		return nil
	}
	t, err := time.Parse(dateLayout, task.Date)
	if err != nil {
		return err
	}
	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		return err
	}
	if afterNow(now, t) {
		if len(task.Repeat) == 0 {
			task.Date = now.Format(dateLayout)
		} else {
			task.Date = next
		}
	}
	return nil
}

func createTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	var buf bytes.Buffer

	_, err := buf.ReadFrom(r.Body)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	if err = json.Unmarshal(buf.Bytes(), &task); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	if task.Title == "" {
		writeJson(w, http.StatusBadRequest, ErrorResponse{
			Error: "title is required",
		})
		return
	}

	if err = checkDate(&task); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJson(w, http.StatusOK, struct {
		ID int64 `json:"id"`
	}{ID: id})
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, http.StatusBadRequest, ErrorResponse{
			Error: "id is required",
		})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJson(w, http.StatusOK, task)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	var buf bytes.Buffer

	_, err := buf.ReadFrom(r.Body)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	if err = json.Unmarshal(buf.Bytes(), &task); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	if task.Title == "" {
		writeJson(w, http.StatusBadRequest, ErrorResponse{
			Error: "title is required",
		})
		return
	}

	if err = checkDate(&task); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	if err = db.UpdateTask(&task); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJson(w, http.StatusOK, struct{}{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, http.StatusBadRequest, ErrorResponse{
			Error: "id is required",
		})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJson(w, http.StatusOK, struct{}{})
}

func taskRouter(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		createTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeJson(w, http.StatusMethodNotAllowed, ErrorResponse{
			Error: "method not allowed",
		})
	}
}
