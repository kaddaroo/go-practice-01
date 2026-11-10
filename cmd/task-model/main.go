package main

import "fmt"

type Task struct {
	ID       int
	Title    string
	Status   string
	Priority int
}

func (t Task) Summary() string {
	return fmt.Sprintf("#%d %s [%s], приоритет %d", t.ID, t.Title, t.Status, t.Priority)
}

func (t *Task) Complete() {
	t.Status = "done"
}

func (t *Task) SetPriority(priority int) bool {
	if priority >= 1 && priority <= 3 {
		t.Priority = priority
		return true
	}
	return false
}

func findTaskByID(tasks []Task, id int) *Task {
	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i]
		}
	}
	return nil
}

func tasksByStatus(task []Task, status string) []Task {
	var result []Task

	for i := range task {
		if task[i].Status == status {
			result = append(result, task[i])
		}
	}
	return result
}

func main() {
	tasks := []Task{
		{ID: 1, Title: "Установить Go", Status: "done", Priority: 1},
		{ID: 2, Title: "Освоить функции", Status: "in_progress", Priority: 2},
		{ID: 3, Title: "Изучить структуры", Status: "new", Priority: 3},
	}

	task := findTaskByID(tasks, 2)
	if task != nil {
		task.Complete()
		task.SetPriority(3)
	}

	cnt := 0
	for _, task := range tasks {
		if task.Status == "done" {
			cnt++
		}
	}

	fmt.Println("Задач завершено:", cnt)
	for _, task := range tasks {
		fmt.Println(task.Summary())
	}
	if findTaskByID(tasks, 99) == nil {
		fmt.Println("Задача не найдена")
	}
}
