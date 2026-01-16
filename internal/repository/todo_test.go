package todoRepository

import (
	"database/sql"
	"petGoProject/internal/config"
	database "petGoProject/internal/dataBase"
	todoModels "petGoProject/internal/models"
	"strings"
	"testing"
	"time"
)

func setupTestDB(t *testing.T) *sql.DB {
	cfg := &config.Config{
		DBHost:     "localhost",
		DBPort:     "5432",
		DBUser:     "postgres",
		DBPassword: "postgres123",
		DBName:     "todos_test",
	}

	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	return db
}

func TestCreate(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTodoRepository(db)

	t.Cleanup(func() {
		_, err := db.Exec("DELETE FROM todos")
		if err != nil {
			t.Logf("Cleanup error: %v", err)
		}
	})

	todo := &todoModels.Todo{
		Title:       "Test Todo",
		Description: "Test Description",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	createdTodo, err := repo.Create(todo)
	if err != nil {
		t.Fatalf("Failed to create todo: %v", err)
	}

	if createdTodo.ID == 0 {
		t.Fatalf("Created todo ID is 0")
	}

	if createdTodo.Title != "Test Todo" {
		t.Errorf("Create() title = %v, want 'Test Todo'", createdTodo.Title)
	}
}

func TestGetByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTodoRepository(db)

	_, err := repo.GetByID(999999999999)

	if err == nil {
		t.Error("GetByID() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("GetByID() error = %v, want 'not found'", err)
	}
	if !strings.Contains(err.Error(), "failed to get todo") {
		t.Errorf("GetByID() error = %v, want 'failed to get todo'", err)
	}
}

func TestGetByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTodoRepository(db)

	t.Cleanup(func() {
		_, err := db.Exec("DELETE FROM todos")
		if err != nil {
			t.Logf("Cleanup error: %v", err)
		}
	})

	todo := &todoModels.Todo{
		Title:       "Test Get by Id",
		Description: "Test Description",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	createdTodo, err := repo.Create(todo)
	if err != nil {
		t.Fatalf("Failed to create todo: %v", err)
	}

	getTodo, err := repo.GetByID(createdTodo.ID)
	if err != nil {
		t.Fatalf("Failed to get todo: %v", err)
	}

	if getTodo.ID != createdTodo.ID {
		t.Errorf("GetByID() id = %v, want %v", getTodo.ID, createdTodo.ID)
	}

	if getTodo.Title != createdTodo.Title {
		t.Errorf("GetByID() title = %v, want %v", getTodo.Title, createdTodo.Title)
	}
}

func TestGetAll(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTodoRepository(db)

	t.Cleanup(func() {
		_, err := db.Exec("DELETE FROM todos")
		if err != nil {
			t.Logf("Cleanup error: %v", err)
		}
	})

	todo := &todoModels.Todo{
		Title:       "Test Get all 1",
		Description: "Test Description",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	todo2 := &todoModels.Todo{
		Title:       "Test Get by all 2",
		Description: "Test Description",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err := repo.Create(todo)
	if err != nil {
		t.Fatalf("Failed to create todo 1: %v", err)
	}

	_, err = repo.Create(todo2)
	if err != nil {
		t.Fatalf("Failed to create todo 2: %v", err)
	}

	getTodo, err := repo.GetAll()
	if err != nil {
		t.Fatalf("Failed to get all todos: %v", err)
	}

	if len(getTodo) < 2 {
		t.Fatalf("GetAll() returned %d todos, want at least 2", len(getTodo))
	}

	found1 := false
	found2 := false
	for _, todo := range getTodo {
		if todo.ID == 0 {
			t.Fatalf("Todo ID is 0")
		}
		if todo.Title == "" {
			t.Fatalf("Todo title is empty")
		}
		if todo.Title == "Test Get all 1" {
			found1 = true
		}
		if todo.Title == "Test Get by all 2" {
			found2 = true
		}
	}

	if !found1 {
		t.Error("GetAll() did not return todo with title 'Test Get all 1'")
	}
	if !found2 {
		t.Error("GetAll() did not return todo with title 'Test Get by all 2'")
	}
}

func TestUpdate(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTodoRepository(db)

	t.Cleanup(func() {
		_, err := db.Exec("DELETE FROM todos")
		if err != nil {
			t.Logf("Cleanup error: %v", err)
		}
	})

	todo := &todoModels.Todo{
		Title:       "Original Title",
		Description: "Original Description",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	createdTodo, err := repo.Create(todo)
	if err != nil {
		t.Fatalf("Failed to create todo: %v", err)
	}

	if createdTodo.ID == 0 {
		t.Fatalf("Created todo ID is 0")
	}

	updateTodo := &todoModels.Todo{
		ID:          createdTodo.ID,
		Title:       "Updated Title",
		Description: "Updated Description",
		Completed:   true,
		DeadLine:    nil,
	}

	err = repo.UpdateOne(updateTodo)
	if err != nil {
		t.Fatalf("Failed to update todo: %v", err)
	}

	updatedTodo, err := repo.GetByID(createdTodo.ID)
	if err != nil {
		t.Fatalf("Failed to get updated todo: %v", err)
	}

	if updatedTodo.Title != "Updated Title" {
		t.Errorf("Update() title = %v, want 'Updated Title'", updatedTodo.Title)
	}

	if updatedTodo.Description != "Updated Description" {
		t.Errorf("Update() description = %v, want 'Updated Description'", updatedTodo.Description)
	}

	if updatedTodo.Completed != true {
		t.Errorf("Update() completed = %v, want true", updatedTodo.Completed)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTodoRepository(db)

	updateTodo := &todoModels.Todo{
		ID:          999999999999,
		Title:       "Updated Title",
		Description: "Updated Description",
		Completed:   true,
		DeadLine:    nil,
	}

	err := repo.UpdateOne(updateTodo)
	if err == nil {
		t.Error("UpdateOne() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("UpdateOne() error = %v, want 'not found'", err)
	}
}

func TestDelete(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTodoRepository(db)

	t.Cleanup(func() {
		_, err := db.Exec("DELETE FROM todos")
		if err != nil {
			t.Logf("Cleanup error: %v", err)
		}
	})

	todo := &todoModels.Todo{
		Title:       "Todo to Delete",
		Description: "Test Description",
		Completed:   false,
		DeadLine:    nil,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	createdTodo, err := repo.Create(todo)
	if err != nil {
		t.Fatalf("Failed to create todo: %v", err)
	}

	if createdTodo.ID == 0 {
		t.Fatalf("Created todo ID is 0")
	}

	err = repo.DeleteOne(createdTodo.ID)
	if err != nil {
		t.Fatalf("Failed to delete todo: %v", err)
	}

	_, err = repo.GetByID(createdTodo.ID)
	if err == nil {
		t.Error("GetByID() after delete returned no error, want error")
	}

	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("GetByID() after delete error = %v, want 'not found'", err)
	}
}

func TestDelete_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewTodoRepository(db)

	err := repo.DeleteOne(999999999999)
	if err == nil {
		t.Error("DeleteOne() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("DeleteOne() error = %v, want 'not found'", err)
	}
}
