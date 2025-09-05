package usecase

import (
	
	"fmt"
	"sort"
	"strings"
	"time"

	"todo/domain"
)



// TaskService provides operations on tasks.
type TaskService struct {
	repo domain.TaskRepository
}

// NewTaskService creates a new task service.
func NewTaskService(repo domain.TaskRepository) *TaskService {
	return &TaskService{
		repo: repo,
	}
}

// AddTask creates a new task and saves it.
func (s *TaskService) AddTask(description string, categories []string, priority int, deadline *time.Time, recurring string) (domain.Task, error) {
	tasks, err := s.repo.GetAll()
	if err != nil {
		return domain.Task{}, err
	}

	highestID := domain.ID(0)
	for _, t := range tasks {
		if t.ID > highestID {
			highestID = t.ID
		}
	}
	nextID := highestID + 1

	newTask := domain.Task{
		ID:          nextID,
		Description: description,
		Completed:   false,
		CreatedAt:   time.Now(),
		Categories:  categories,
		Priority:    priority,
		Deadline:    deadline,
		Recurring:   recurring,
		ParentID:    0, // This is a new task, so no parent
	}

	if recurring != "" {
		if deadline != nil {
			newTask.NextDueDate = deadline
		} else {
			now := time.Now()
			newTask.NextDueDate = &now
		}
	}

	if err := s.repo.Create(&newTask); err != nil {
		return domain.Task{}, err
	}

	return newTask, nil
}

// ListTasks returns all tasks, sorted according to the specified options.
func (s *TaskService) ListTasks(sortBy string, sortOrder string) ([]domain.Task, error) {
	tasks, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	sortedTasks := make([]domain.Task, len(tasks))
	copy(sortedTasks, tasks)

	// Define the comparison function based on sortBy
	var less func(i, j int) bool
	switch strings.ToLower(sortBy) {
	case "id":
		less = func(i, j int) bool { return sortedTasks[i].ID < sortedTasks[j].ID }
	case "description":
		less = func(i, j int) bool { return sortedTasks[i].Description < sortedTasks[j].Description }
	case "priority":
		less = func(i, j int) bool { return sortedTasks[i].Priority < sortedTasks[j].Priority }
	case "deadline":
		less = func(i, j int) bool {
			if sortedTasks[i].Deadline == nil && sortedTasks[j].Deadline == nil {
				return false
			}
			if sortedTasks[i].Deadline == nil {
				return false // or true, depending on how you want to sort nil deadlines
			}
			if sortedTasks[j].Deadline == nil {
				return true // or false
			}
			return sortedTasks[i].Deadline.Before(*sortedTasks[j].Deadline)
		}
	case "created":
		less = func(i, j int) bool { return sortedTasks[i].CreatedAt.Before(sortedTasks[j].CreatedAt) }
	default:
		return nil, fmt.Errorf("invalid sort field: %s", sortBy)
	}

	// Wrap the comparison function with the sort order
	if strings.ToLower(sortOrder) == "desc" {
		sort.Slice(sortedTasks, func(i, j int) bool {
			return less(j, i)
		})
	} else {
		sort.Slice(sortedTasks, less)
	}

	return sortedTasks, nil
}

// CompleteTask marks a task as completed. If the task is recurring, it creates the next task in the series.
func (s *TaskService) CompleteTask(id domain.ID) (*domain.Task, error) {
	task, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Mark the current task as completed
	task.Completed = true

	// If the task is recurring, create the next instance
	if task.Recurring != "" {
		var nextDueDate time.Time
		if task.NextDueDate != nil {
			switch strings.ToLower(task.Recurring) {
			case "daily":
				nextDueDate = task.NextDueDate.AddDate(0, 0, 1)
			case "weekly":
				nextDueDate = task.NextDueDate.AddDate(0, 0, 7)
			case "monthly":
				nextDueDate = task.NextDueDate.AddDate(0, 1, 0)
			default:
				// If the recurring type is unknown, stop the recurrence
				task.Recurring = ""
			}
		} else {
			// If NextDueDate is not set, stop recurrence
			task.Recurring = ""
		}

		if task.Recurring != "" {
			tasks, err := s.repo.GetAll()
			if err != nil {
				return nil, err
			}

			highestID := domain.ID(0)
			for _, t := range tasks {
				if t.ID > highestID {
					highestID = t.ID
				}
			}
			nextID := highestID + 1
			// Create a new task for the next occurrence
			newTask := domain.Task{
				ID:          nextID,
				Description: task.Description,
				Completed:   false,
				CreatedAt:   time.Now(),
				Categories:  task.Categories,
				Priority:    task.Priority,
				Deadline:    &nextDueDate, // The new task has a new deadline which is the next due date
				Recurring:   task.Recurring,
				NextDueDate: &nextDueDate,
				ParentID:    task.ID,
			}
			if err := s.repo.Create(&newTask); err != nil {
				return nil, err
			}
		}
	}

	if err := s.repo.Update(task); err != nil {
		return nil, err
	}

	return task, nil
}

// DeleteTask removes a task from the list.
func (s *TaskService) DeleteTask(id domain.ID) error {
	return s.repo.Delete(id)
}