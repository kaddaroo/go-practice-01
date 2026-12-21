package persistence

import (
	"bytes"
	"encoding/json"
	"errors"
	"example.com/go-practice-01/internal/tasks"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func Load(path string) (tasks.State, error) {
	data, err := os.ReadFile(path)

	if errors.Is(err, os.ErrNotExist) {
		return tasks.State{
			NextID: 1,
			Tasks:  []tasks.Task{},
		}, nil
	}
	if err != nil {
		return tasks.State{}, fmt.Errorf("чтение файла: %w", err)
	}
	tasksNew := tasks.State{}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	err = decoder.Decode(&tasksNew)
	if err != nil {
		return tasks.State{}, fmt.Errorf("декодирование JSON: %w", err)
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		return tasks.State{}, fmt.Errorf("лишние данные после JSON")
	}

	if err != nil {
		return tasks.State{}, fmt.Errorf("декодирование JSON: %w", err)
	}

	_, err = tasks.NewMemoryStoreFromState(tasksNew)

	if err != nil {
		return tasks.State{}, fmt.Errorf("некорректное состояние: %w", err)
	}

	return tasksNew, nil
}

func Save(path string, state tasks.State) error {
	_, err := tasks.NewMemoryStoreFromState(state)
	if err != nil {
		return fmt.Errorf("некорректное состояние: %w", err)
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("сериализация JSON: %w", err)
	}

	dir := filepath.Dir(path)

	file, err := os.CreateTemp(dir, "tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("создание временного файла: %w", err)
	}

	defer os.Remove(file.Name())

	_, err = file.Write(data)
	if err != nil {
		file.Close()
		return fmt.Errorf("запись файла: %w", err)
	}

	err = file.Close()
	if err != nil {
		return fmt.Errorf("закрытие файла: %w", err)
	}

	err = os.Rename(file.Name(), path)
	if err != nil {
		return fmt.Errorf("замена файла: %w", err)
	}

	return nil
}
