package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"todo-app/models"
	"todo-app/repository"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestHandleTodos_Get(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := &repository.TodoRepository{DB: db}
	ctrl := &TodoController{Repo: repo}

	rows := sqlmock.NewRows([]string{"id", "title", "completed"}).
		AddRow(1, "Test todo 1", false)

	mock.ExpectQuery("SELECT id, title, completed FROM todos").WillReturnRows(rows)

	req, err := http.NewRequest(http.MethodGet, "/api/todos", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ctrl.HandleTodos)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var todos []models.Todo
	err = json.NewDecoder(rr.Body).Decode(&todos)
	if err != nil {
		t.Fatal(err)
	}

	if len(todos) != 1 || todos[0].Title != "Test todo 1" {
		t.Errorf("handler returned unexpected body: got %v", todos)
	}
}

func TestHandleTodos_Post(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := &repository.TodoRepository{DB: db}
	ctrl := &TodoController{Repo: repo}

	mock.ExpectExec("INSERT INTO todos \\(title\\) VALUES \\(\\?\\)").
		WithArgs("New Todo").
		WillReturnResult(sqlmock.NewResult(1, 1))

	payload := []byte(`{"title":"New Todo"}`)
	req, err := http.NewRequest(http.MethodPost, "/api/todos", bytes.NewBuffer(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ctrl.HandleTodos)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}
}

func TestHandleUpdate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := &repository.TodoRepository{DB: db}
	ctrl := &TodoController{Repo: repo}

	mock.ExpectExec("UPDATE todos SET completed = \\? WHERE id = \\?").
		WithArgs(true, 1).
		WillReturnResult(sqlmock.NewResult(1, 1))

	payload := []byte(`{"id":1,"completed":true}`)
	req, err := http.NewRequest(http.MethodPost, "/api/todos/update", bytes.NewBuffer(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ctrl.HandleUpdate)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

func TestHandleDelete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := &repository.TodoRepository{DB: db}
	ctrl := &TodoController{Repo: repo}

	mock.ExpectExec("DELETE FROM todos WHERE id = \\?").
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(1, 1))

	req, err := http.NewRequest(http.MethodDelete, "/api/todos/delete?id=1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ctrl.HandleDelete)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}
