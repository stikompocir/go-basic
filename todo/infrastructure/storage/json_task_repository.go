package storage

import (
	"fmt"

	"todo/domain"
)

// JSONTaskRepository implements the domain.TaskRepository interface using a JSON file.
type JSONTaskRepository struct {
	filePath string
}

// NewJSONTaskRepository creates a new JSONTaskRepository.
func NewJSONTaskRepository(filePath string) *JSONTaskRepository {
	return &JSONTaskRepository{
		filePath: filePath,
	}
}

// GetAll reads all tasks from the JSON file.
func (r *JSONTaskRepository) GetAll() ([]domain.Task, error) {
	tasks, err := ReadFromFile[[]domain.Task](r.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read tasks from file: %w", err)
	}
	return tasks, nil
}

// GetByID finds a task by its ID.
func (r *JSONTaskRepository) GetByID(id domain.ID) (*domain.Task, error) {
	tasks, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	for i, task := range tasks {
		if task.ID == id {
			return &tasks[i], nil
		}
	}

	return nil, domain.ErrTaskNotFound
}

// Create adds a new task to the JSON file.
func (r *JSONTaskRepository) Create(task *domain.Task) error {
	tasks, err := r.GetAll()
	if err != nil {
		return err
	}

	tasks = append(tasks, *task)

	return WriteToFile(r.filePath, tasks)
}

// Update modifies an existing task in the JSON file.
func (r *JSONTaskRepository) Update(task *domain.Task) error {
	tasks, err := r.GetAll()
	if err != nil {
		return err
	}

	for i, t := range tasks {
		if t.ID == task.ID {
			tasks[i] = *task
			return WriteToFile(r.filePath, tasks)
		}
	}

	return domain.ErrTaskNotFound
}

// Delete removes a task from the JSON file.
func (r *JSONTaskRepository) Delete(id domain.ID) error {
	tasks, err := r.GetAll()
	if err != nil {
		return err
	}

	for i, t := range tasks {
		if t.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return WriteToFile(r.filePath, tasks)
		}
	}

	return domain.ErrTaskNotFound
}
