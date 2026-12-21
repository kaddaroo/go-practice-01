package httpdemo

import (
	"errors"
	"strings"
	"sync"
)

var ErrInvalidTask = errors.New("название должно быть непустым, приоритет от 1 до 3")

type Task struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority int    `json:"priority"`
}

// Store защищает общий срез от конкурентных запросов.
type Store struct {
	mu     sync.RWMutex
	nextID int64
	tasks  []Task
}

func NewStore() *Store { return &Store{nextID: 1} }
func (s *Store) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Task, len(s.tasks))
	copy(result, s.tasks)
	return result // пустой срез -> JSON [], а не null
}
func (s *Store) Add(title string, priority int) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" || priority < 1 || priority > 3 {
		return Task{}, ErrInvalidTask
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	task := Task{ID: s.nextID, Title: title, Status: "new", Priority: priority}
	s.nextID++
	s.tasks = append(s.tasks, task)
	return task, nil
}
