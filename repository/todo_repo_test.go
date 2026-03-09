package repository

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestGetAll(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := &TodoRepository{DB: db}

	rows := sqlmock.NewRows([]string{"id", "title", "completed"}).
		AddRow(1, "Test todo 1", false).
		AddRow(2, "Test todo 2", true)

	mock.ExpectQuery("SELECT id, title, completed FROM todos").WillReturnRows(rows)

	todos, err := repo.GetAll()

	if err != nil {
		t.Errorf("error was not expected while getting all todos: %s", err)
	}

	if len(todos) != 2 {
		t.Errorf("expected 2 todos, got %d", len(todos))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}

func TestCreate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := &TodoRepository{DB: db}

	mock.ExpectExec("INSERT INTO todos \\(title\\) VALUES \\(\\?\\)").
		WithArgs("New Todo").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create("New Todo")

	if err != nil {
		t.Errorf("error was not expected while creating a todo: %s", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}

func TestUpdate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := &TodoRepository{DB: db}

	mock.ExpectExec("UPDATE todos SET completed = \\? WHERE id = \\?").
		WithArgs(true, 1).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Update(1, true)

	if err != nil {
		t.Errorf("error was not expected while updating a todo: %s", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}

func TestDelete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := &TodoRepository{DB: db}

	mock.ExpectExec("DELETE FROM todos WHERE id = \\?").
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Delete(1)

	if err != nil {
		t.Errorf("error was not expected while deleting a todo: %s", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}
