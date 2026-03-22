package repository

import (
	"database/sql"
	"fmt"
	"task-manager/internal/model"
	"time"

	"github.com/lib/pq"
)

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

// --- CREATE ---
func (r *TaskRepository) Create(t *model.Task) error {
	query := `
		INSERT INTO tasks (title, description, status, priority, tags, deadline)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`

	return r.db.QueryRow(
		query,
		t.Title,
		t.Description,
		t.Status,
		t.Priority,
		pq.Array(t.Tags),
		t.Deadline,
	).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)
}

// --- GET BY ID ---
func (r *TaskRepository) GetByID(id int) (*model.Task, error) {
	query := `
		SELECT id, title, description, status, priority, tags, deadline, created_at, updated_at
		FROM tasks WHERE id = $1`

	t := &model.Task{}
	err := r.db.QueryRow(query, id).Scan(
		&t.ID,
		&t.Title,
		&t.Description,
		&t.Status,
		&t.Priority,
		pq.Array(&t.Tags),
		&t.Deadline,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("task %d not found", id)
	}
	return t, err
}

// --- GET ALL с фильтрами ---
func (r *TaskRepository) GetAll(f model.Filter) ([]model.Task, error) {
	query := `
		SELECT id, title, description, status, priority, tags, deadline, created_at, updated_at
		FROM tasks
		WHERE 1=1`

	args := []any{}
	i := 1

	if f.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", i)
		args = append(args, f.Status)
		i++
	}

	if f.Priority != "" {
		query += fmt.Sprintf(" AND priority = $%d", i)
		args = append(args, f.Priority)
		i++
	}

	if f.Tag != "" {
		query += fmt.Sprintf(" AND $%d = ANY(tags)", i)
		args = append(args, f.Tag)
		i++
	}

	if f.Search != "" {
		query += fmt.Sprintf(" AND title ILIKE $%d", i)
		args = append(args, "%"+f.Search+"%")
		i++
	}

	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []model.Task
	for rows.Next() {
		var t model.Task
		err := rows.Scan(
			&t.ID,
			&t.Title,
			&t.Description,
			&t.Status,
			&t.Priority,
			pq.Array(&t.Tags),
			&t.Deadline,
			&t.CreatedAt,
			&t.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// --- UPDATE ---
func (r *TaskRepository) Update(t *model.Task) error {
	query := `
		UPDATE tasks
		SET title=$1, description=$2, status=$3, priority=$4, tags=$5, deadline=$6, updated_at=$7
		WHERE id=$8`

	_, err := r.db.Exec(
		query,
		t.Title,
		t.Description,
		t.Status,
		t.Priority,
		pq.Array(t.Tags),
		t.Deadline,
		time.Now(),
		t.ID,
	)
	return err
}

// --- DELETE ---
func (r *TaskRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM tasks WHERE id = $1`, id)
	return err
}
