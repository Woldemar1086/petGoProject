package todoHandler

import (
	"encoding/json"
	"net/http"
	todoModels "petGoProject/internal/models"
	"strconv"
	"strings"
)

type TodoServiceInterface interface {
	Create(todo *todoModels.Todo) (*todoModels.Todo, error)
	GetByID(id int) (*todoModels.Todo, error)
	GetAll() ([]*todoModels.Todo, error)
	UpdateOne(todo *todoModels.Todo) error
	DeleteOne(id int) error
}

type TodoHandler struct {
	service TodoServiceInterface
}

func NewTodoHandler(svc TodoServiceInterface) *TodoHandler {
	return &TodoHandler{service: svc}
}

func (h *TodoHandler) handleTodos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetAllTodos(w, r)
	case http.MethodPost:
		h.CreateToDo(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *TodoHandler) handleTodosWithID(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetTodoById(w, r)
	case http.MethodPut:
		h.UpdateTodo(w, r)
	case http.MethodDelete:
		h.DeleteTodo(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func checkContentType(r *http.Request) bool {
	contentType := r.Header.Get("Content-Type")
	if contentType != "application/json" && contentType != "application/json; charset=utf-8" {
		return false
	}
	return true
}

func (h *TodoHandler) CreateToDo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if !checkContentType(r) {
		http.Error(w, "Invalid Content-Type", http.StatusUnsupportedMediaType)
		return
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var todo todoModels.Todo

	defer r.Body.Close()
	if err := decoder.Decode(&todo); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if todo.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	createdTodo, err := h.service.Create(&todo)
	if err != nil {
		if strings.Contains(err.Error(), "required") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "Failed to create todo", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(createdTodo); err != nil {
		return
	}
}

func (h *TodoHandler) GetAllTodos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	todos, err := h.service.GetAll()
	if err != nil {
		http.Error(w, "Failed to get todos", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(todos); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *TodoHandler) GetTodoById(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		http.Error(w, "Missing todo ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID: must be a number", http.StatusBadRequest)
		return
	}
	todo, err := h.service.GetByID(id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, "Failed to get todo", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(todo); err != nil {
		return
	}
}

func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		http.Error(w, "Missing todo ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID: must be a number", http.StatusBadRequest)
		return
	}

	if !checkContentType(r) {
		http.Error(w, "Invalid Content-Type", http.StatusUnsupportedMediaType)
		return
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var todo todoModels.Todo

	defer r.Body.Close()

	if err := decoder.Decode(&todo); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	todo.ID = id

	if todo.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	err = h.service.UpdateOne(&todo)
	if err != nil {
		if strings.Contains(err.Error(), "required") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "Failed to update todo", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(todo); err != nil {
		return
	}
}

func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		http.Error(w, "Missing todo ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID: must be a number", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteOne(id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete todo", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TodoHandler) HandleAllTodos(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/todos" {
		h.handleTodos(w, r)
	} else if strings.HasPrefix(r.URL.Path, "/todos/") {
		h.handleTodosWithID(w, r)
	} else {
		http.NotFound(w, r)
	}
}

func RegisterRoutes(mux *http.ServeMux, handler *TodoHandler,
	middlewareChain ...func(http.HandlerFunc) http.HandlerFunc) {

	todosHandler := handler.handleTodos
	todosWithIDHandler := handler.handleTodosWithID

	for i := len(middlewareChain) - 1; i >= 0; i-- {
		todosHandler = middlewareChain[i](todosHandler)
		todosWithIDHandler = middlewareChain[i](todosWithIDHandler)
	}

	mux.HandleFunc("/todos", todosHandler)
	mux.HandleFunc("/todos/{id}", todosWithIDHandler)
}
