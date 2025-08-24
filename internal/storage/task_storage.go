package storage

import (
	"encoding/json"
	"fmt"
	"go-cli/internal/models"
	"slices"

	"os"
)

// Загружает задачи из файла
func LoadTasks() ([]models.Task, error) {
	var tasks []models.Task

	if _, err := os.Stat("tasks.json"); err != nil {
		return tasks, nil //файл не существует, возвращаем пустой массив
	}

	data, err := os.ReadFile("tasks.json")
	if err != nil {
		return nil, fmt.Errorf("error reading tasks from file: %w", err)

	}
	if len(data) > 0 {
		err = json.Unmarshal(data, &tasks)
		if err != nil {
			return nil, fmt.Errorf("error unmarshalling tasks: %w", err)
		}
	}

	return tasks, nil

}

// SaveTasks сохраняет все задачи в файл
func SaveTasks(tasks []models.Task) error {
	data, err := json.Marshal(tasks)
	if err != nil {
		return fmt.Errorf("error marshaling tasks: %w", err)
	}
	err = os.WriteFile("tasks.json", data, 0644)
	if err != nil {
		return fmt.Errorf("error saving tasks to file: %w", err)
	}
	return nil
}

// AddTask добавляет новую задачу
func AddTask(task models.Task) error {

	nextID, err := GetNextID()
	if err != nil {
		return fmt.Errorf("error getting next ID: %w", err)
	}
	task.ID = nextID

	tasks, err := LoadTasks()
	if err != nil {
		return fmt.Errorf("error loading tasks: %w", err)
	}

	tasks = append(tasks, task)
	return SaveTasks(tasks)
}

// СompleteTask отмечает задачу как выполненную
func CompleteTask(taskID int) error {
	tasks, err := LoadTasks()
	if err != nil {
		return err
	}
	for i, task := range tasks {
		if task.ID == taskID {
			tasks[i].Completed = true
			break
		}
	}
	return SaveTasks(tasks)
}

// DeleteTask удаляет задачу
func DeleteTask(taskID int) error {
	tasks, err := LoadTasks()
	if err != nil {
		return err
	}
	for i, task := range tasks {
		if task.ID == taskID {
			tasks = slices.Delete(tasks, i, i+1)
			return SaveTasks(tasks)
		}
	}
	return fmt.Errorf("task with ID %s not found", taskID)
}
//GetAllTasks возвращает все задачи
func GetAllTasks() ([]models.Task, error) {
	return LoadTasks()
}

//GetCompletedTasks возвращает все выполненные задачи
func GetCompletedTasks() ([]models.Task, error) {
	tasks, err := LoadTasks()
	if err != nil {
		return nil, err
	}
	var completedTasks []models.Task
	for _, task := range tasks {
		if task.Completed {
			completedTasks = append(completedTasks, task)
		}
	}
	return completedTasks, nil
}

//GetNextID возвращает следующий ID для новой задачи
func GetNextID() (int, error) {
	tasks, err := LoadTasks()
	if err != nil {
		return 0, err
	}
	if len(tasks) == 0 {
		return 1, nil
	}
	
	maxID := 0
	for _, task := range tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}
	return maxID + 1, nil
}
