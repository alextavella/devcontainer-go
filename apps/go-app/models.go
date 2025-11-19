package main

import (
	"database/sql"
	"fmt"
	"time"
)

type Todo struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TodoService struct {
	db *sql.DB
}

func NewTodoService(db *sql.DB) *TodoService {
	return &TodoService{db: db}
}

func (s *TodoService) CreateTodo(title, description string) (*Todo, error) {
	query := `INSERT INTO todos (title, description) VALUES ($1, $2) RETURNING id, title, description, completed, created_at, updated_at`

	var todo Todo
	err := s.db.QueryRow(query, title, description).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func (s *TodoService) GetTodos(completed *bool) ([]Todo, error) {
	var query string
	var rows *sql.Rows
	var err error

	if completed == nil {
		query = `SELECT id, title, description, completed, created_at, updated_at FROM todos ORDER BY created_at DESC`
		rows, err = s.db.Query(query)
	} else {
		query = `SELECT id, title, description, completed, created_at, updated_at FROM todos WHERE completed = $1 ORDER BY created_at DESC`
		rows, err = s.db.Query(query, *completed)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var todo Todo
		err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Description,
			&todo.Completed,
			&todo.CreatedAt,
			&todo.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}

	return todos, rows.Err()
}

func (s *TodoService) GetTodoByID(id int) (*Todo, error) {
	query := `SELECT id, title, description, completed, created_at, updated_at FROM todos WHERE id = $1`

	var todo Todo
	err := s.db.QueryRow(query, id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func (s *TodoService) UpdateTodo(id int, title, description *string, completed *bool) (*Todo, error) {
	// Build dynamic update query
	updates := []string{}
	args := []interface{}{}
	argPos := 1

	if title != nil {
		updates = append(updates, fmt.Sprintf("title = $%d", argPos))
		args = append(args, *title)
		argPos++
	}

	if description != nil {
		updates = append(updates, fmt.Sprintf("description = $%d", argPos))
		args = append(args, *description)
		argPos++
	}

	if completed != nil {
		updates = append(updates, fmt.Sprintf("completed = $%d", argPos))
		args = append(args, *completed)
		argPos++
	}

	if len(updates) == 0 {
		return s.GetTodoByID(id)
	}

	args = append(args, id)
	query := `UPDATE todos SET ` + updates[0]
	for i := 1; i < len(updates); i++ {
		query += ", " + updates[i]
	}
	query += fmt.Sprintf(` WHERE id = $%d RETURNING id, title, description, completed, created_at, updated_at`, argPos)

	var todo Todo
	err := s.db.QueryRow(query, args...).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func (s *TodoService) DeleteTodo(id int) error {
	query := `DELETE FROM todos WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}
