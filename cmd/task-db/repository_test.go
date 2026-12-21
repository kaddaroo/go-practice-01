package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestValidation(t *testing.T) {
	cases := []struct {
		title    string
		priority int16
		want     string
		valid    bool
	}{
		{"  Go GORM  ", 2, "Go GORM", true},
		{"", 2, "", false},
		{" \t ", 1, "", false},
		{"Задача", 0, "", false},
		{"Задача", 4, "", false},
	}
	for _, tc := range cases {
		got, err := validateNewTask(tc.title, tc.priority)
		if got != tc.want || (err == nil) != tc.valid {
			t.Fatalf("title %q priority %d: got=%q err=%v", tc.title, tc.priority, got, err)
		}
	}
}
func TestIDs(t *testing.T) {
	for _, s := range []string{"0", "-1", "abc", "999999999999999999999999"} {
		if _, err := positiveID(s); err == nil {
			t.Fatalf("недопустимый ID %q", s)
		}
	}
}

// Для интеграции задайте TASKS_TEST_DSN отдельной учебной БД со схемой ПР №6.
// DML проходит внутри ROLLBACK; sequence ID может увеличиваться даже при откате.
func TestPostgresRepository(t *testing.T) {
	dsn := os.Getenv("TASKS_TEST_DSN")
	if dsn == "" {
		t.Skip("требуется отдельная БД: TASKS_TEST_DSN")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err = pool.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	tx := db.WithContext(ctx).Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	project := Project{Name: fmt.Sprintf("test-gorm-%d", time.Now().UnixNano())}
	if err = tx.Create(&project).Error; err != nil {
		t.Fatal(err)
	}
	item, err := createTask(ctx, tx, project.ID, "  Учебная  ", 2)
	if err != nil || item.ID == 0 || item.Title != "Учебная" {
		t.Fatalf("create: %+v %v", item, err)
	}
	got, err := getTask(ctx, tx, item.ID)
	if err != nil || got.Project.Name != project.Name {
		t.Fatalf("get: %+v %v", got, err)
	}
	all, err := listProjectTasks(ctx, tx, project.ID)
	if err != nil || len(all) != 1 {
		t.Fatalf("filter: %+v %v", all, err)
	}
	if err := completeTask(ctx, tx, item.ID); err != nil {
		t.Fatal(err)
	}
	got, err = getTask(ctx, tx, item.ID)
	if err != nil || got.Status != "done" {
		t.Fatalf("complete: %+v %v", got, err)
	}
	if err := deleteTask(ctx, tx, item.ID); err != nil {
		t.Fatal(err)
	}
	_, err = getTask(ctx, tx, item.ID)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("после удаления: %v", err)
	}
	if err := deleteTask(ctx, tx, item.ID); err == nil || !strings.Contains(err.Error(), "не найдена") {
		t.Fatalf("повторное удаление: %v", err)
	}
}
