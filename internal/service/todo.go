package todoService

import (
	"errors"
	"fmt"
	"time"

	todoModels "petGoProject/internal/models"
)

type TodoRepositoryInterface interface {
	Create(todo *todoModels.Todo) (*todoModels.Todo, error)
	GetByID(id int) (*todoModels.Todo, error)
	GetAll() ([]*todoModels.Todo, error)
	UpdateOne(todo *todoModels.Todo) error
	DeleteOne(id int) error
}

type TodoService struct {
	repo TodoRepositoryInterface
}

func NewTodoService(repo TodoRepositoryInterface) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) Create(todo *todoModels.Todo) (*todoModels.Todo, error) {
	if todo.Title == "" {
		return nil, errors.New("title is required")
	}

	if todo.CreatedAt.IsZero() {
		todo.CreatedAt = time.Now()
	}
	if todo.UpdatedAt.IsZero() {
		todo.UpdatedAt = time.Now()
	}

	_, err := s.repo.Create(todo)
	if err != nil {
		return nil, fmt.Errorf("failed to create todo: %v", err)
	}

	return todo, nil
}

func (s *TodoService) GetByID(id int) (*todoModels.Todo, error) {
	result, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo: %v", err)
	}

	return result, nil
}

func (s *TodoService) GetAll() ([]*todoModels.Todo, error) {
	result, err := s.repo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("failed to get all todos: %v", err)
	}

	return result, nil
}

func (s *TodoService) UpdateOne(todo *todoModels.Todo) error {
	if todo.Title == "" {
		return errors.New("title is required")
	}

	todo.UpdatedAt = time.Now()
	err := s.repo.UpdateOne(todo)
	if err != nil {
		return fmt.Errorf("failed to update todo: %v", err)
	}

	return nil
}

func (s *TodoService) DeleteOne(id int) error {
	err := s.repo.DeleteOne(id)
	if err != nil {
		return fmt.Errorf("failed to delete todo: %v", err)
	}

	return nil
}
