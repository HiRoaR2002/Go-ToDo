package main

import (
	"fmt"
	"log"
	"net/http"

	"todo-app/config"
	"todo-app/controllers"
	"todo-app/env"
	"todo-app/repository"
)

func main() {
	// Load .env file
	if err := env.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	// --- Database ---
	db := config.Connect(config.DBConfig{
		User:     env.DBUser.GetValue(),
		Password: env.DBPassword.GetValue(),
		Host:     env.DBHost.GetValue(),
		Port:     env.DBPort.GetValue(),
		DBName:   env.DBName.GetValue(),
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