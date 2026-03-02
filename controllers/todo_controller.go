package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"todo-app/models"
	"todo-app/repository"
)

// TodoController holds a reference to the repository.
type TodoController struct {
	Repo *repository.TodoRepository
}

// enableCORS adds common headers for JSON APIs.
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
}

// HandleTodos handles GET (list all) and POST (create) requests.
func (c *TodoController) HandleTodos(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	switch r.Method {
	case http.MethodGet:
		todos, err := c.Repo.GetAll()
		if err != nil {
			http.Error(w, `{"error":"failed to fetch todos"}`, http.StatusInternalServerError)
			return
		}
		// Return empty array instead of null when no todos exist
		if todos == nil {
			todos = []models.Todo{}
		}
		json.NewEncoder(w).Encode(todos)

	case http.MethodPost:
		var t models.Todo
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil || t.Title == "" {
			http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
			return
		}
		if err := c.Repo.Create(t.Title); err != nil {
			http.Error(w, `{"error":"failed to create todo"}`, http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"message": "created"})

	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

// HandleUpdate handles POST requests to toggle a todo's completion status.
func (c *TodoController) HandleUpdate(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	var t models.Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil || t.ID == 0 {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}
	if err := c.Repo.Update(t.ID, t.Completed); err != nil {
		http.Error(w, `{"error":"failed to update todo"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "updated"})
}

// HandleDelete handles DELETE requests to remove a todo by ID.
func (c *TodoController) HandleDelete(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method != http.MethodDelete {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, `{"error":"invalid or missing id parameter"}`, http.StatusBadRequest)
		return
	}
	if err := c.Repo.Delete(id); err != nil {
		http.Error(w, `{"error":"failed to delete todo"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "deleted"})
}
