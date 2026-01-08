package api

import (
	"final_project/pkg/db"
	"net/http"
)

type TasksResponse struct {
	Tasks []db.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		writeJSON(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	tasks, err := db.GetTasks(50)
	if err != nil {
		writeJSON(w, "Ошибка при получении задач из БД: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := TasksResponse{
		Tasks: tasks,
	}

	writeJSON(w, response, http.StatusOK)
}
