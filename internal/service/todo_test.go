package todoService

import (
	"errors"
	todoModels "petGoProject/internal/models"
	"strings"
	"testing"
	"time"
)

type MockTodoRepository struct {
	todos      map[int]*todoModels.Todo
	nextID     int
	createErr  error
	getByIDErr error
	getAllErr  error
	updateErr  error
	deleteErr  error
}

func NewMockTodoRepository() *MockTodoRepository {
	return &MockTodoRepository{
		todos:  make(map[int]*todoModels.Todo),
		nextID: 1,
	}
}

func (m *MockTodoRepository) Create(todo *todoModels.Todo) (*todoModels.Todo, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}

	todo.ID = m.nextID
	m.nextID++
	m.todos[todo.ID] = todo
	return todo, nil
}

func (m *MockTodoRepository) GetByID(id int) (*todoModels.Todo, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}

	todo, exists := m.todos[id]
	if !exists {
		return nil, errors.New("todo not found")
	}
	return todo, nil
}

func (m *MockTodoRepository) GetAll() ([]*todoModels.Todo, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}

	todos := make([]*todoModels.Todo, 0, len(m.todos))
	for _, todo := range m.todos {
		todos = append(todos, todo)
	}
	return todos, nil
}

func (m *MockTodoRepository) UpdateOne(todo *todoModels.Todo) error {
	if m.updateErr != nil {
		return m.updateErr
	}

	if _, exists := m.todos[todo.ID]; !exists {
		return errors.New("todo not found")
	}

	m.todos[todo.ID] = todo
	return nil
}

func (m *MockTodoRepository) DeleteOne(id int) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}

	if _, exists := m.todos[id]; !exists {
		return errors.New("todo not found")
	}

	delete(m.todos, id)
	return nil
}

func TestCreate_Success(t *testing.T) {
	mockRepo := NewMockTodoRepository()
	service := NewTodoService(mockRepo)

	todo := &todoModels.Todo{
		Title:       "Test Todo",
		Description: "Test Description",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	createdTodo, err := service.Create(todo)
	if err != nil {
		t.Fatalf("Create() error = %v, want nil", err)
	}

	if createdTodo.ID == 0 {
		t.Error("Create() returned todo with ID = 0, want not null ID")
	}

	if createdTodo.Title != "Test Todo" {
		t.Errorf("Create() title = %v, want 'Test Todo'", createdTodo.Title)
	}

	if createdTodo.CreatedAt.IsZero() {
		t.Error("Create() CreatedAt is zero, want not null time")
	}

	if createdTodo.UpdatedAt.IsZero() {
		t.Error("Create() UpdatedAt is zero, want not null time")
	}
}

func TestCreate_EmptyTitle(t *testing.T) {
	mockRepo := NewMockTodoRepository()
	service := NewTodoService(mockRepo)

	todo := &todoModels.Todo{
		Title:       "",
		Description: "Test Description",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err := service.Create(todo)
	if err == nil {
		t.Error("Create() error = nil, want error for empty title")
	}

	if err.Error() != "title is required" {
		t.Errorf("Create() error = %v, want 'title is required'", err)
	}
}

func TestGetByID_Success(t *testing.T) {
	mockRepo := NewMockTodoRepository()
	service := NewTodoService(mockRepo)

	todo := &todoModels.Todo{
		Title:       "Test Todo",
		Description: "Test Description",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	createdTodo, err := service.Create(todo)
	if err != nil {
		t.Fatalf("Failed to create todo: %v", err)
	}

	result, err := service.GetByID(createdTodo.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v, want nil", err)
	}

	if result.ID != createdTodo.ID {
		t.Errorf("GetByID() id = %v, want %v", result.ID, createdTodo.ID)
	}

	if result.Title != "Test Todo" {
		t.Errorf("GetByID() title = %v, want 'Test Todo'", result.Title)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	mockRepo := NewMockTodoRepository()
	service := NewTodoService(mockRepo)

	_, err := service.GetByID(99999)
	if err == nil {
		t.Error("GetByID() error = nil, want error")
	}

	if !errors.Is(err, errors.New("todo not found")) && !strings.Contains(err.Error(), "not found") {
		t.Errorf("GetByID() error = %v, want 'not found'", err)
	}
}

func TestGetAll_Success(t *testing.T) {
	mockRepo := NewMockTodoRepository()
	service := NewTodoService(mockRepo)

	todo1 := &todoModels.Todo{
		Title:       "Todo 1",
		Description: "Description 1",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	todo2 := &todoModels.Todo{
		Title:       "Todo 2",
		Description: "Description 2",
		Completed:   true,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err := service.Create(todo1)
	if err != nil {
		t.Fatalf("Failed to create todo1: %v", err)
	}

	_, err = service.Create(todo2)
	if err != nil {
		t.Fatalf("Failed to create todo2: %v", err)
	}

	todos, err := service.GetAll()
	if err != nil {
		t.Fatalf("GetAll() error = %v, want nil", err)
	}

	if len(todos) != 2 {
		t.Errorf("GetAll() returned %d todos, want 2", len(todos))
	}
}

func TestUpdate_Success(t *testing.T) {
	mockRepo := NewMockTodoRepository()
	service := NewTodoService(mockRepo)

	todo := &todoModels.Todo{
		Title:       "Original Title",
		Description: "Original Description",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	createdTodo, err := service.Create(todo)
	if err != nil {
		t.Fatalf("Failed to create todo: %v", err)
	}

	updateTodo := &todoModels.Todo{
		ID:          createdTodo.ID,
		Title:       "Updated Title",
		Description: "Updated Description",
		Completed:   true,
		DeadLine:    nil,
	}

	err = service.UpdateOne(updateTodo)
	if err != nil {
		t.Fatalf("UpdateOne() error = %v, want nil", err)
	}

	updatedTodo, err := service.GetByID(createdTodo.ID)
	if err != nil {
		t.Fatalf("Failed to get updated todo: %v", err)
	}

	if updatedTodo.Title != "Updated Title" {
		t.Errorf("UpdateOne() title = %v, want 'Updated Title'", updatedTodo.Title)
	}

	if updatedTodo.Completed != true {
		t.Errorf("UpdateOne() completed = %v, want true", updatedTodo.Completed)
	}
}

func TestUpdate_EmptyTitle(t *testing.T) {
	mockRepo := NewMockTodoRepository()
	service := NewTodoService(mockRepo)

	todo := &todoModels.Todo{
		Title:       "Original Title",
		Description: "Original Description",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	createdTodo, err := service.Create(todo)
	if err != nil {
		t.Fatalf("Failed to create todo: %v", err)
	}

	updateTodo := &todoModels.Todo{
		ID:          createdTodo.ID,
		Title:       "",
		Description: "Updated Description",
		Completed:   true,
		DeadLine:    nil,
	}

	err = service.UpdateOne(updateTodo)
	if err == nil {
		t.Error("UpdateOne() error = nil, want error for empty title")
	}

	if err.Error() != "title is required" {
		t.Errorf("UpdateOne() error = %v, want 'title is required'", err)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	mockRepo := NewMockTodoRepository()
	service := NewTodoService(mockRepo)

	updateTodo := &todoModels.Todo{
		ID:          99999,
		Title:       "Updated Title",
		Description: "Updated Description",
		Completed:   true,
		DeadLine:    nil,
	}

	err := service.UpdateOne(updateTodo)
	if err == nil {
		t.Error("UpdateOne() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("UpdateOne() error = %v, want 'not found'", err)
	}
}

func TestDelete_Success(t *testing.T) {
	mockRepo := NewMockTodoRepository()
	service := NewTodoService(mockRepo)

	todo := &todoModels.Todo{
		Title:       "Todo to Delete",
		Description: "Test Description",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	createdTodo, err := service.Create(todo)
	if err != nil {
		t.Fatalf("Failed to create todo: %v", err)
	}

	err = service.DeleteOne(createdTodo.ID)
	if err != nil {
		t.Fatalf("DeleteOne() error = %v, want nil", err)
	}

	_, err = service.GetByID(createdTodo.ID)
	if err == nil {
		t.Error("GetByID() after delete returned no error, want error")
	}
}

func TestDelete_NotFound(t *testing.T) {
	mockRepo := NewMockTodoRepository()
	service := NewTodoService(mockRepo)

	err := service.DeleteOne(99999)
	if err == nil {
		t.Error("DeleteOne() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("DeleteOne() error = %v, want 'not found'", err)
	}
}
