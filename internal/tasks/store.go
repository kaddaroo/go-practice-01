package tasks

import (
	"fmt"
	"strings"
)

type TaskStore interface {
	Add(title string, priority int) (Task, error)
	Get(id int) (Task, error)
	Complete(id int) error
	Delete(id int) error
	List() []Task
}

type MemoryStore struct {
	tasks  []Task
	nextID int
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{nextID: 1} }

func (s *MemoryStore) Add(title string, priority int) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" || priority < 1 || priority > 3 {
		return Task{}, fmt.Errorf("добавление задачи: %w", ErrInvalid)
	}
	task := Task{
		ID:       s.nextID,
		Title:    title,
		Status:   "new",
		Priority: priority,
	}

	s.tasks = append(s.tasks, task)
	s.nextID++
	return task, nil
}

func (s *MemoryStore) Get(id int) (Task, error) {
	for _, i := range s.tasks {
		if i.ID == id {
			return i, nil
		}
	}
	return Task{}, fmt.Errorf("id %d: %w", id, ErrNotFound)
}

func (s *MemoryStore) Complete(id int) error {
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Status = "done"
			return nil
		}
	}
	return fmt.Errorf("Завершение задачи с id %d: %w", id, ErrNotFound)
}

func (s *MemoryStore) Delete(id int) error {
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("удаление задачи с id %d: %w", id, ErrNotFound)
}

func (s *MemoryStore) List() []Task {
	result := make([]Task, len(s.tasks))
	copy(result, s.tasks)
	return result
}
