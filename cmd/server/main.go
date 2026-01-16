package main

import (
	"database/sql"
	"log"
	"net/http"
	"petGoProject/internal/config"
	database "petGoProject/internal/dataBase"
	todoHandler "petGoProject/internal/handler"
	todoRepository "petGoProject/internal/repository"
	todoService "petGoProject/internal/service"
	"petGoProject/packages/middleware"
)

type Handlers struct{}

func (h *Handlers) rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Write([]byte("Hello, Todo API!"))
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer func(db *sql.DB) {
		if err := db.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}(db)

	if err := database.RunMigrations(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	repository := todoRepository.NewTodoRepository(db)
	service := todoService.NewTodoService(repository)
	handlerToDo := todoHandler.NewTodoHandler(service)

	mux := http.NewServeMux()
	rootHandlers := &Handlers{}
	rootHandler := http.HandlerFunc(rootHandlers.rootHandler)
	rootHandler = middleware.LoggingMiddleware(rootHandler)
	mux.Handle("/", rootHandler)

	todoHandler.RegisterRoutes(mux, handlerToDo,
		middleware.LoggingMiddleware,
		middleware.JSONMiddleware,
	)

	err = http.ListenAndServe(":"+cfg.ServerPort, mux)
	if err != nil {
		log.Fatal(err)
	}
}
