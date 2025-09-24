package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/MichaelBaybakov/todo-app/internal/model"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	DB *sql.DB
}

func New(db *sql.DB) *Handler {
	return &Handler{DB: db}
}

func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query("SELECT id, title, done FROM tasks")
	if err != nil {
		log.Println("SELECT error: ", err)
		http.Error(w, "Ошибка чтения из БД", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	var tasks []model.Task

	for rows.Next() {
		var t model.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done); err != nil {
			log.Println("rows.Scan error: ", err)
			http.Error(w, "Ошибка обработки данных", http.StatusInternalServerError)
			return
		}
		tasks = append(tasks, t)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	var t model.Task

	err := h.DB.QueryRow("INSERT INTO tasks (title, done) VALUES ($1, false) RETURNING id, title, done", req.Title).
		Scan(&t.ID, &t.Title, &t.Done)
	if err != nil {
		log.Println("INSERT error: ", err)
		http.Error(w, "Ошибка при сохранении", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)

}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, "Некорректный id", http.StatusBadRequest)
		return
	}

	var req struct {
		Title *string `json:"title"`
		Done  *bool   `json:"done"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	var t model.Task

	err := h.DB.QueryRow("SELECT id, title, done from tasks WHERE id=$1", id).
		Scan(&t.ID, &t.Title, &t.Done)
	if err == sql.ErrNoRows {
		http.Error(w, "Задача не найдена", http.StatusNotFound)
		return
	} else if err != nil {
		log.Println("SELECT error: ", err)
		http.Error(w, "Ошибка при запросе", http.StatusInternalServerError)
		return
	}

	if req.Title != nil {
		t.Title = *req.Title
	}

	if req.Done != nil {
		t.Done = *req.Done
	}

	if _, err := h.DB.Exec("UPDATE tasks SET title=$1, done=$2 WHERE id=$3", t.Title, t.Done, t.ID); err != nil {
		log.Println("UPDATE error: ", err)
		http.Error(w, "Ошибка при обновлении", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		http.Error(w, "Некорректный id", http.StatusBadRequest)
		return
	}

	res, err := h.DB.Exec("DELETE FROM tasks WHERE id=$1", id)

	if err != nil {
		log.Println("DELETE error: ", err)
		http.Error(w, "Ошибка при удалении", http.StatusInternalServerError)
		return
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		http.Error(w, "Задача не найдена", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
