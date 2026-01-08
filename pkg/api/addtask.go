package api

import (
	"encoding/json"
	"final_project/pkg/db"
	"net/http"
	"strconv"
	"time"
)

type AddTaskResponse struct {
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	var taskData struct {
		Date    string `json:"date"`
		Title   string `json:"title"`
		Comment string `json:"comment"`
		Repeat  string `json:"repeat"`
	}
	if err := json.NewDecoder(r.Body).Decode(&taskData); err != nil {
		writeJSON(w, AddTaskResponse{Error: "Ошибка десериализации JSON"}, http.StatusBadRequest)
		return
	}

	if taskData.Title == "" {
		writeJSON(w, AddTaskResponse{Error: "Не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}

	date, err := checkDate(taskData.Date, taskData.Repeat)
	if err != nil {
		writeJSON(w, AddTaskResponse{Error: err.Error()}, http.StatusBadRequest)
		return
	}

	task := &db.Task{
		Date:    date,
		Title:   taskData.Title,
		Comment: taskData.Comment,
		Repeat:  taskData.Repeat,
	}

	id, err := db.AddTask(task)
	if err != nil {
		writeJSON(w, AddTaskResponse{Error: "Ошибка при добавлении задачи в БД"}, http.StatusInternalServerError)
		return
	}

	response := AddTaskResponse{ID: strconv.FormatInt(id, 10)}
	writeJSON(w, response, http.StatusOK)
}

func checkDate(dateStr, repeat string) (string, error) {
	now := time.Now()
	if dateStr == "" {
		dateStr = now.Format(DateFormat)
		return dateStr, nil
	}
	t, err := time.Parse(DateFormat, dateStr)
	if err != nil {
		return "", err
	}

	if afterNow(now, t) {
		if len(repeat) == 0 {
			dateStr = now.Format(DateFormat)
			return dateStr, nil
		} else {
			dateStr, err = NextDate(now, dateStr, repeat)
			if err != nil {
				return "", err
			}
		}
	}
	return dateStr, err
}
