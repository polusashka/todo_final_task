package api

import (
	"bytes"
	"encoding/json"
	"go_final_project/db"
	"net/http"
	"time"
)

func writeJson(w http.ResponseWriter, data any) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Ошибка сериализации JSON"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

// writeError создана для случаев, когда нужно передать переменные типа error,
// так как непонятно, как формировать корректный ответ при передаче в writeJson разные типы (int, string или структуры)
// Понимаю, что можно обойтись без writeError, но уже боюсь испортить код
func writeError(w http.ResponseWriter, err error) {
	response := map[string]string{"error": err.Error()}
	jsonData, err := json.Marshal(response)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Ошибка сериализации JSON"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusInternalServerError)
	w.Write(jsonData)
}

func checkDate(task *db.Task) error {
	now := time.Now()
	if len(task.Date) == 0 || task.Date == now.Format("20060102") { //проверка на сегодняшнее число
		task.Date = now.Format("20060102")
		return nil
	}
	t, err := time.Parse("20060102", task.Date)
	if err != nil {
		return err
	}
	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		return err
	}
	if afterNow(now, t) {
		if len(task.Repeat) == 0 {
			task.Date = now.Format("20060102")
		} else {
			task.Date = next
		}
	}
	return nil
}

func taskHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodPost:
		var task db.Task
		var buf bytes.Buffer
		_, err := buf.ReadFrom(r.Body)
		if err != nil {
			writeError(w, err)
			return
		}
		if err = json.Unmarshal(buf.Bytes(), &task); err != nil {
			writeError(w, err)
			return
		}

		if task.Title == "" {
			writeJson(w, struct {
				ERROR string `json:"error"`
			}{ERROR: "Пустой заголовок"})
			return
		}

		err = checkDate(&task)
		if err != nil {
			writeError(w, err)
			return
		}

		id, err := db.AddTask(&task)
		if err != nil {
			writeError(w, err)
			return
		}

		writeJson(w, struct {
			ID int64 `json:"id"`
		}{ID: id})

	case http.MethodGet:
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
		writeJson(w, task)

	case http.MethodPut:
		var task db.Task
		var buf bytes.Buffer
		_, err := buf.ReadFrom(r.Body)
		if err != nil {
			writeError(w, err)
			return
		}
		if err = json.Unmarshal(buf.Bytes(), &task); err != nil {
			writeError(w, err)
			return
		}

		if task.Title == "" {
			writeJson(w, struct {
				ERROR string `json:"error"`
			}{ERROR: "Пустой заголовок"})
			return
		}

		err = checkDate(&task)
		if err != nil {
			writeError(w, err)
			return
		}

		err = db.UpdateTask(&task)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJson(w, struct{}{})

	case http.MethodDelete:
		id := r.FormValue("id")
		if id == "" {
			writeJson(w, struct {
				ERROR string `json:"error"`
			}{ERROR: "Не указан индентификатор"})
			return
		}
		err := db.DeleteTask(id)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJson(w, struct{}{})
	}

}
