package sqlite

import (
	"database/sql"
	"fmt"

	"url-short/internal/storage"

	"github.com/mattn/go-sqlite3"
)

type Project struct {
	ID   int
	Name string
}

type Task struct {
	ID        int
	ProjectID int
	Title     string
	Completed bool
}

type Storage struct {
	db *sql.DB
}

func New(storagePath string) (*Storage, error) {
	const op = "storage.sqlite.New"

	db, err := sql.Open("sqlite3", storagePath)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to open database: %w", op, err)
	}
	// тест без этой строки не проходит
	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		return nil, fmt.Errorf("%s: failed to enable foreign keys: %w", op, err)
	}

	createProjectsStmt := `
	CREATE TABLE IF NOT EXISTS projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE
	);`
	if _, err := db.Exec(createProjectsStmt); err != nil {
		return nil, fmt.Errorf("%s: failed to create projects table: %w", op, err)
	}

	createTasksStmt := `
	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		completed BOOLEAN NOT NULL DEFAULT 0,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
	);`
	if _, err := db.Exec(createTasksStmt); err != nil {
		return nil, fmt.Errorf("%s: failed to create tasks table: %w", op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) CreateProject(name string) (int, error) {
	const op = "storage.sqlite.createProject"

	result, err := s.db.Exec(`INSERT INTO projects (name) VALUES (?);`, name)
	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok && sqliteErr.Code == 19 {
			return 0, storage.ErrExists
		}
		return 0, fmt.Errorf("%s: failed to insert project: %w", op, err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: failed to get last insert id: %w", op, err)
	}

	return int(id), nil
}

func (s *Storage) GetAllProjects() ([]Project, error) {
	const op = "storage.sqlite.getAllProjects"

	query := "SELECT id, name FROM projects"
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to query projects: %w", op, err)
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return nil, fmt.Errorf("%s: failed to scan project row: %w", op, err)
		}
		projects = append(projects, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: row iteration error: %w", op, err)
	}

	return projects, nil
}

func (s *Storage) GetProjectByID(id int) (*Project, error) {
	const op = "storage.sqlite.getProjectByID"

	query := "SELECT id, name FROM projects WHERE id = ?"
	row := s.db.QueryRow(query, id)

	var p Project
	if err := row.Scan(&p.ID, &p.Name); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("%s: failed to scan project row: %w", op, err)
	}

	return &p, nil
}

func (s *Storage) DeleteProject(id int) error {
	const op = "storage.sqlite.deleteProject"
	query := "DELETE FROM projects WHERE id = ?"

	_, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("%s: failed to delete project: %w", op, err)
	}

	return nil
}

func (s *Storage) CreateTask(projectID int, title string) (int, error) {
	const op = "storage.sqlite.createTask"

	result, err := s.db.Exec(`INSERT INTO tasks (project_id, title) VALUES (?, ?);`, projectID, title)
	if err != nil {
		return 0, fmt.Errorf("%s: failed to insert task: %w", op, err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: failed to get last insert id: %w", op, err)
	}

	return int(id), nil
}

func (s *Storage) GetTask(taskID int) (*Task, error) {
	const op = "storage.sqlite.getTask"

	query := "SELECT id, project_id, title, completed FROM tasks WHERE id = ?"
	row := s.db.QueryRow(query, taskID)

	var t Task
	if err := row.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Completed); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("%s: failed to scan task row: %w", op, err)
	}

	return &t, nil
}

func (s *Storage) DeleteTask(taskID int) error {
	const op = "storage.sqlite.deleteTask"
	query := "DELETE FROM tasks WHERE id = ?"

	_, err := s.db.Exec(query, taskID)
	if err != nil {
		return fmt.Errorf("%s: failed to delete task: %w", op, err)
	}

	return nil
}

func (s *Storage) CompleteTask(taskID int) error {
	const op = "storage.sqlite.completeTask"

	query := "UPDATE tasks SET completed = 1 WHERE id = ?"

	_, err := s.db.Exec(query, taskID)
	if err != nil {
		return fmt.Errorf("%s: failed to complete task: %w", op, err)
	}

	return nil
}
