package domain



// TaskRepository defines the interface for task storage.
type TaskRepository interface {
	GetAll() ([]Task, error)
	GetByID(id ID) (*Task, error)
	Create(task *Task) error
	Update(task *Task) error
	Delete(id ID) error
}
