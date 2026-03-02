package repository

import (
	"database/sql"
	"todo-app/models"
)

type TodoRepository struct {
	DB *sql.DB
}

func (r *TodoRepository) GetAll() ([]models.Todo, error) {
	rows, err := r.DB.Query("SELECT id, title, completed FROM todos")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []models.Todo
	for rows.Next() {
		var t models.Todo
		rows.Scan(&t.ID, &t.Title, &t.Completed)
		todos = append(todos, t)
	}
	return todos, nil
}

func (r *TodoRepository) Create(title string) error {
	_, err := r.DB.Exec("INSERT INTO todos (title) VALUES (?)", title)
	return err
}

func (r *TodoRepository) Update(id int, completed bool) error {
	_, err := r.DB.Exec("UPDATE todos SET completed = ? WHERE id = ?", completed, id)
	return err
}

func (r *TodoRepository) Delete(id int) error {
	_, err := r.DB.Exec("DELETE FROM todos WHERE id = ?", id)
	return err
}