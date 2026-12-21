package main

import (
	"errors"
	"strings"
	"time"
)

var ErrInvalidTask = errors.New("название должно быть непустым, приоритет от 1 до 3")

// Схема уже создана в ПР № 6; gorm.Model НЕ используем.
type Project struct {
	ID        int64 `gorm:"primaryKey"`
	Name      string
	CreatedAt time.Time
}

type Task struct {
	ID        int64 `gorm:"primaryKey"`
	ProjectID int64
	Project   Project `gorm:"foreignKey:ProjectID;references:ID"`
	Title     string
	Status    string
	Priority  int16
	CreatedAt time.Time
}

func validateNewTask(title string, priority int16) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || priority < 1 || priority > 3 {
		return "", ErrInvalidTask
	}
	return title, nil
}
