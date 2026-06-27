package store

import (
	"errors"
	"sync"

	"stability-test-task-api/models"
)

var (
	mu sync.RWMutex

	Tasks = []models.Task{
		{ID: 1, Title: "Learn Go", Done: false},
		{ID: 2, Title: "Build API", Done: false},
	}
)

func GetAllTasks() []models.Task {
	mu.RLock()
	defer mu.RUnlock()

	tasks := make([]models.Task, len(Tasks))
	copy(tasks, Tasks)

	return tasks
}

func GetTaskByID(id int) *models.Task {
	mu.RLock()
	defer mu.RUnlock()

	for i := range Tasks {
		if Tasks[i].ID == id {
			task := Tasks[i]
			return &task
		}
	}

	return nil
}

func AddTask(task models.Task) error {
	mu.Lock()
	defer mu.Unlock()

	for _, t := range Tasks {
		if t.ID == task.ID {
			return errors.New("task ID already exists")
		}
	}

	Tasks = append(Tasks, task)
	return nil
}

func DeleteTask(id int) bool {
	mu.Lock()
	defer mu.Unlock()

	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return true
		}
	}

	return false
}
