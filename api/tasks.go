package api

import (
	"go_final_project/db"
	"net/http"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

const limit = 50

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJson(w, http.StatusOK, TasksResp{
		Tasks: tasks,
	})
}
