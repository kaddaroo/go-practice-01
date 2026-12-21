package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const usage = `Команды:
  projects
  list
  get <task_id>
  by-project <project_id>
  create <project_id> <title> <priority>
  complete <task_id>
  delete <task_id>`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	dsn := os.Getenv("TASKS_DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "задайте TASKS_DSN для подключения к учебной БД")
		os.Exit(2)
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		fmt.Fprintln(os.Stderr, "инициализация GORM:", err)
		os.Exit(1)
	}
	pool, err := db.DB()
	if err != nil {
		fmt.Fprintln(os.Stderr, "пул соединений:", err)
		os.Exit(1)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err = pool.PingContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "PostgreSQL недоступна:", err)
		os.Exit(1)
	}
	if err := run(ctx, db, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}
}

func positiveID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("ожидается положительный ID, получено %q", raw)
	}
	return id, nil
}

func run(ctx context.Context, db *gorm.DB, args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "projects":
		if len(args) != 1 {
			return errors.New(usage)
		}
		items, err := listProjects(ctx, db)
		if err != nil {
			return err
		}
		for _, p := range items {
			fmt.Printf("%d | %s\n", p.ID, p.Name)
		}
		return nil
	case "list":
		if len(args) != 1 {
			return errors.New(usage)
		}
		items, err := listTasks(ctx, db)
		if err != nil {
			return err
		}
		for _, item := range items {
			printTask(item)
		}
		return nil
	case "get", "by-project", "complete", "delete":
		if len(args) != 2 {
			return errors.New(usage)
		}
		id, err := positiveID(args[1])
		if err != nil {
			return err
		}
		switch args[0] {
		case "get":
			item, err := getTask(ctx, db, id)
			if err == nil {
				printTask(item)
			}
			return err
		case "by-project":
			items, err := listProjectTasks(ctx, db, id)
			if err != nil {
				return err
			}
			for _, item := range items {
				printTask(item)
			}
			return nil
		case "complete":
			if err := completeTask(ctx, db, id); err != nil {
				return err
			}
			fmt.Printf("задача %d завершена\n", id)
			return nil
		default:
			if err := deleteTask(ctx, db, id); err != nil {
				return err
			}
			fmt.Printf("задача %d удалена\n", id)
			return nil
		}
	case "create":
		if len(args) != 4 {
			return errors.New(usage)
		}
		projectID, err := positiveID(args[1])
		if err != nil {
			return err
		}
		p, err := strconv.ParseInt(args[3], 10, 16)
		if err != nil {
			return fmt.Errorf("приоритет должен быть целым числом 1..3: %w", err)
		}
		item, err := createTask(ctx, db, projectID, args[2], int16(p))
		if err == nil {
			printTask(item)
		}
		return err
	default:
		return errors.New(usage)
	}
}

func printTask(t Task) {
	fmt.Printf("%d | проект %d (%s) | %s | статус=%s | приоритет=%d\n",
		t.ID, t.ProjectID, t.Project.Name, t.Title, t.Status, t.Priority)
}
