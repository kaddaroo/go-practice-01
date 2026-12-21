package tasks

import (
	"fmt"
	"strings"
)

type State struct {
	NextID int    `json:"next_id"`
	Tasks  []Task `json:"tasks"`
}

func (s *MemoryStore) Snapshot() State {
	state := State{}
	state.NextID = s.nextID
	state.Tasks = s.List()

	return state
}

func NewMemoryStoreFromState(state State) (*MemoryStore, error) {
	if state.NextID <= 0 {
		return nil, fmt.Errorf("некорректный nextID: %w", ErrInvalid)
	}

	seen := make(map[int]bool)

	for _, task := range state.Tasks {
		if task.ID <= 0 {
			return nil, fmt.Errorf("некорректный ID: %w", ErrInvalid)
		}
		if task.ID >= state.NextID {
			return nil, fmt.Errorf("некорректный ID: %w", ErrInvalid)
		}
		if seen[task.ID] {
			return nil, fmt.Errorf("дублирование задачи: %w", ErrInvalid)
		}
		if strings.TrimSpace(task.Title) == "" {
			return nil, fmt.Errorf("пустой заголовок: %w", ErrInvalid)
		}
		if task.Priority < 1 || task.Priority > 3 {
			return nil, fmt.Errorf("некорректный приоритет: %w", ErrInvalid)
		}
		if task.Status != "new" && task.Status != "in_progress" && task.Status != "done" {
			return nil, fmt.Errorf("некорректный статус: %w", ErrInvalid)
		}
		seen[task.ID] = true
	}

	tasksCopy := make([]Task, len(state.Tasks))
	copy(tasksCopy, state.Tasks)

	store := NewMemoryStore()
	store.tasks = tasksCopy
	store.nextID = state.NextID

	return store, nil
}
