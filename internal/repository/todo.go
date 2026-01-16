package todoRepository

import (
	"database/sql"
	"errors"
	"fmt"
	todoModels "petGoProject/internal/models"
)

type TodoRepository struct {
	db *sql.DB
}

func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{db: db}
}

func (r *TodoRepository) Create(todo *todoModels.Todo) (*todoModels.Todo, error) {
	query := `
	INSERT INTO todos (title, description, completed, deadline, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id
`

	err := r.db.QueryRow(
		query,
		todo.Title,
		todo.Description,
		todo.Completed,
		todo.DeadLine,
		todo.CreatedAt,
		todo.UpdatedAt,
	).Scan(&todo.ID)

	if err != nil {
		return nil, err
	}

	return todo, nil
}

func (r *TodoRepository) GetByID(id int) (*todoModels.Todo, error) {
	query := `
	SELECT id, title, description, completed, deadline, created_at, updated_at
	FROM todos
	WHERE id = $1
`

	todo := &todoModels.Todo{}

	err := r.db.QueryRow(query, id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.Completed,
		&todo.DeadLine,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("todo not found: %v", err)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get todo: %v", err)
	}

	return todo, nil
}

func (r *TodoRepository) GetAll() ([]*todoModels.Todo, error) {
	query := `
	SELECT id, title, description, completed, deadline, created_at, updated_at
	FROM todos
	ORDER BY id
`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query todos: %v", err)
	}
	defer rows.Close()

	var todos []*todoModels.Todo

	for rows.Next() {
		todo := &todoModels.Todo{}

		err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Description,
			&todo.Completed,
			&todo.DeadLine,
			&todo.CreatedAt,
			&todo.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan todo: %v", err)
		}

		todos = append(todos, todo)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	return todos, nil
}

func (r *TodoRepository) UpdateOne(todo *todoModels.Todo) error {
	query := `
		UPDATE todos 
		SET title = $1, description = $2, completed = $3, deadline = $4, updated_at = NOW()
		WHERE id = $5
	`
	result, err := r.db.Exec(
		query,
		todo.Title,
		todo.Description,
		todo.Completed,
		todo.DeadLine,
		todo.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update todo: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("todo not found")
	}

	return nil
}

func (r *TodoRepository) DeleteOne(id int) error {
	query := `DELETE FROM todos WHERE id = $1`
	result, err := r.db.Exec(
		query,
		id,
	)

	if err != nil {
		return fmt.Errorf("failed to delete todo: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("todo not found")
	}

	return nil
}
