package api

import (
	"encoding/json"
	"net/http"

	"web/pkg/db"
)

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, "неверный JSON", http.StatusBadRequest)
		return
	}

	if task.ID == "" {
		writeError(w, "Не указан идентификатор", http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeError(w, "Требуется название", http.StatusBadRequest)
		return
	}

	if err := checkDate(&task); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		writeError(w, "Задача не найдена", http.StatusNotFound)
		return
	}

	writeJSON(w, map[string]string{})
}
