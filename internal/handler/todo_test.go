package todoHandler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	todoModels "petGoProject/internal/models"
	"strings"
	"testing"
	"time"
)

type MockTodoService struct {
	todos      map[int]*todoModels.Todo
	nextID     int
	createErr  error
	getByIDErr error
	getAllErr  error
	updateErr  error
	deleteErr  error
}

func NewMockTodoService() *MockTodoService {
	return &MockTodoService{
		todos:  make(map[int]*todoModels.Todo),
		nextID: 1,
	}
}

func (m *MockTodoService) Create(todo *todoModels.Todo) (*todoModels.Todo, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}

	todo.ID = m.nextID
	m.nextID++
	m.todos[todo.ID] = todo
	return todo, nil
}

func (m *MockTodoService) GetByID(id int) (*todoModels.Todo, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}

	todo, exists := m.todos[id]
	if !exists {
		return nil, errors.New("todo not found")
	}
	return todo, nil
}

func (m *MockTodoService) GetAll() ([]*todoModels.Todo, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}

	todos := make([]*todoModels.Todo, 0, len(m.todos))
	for _, todo := range m.todos {
		todos = append(todos, todo)
	}
	return todos, nil
}

func (m *MockTodoService) UpdateOne(todo *todoModels.Todo) error {
	if m.updateErr != nil {
		return m.updateErr
	}

	if _, exists := m.todos[todo.ID]; !exists {
		return errors.New("todo not found")
	}

	m.todos[todo.ID] = todo
	return nil
}

func (m *MockTodoService) DeleteOne(id int) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}

	if _, exists := m.todos[id]; !exists {
		return errors.New("todo not found")
	}

	delete(m.todos, id)
	return nil
}

func TestCreateTodo_Success(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	todoJSON := `{
		"title": "Test Todo",
		"description": "Test Description",
		"completed": false
	}`

	req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(todoJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateToDo(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("CreateToDo() status = %d, want %d", w.Code, http.StatusCreated)
	}

	var response todoModels.Todo
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.ID == 0 {
		t.Error("CreateToDo() returned todo with ID = 0, want non-zero ID")
	}

	if response.Title != "Test Todo" {
		t.Errorf("CreateToDo() title = %v, want 'Test Todo'", response.Title)
	}
}

func TestCreateTodo_InvalidJSON(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	invalidJSON := `{invalid json}`

	req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(invalidJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateToDo(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CreateToDo() status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	if !strings.Contains(w.Body.String(), "Invalid JSON") {
		t.Errorf("CreateToDo() body = %v, want 'Invalid JSON'", w.Body.String())
	}
}

func TestCreateTodo_EmptyTitle(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	todoJSON := `{
		"title": "",
		"description": "Test Description",
		"completed": false
	}`

	req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(todoJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateToDo(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CreateToDo() status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	if !strings.Contains(w.Body.String(), "Title is required") {
		t.Errorf("CreateToDo() body = %v, want 'Title is required'", w.Body.String())
	}
}

func TestGetAllTodos_Success(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	todo1 := &todoModels.Todo{
		ID:          1,
		Title:       "Todo 1",
		Description: "Description 1",
		Completed:   false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	todo2 := &todoModels.Todo{
		ID:          2,
		Title:       "Todo 2",
		Description: "Description 2",
		Completed:   true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockService.todos[1] = todo1
	mockService.todos[2] = todo2

	req := httptest.NewRequest(http.MethodGet, "/todos", nil)
	w := httptest.NewRecorder()

	handler.GetAllTodos(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GetAllTodos() status = %d, want %d", w.Code, http.StatusOK)
	}

	var response []*todoModels.Todo
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(response) != 2 {
		t.Errorf("GetAllTodos() returned %d todos, want 2", len(response))
	}
}

func TestGetTodo_Success(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	todo := &todoModels.Todo{
		ID:          1,
		Title:       "Test Todo",
		Description: "Test Description",
		Completed:   false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockService.todos[1] = todo

	req := httptest.NewRequest(http.MethodGet, "/todos/1", nil)
	req.SetPathValue("id", "1")
	w := httptest.NewRecorder()

	handler.GetTodoById(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GetTodoById() status = %d, want %d", w.Code, http.StatusOK)
	}

	var response todoModels.Todo
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.ID != 1 {
		t.Errorf("GetTodoById() id = %d, want 1", response.ID)
	}

	if response.Title != "Test Todo" {
		t.Errorf("GetTodoById() title = %v, want 'Test Todo'", response.Title)
	}
}

func TestGetTodo_NotFound(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/todos/99999", nil)
	req.SetPathValue("id", "99999")
	w := httptest.NewRecorder()

	handler.GetTodoById(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("GetTodoById() status = %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestGetTodo_InvalidID(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/todos/invalid", nil)
	req.SetPathValue("id", "invalid")
	w := httptest.NewRecorder()

	handler.GetTodoById(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("GetTodoById() status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	if !strings.Contains(w.Body.String(), "Invalid ID") {
		t.Errorf("GetTodoById() body = %v, want 'Invalid ID'", w.Body.String())
	}
}

func TestUpdateTodo_Success(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	originalTodo := &todoModels.Todo{
		ID:          1,
		Title:       "Original Title",
		Description: "Original Description",
		Completed:   false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockService.todos[1] = originalTodo

	updateJSON := `{
		"title": "Updated Title",
		"description": "Updated Description",
		"completed": true
	}`

	req := httptest.NewRequest(http.MethodPut, "/todos/1", bytes.NewBufferString(updateJSON))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", "1")
	w := httptest.NewRecorder()

	handler.UpdateTodo(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("UpdateTodo() status = %d, want %d", w.Code, http.StatusOK)
	}

	var response todoModels.Todo
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.Title != "Updated Title" {
		t.Errorf("UpdateTodo() title = %v, want 'Updated Title'", response.Title)
	}

	if response.Completed != true {
		t.Errorf("UpdateTodo() completed = %v, want true", response.Completed)
	}
}

func TestUpdateTodo_EmptyTitle(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	originalTodo := &todoModels.Todo{
		ID:          1,
		Title:       "Original Title",
		Description: "Original Description",
		Completed:   false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockService.todos[1] = originalTodo

	updateJSON := `{
		"title": "",
		"description": "Updated Description",
		"completed": true
	}`

	req := httptest.NewRequest(http.MethodPut, "/todos/1", bytes.NewBufferString(updateJSON))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", "1")
	w := httptest.NewRecorder()

	handler.UpdateTodo(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("UpdateTodo() status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	if !strings.Contains(w.Body.String(), "Title is required") {
		t.Errorf("UpdateTodo() body = %v, want 'Title is required'", w.Body.String())
	}
}

func TestDeleteTodo_Success(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	todo := &todoModels.Todo{
		ID:          1,
		Title:       "Todo to Delete",
		Description: "Test Description",
		Completed:   false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockService.todos[1] = todo

	req := httptest.NewRequest(http.MethodDelete, "/todos/1", nil)
	req.SetPathValue("id", "1")
	w := httptest.NewRecorder()

	handler.DeleteTodo(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("DeleteTodo() status = %d, want %d", w.Code, http.StatusNoContent)
	}

	if w.Body.Len() != 0 {
		t.Errorf("DeleteTodo() body length = %d, want 0", w.Body.Len())
	}
}

func TestDeleteTodo_NotFound(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	req := httptest.NewRequest(http.MethodDelete, "/todos/99999", nil)
	req.SetPathValue("id", "99999")
	w := httptest.NewRecorder()

	handler.DeleteTodo(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("DeleteTodo() status = %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestDeleteTodo_InvalidID(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	req := httptest.NewRequest(http.MethodDelete, "/todos/invalid", nil)
	req.SetPathValue("id", "invalid")
	w := httptest.NewRecorder()

	handler.DeleteTodo(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("DeleteTodo() status = %d, want %d", w.Code, http.StatusBadRequest)
	}

	if !strings.Contains(w.Body.String(), "Invalid ID") {
		t.Errorf("DeleteTodo() body = %v, want 'Invalid ID'", w.Body.String())
	}
}

func TestCreateTodo_InvalidContentType(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	todoJSON := `{
		"title": "Test Todo",
		"description": "Test Description",
		"completed": false
	}`

	req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(todoJSON))
	req.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()

	handler.CreateToDo(w, req)

	if w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("CreateToDo() status = %d, want %d", w.Code, http.StatusUnsupportedMediaType)
	}
}

func TestUpdateTodo_InvalidContentType(t *testing.T) {
	mockService := NewMockTodoService()
	handler := NewTodoHandler(mockService)

	updateJSON := `{
		"title": "Updated Title",
		"description": "Updated Description",
		"completed": true
	}`

	req := httptest.NewRequest(http.MethodPut, "/todos/1", bytes.NewBufferString(updateJSON))
	req.Header.Set("Content-Type", "text/plain")
	req.SetPathValue("id", "1")
	w := httptest.NewRecorder()

	handler.UpdateTodo(w, req)

	if w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("UpdateTodo() status = %d, want %d", w.Code, http.StatusUnsupportedMediaType)
	}
}
