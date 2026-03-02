package main

import (
	"fmt"
	"log"
	"net/http"
	"todo-app/config"
	"todo-app/controllers"
	"todo-app/repository"
)

func main() {
	// --- Database ---
	db := config.Connect(config.DBConfig{
		User:     "root",
		Password: "[PASSWORD]",
		Host:     "127.0.0.1",
		Port:     "3306",
		DBName:   "todo_db",
	})
	defer db.Close()

	// --- Repository & Controller ---
	repo := &repository.TodoRepository{DB: db}
	ctrl := &controllers.TodoController{Repo: repo}

	// --- Static Frontend ---
	fs := http.FileServer(http.Dir("./public"))
	http.Handle("/", fs)

	// --- API Routes ---
	http.HandleFunc("/api/todos", ctrl.HandleTodos)
	http.HandleFunc("/api/todos/update", ctrl.HandleUpdate)
	http.HandleFunc("/api/todos/delete", ctrl.HandleDelete)

	fmt.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}