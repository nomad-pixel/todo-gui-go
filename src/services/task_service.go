package services

import (
	"time"

	"github.com/nomad-pixel/gui-go/src/models"
)

type TaskService struct {
	tasks []models.Task
}

func NewTaskService() *TaskService {
	return &TaskService{
		tasks: []models.Task{},
	}
}

func (ts *TaskService) GetAllTasks() []models.Task {
	return ts.tasks
}

func (ts *TaskService) GetTasksByCategory(category string) []models.Task {
	if category == "Все задачи" {
		return ts.tasks
	}

	var filtered []models.Task
	for _, task := range ts.tasks {
		if task.Category == category {
			filtered = append(filtered, task)
		}
	}
	return filtered
}

func (ts *TaskService) AddTask(title, description, category, priority string, dueDate time.Time) {
	task := models.Task{
		ID:          len(ts.tasks) + 1,
		Title:       title,
		Description: description,
		Category:    category,
		Priority:    priority,
		Completed:   false,
		CreatedAt:   time.Now(),
		DueDate:     dueDate,
	}
	ts.tasks = append(ts.tasks, task)
}

func (ts *TaskService) UpdateTask(updatedTask models.Task) {
	for i, task := range ts.tasks {
		if task.ID == updatedTask.ID {
			ts.tasks[i] = updatedTask
			break
		}
	}
}

func (ts *TaskService) DeleteTask(taskID int) {
	var newTasks []models.Task
	for _, task := range ts.tasks {
		if task.ID != taskID {
			newTasks = append(newTasks, task)
		}
	}
	ts.tasks = newTasks
}

func (ts *TaskService) ClearCompleted() {
	var newTasks []models.Task
	for _, task := range ts.tasks {
		if !task.Completed {
			newTasks = append(newTasks, task)
		}
	}
	ts.tasks = newTasks
}
