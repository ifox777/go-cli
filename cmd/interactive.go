package cmd

import (
	"bufio"
	"fmt"
	"go-cli/internal/models"
	"go-cli/internal/storage"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var interactiveCmd = &cobra.Command{
	Use:   "interactive",
	Short: "Interactive mode",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Interactive mode")
		startInteractiveMode()
	},
}

func startInteractiveMode() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		showMenu()
		fmt.Print("Enter your choice: ")
		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			addTaskInteractive()
		case "2":
			listTasksInteractive()
		case "3":
			completeTaskInteractive()
		case "4":
			deleteTaskInteractive()
		case "5":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid choice")
		}
		fmt.Println()
	}
}

func showMenu() {
	fmt.Println("\n=== Task Manager CLI===")
	fmt.Println("1. Add a new task")
	fmt.Println("2. List all tasks")
	fmt.Println("3. Mark a task as completed")
	fmt.Println("4. Delete a task")
	fmt.Println("5. Exit")
}

func init() {
	rootCmd.AddCommand(interactiveCmd)
}

func addTaskInteractive() {
	title := readStringInput("Enter task title: ", false)

	if title == "" {
		fmt.Println("Title cannot be empty")
		return
	}

	//Онбординг
	fmt.Println("Enter task description")
	fmt.Println("You can enter multiple lines (press Enter twice to finish):")
	

	description := readStringInput("Enter task description: ", true)

	task := models.Task{
		Title:       title,
		Description: description,

		CreatedAt: time.Now(),
		Completed: false,
	}

	err := storage.AddTask(task)
	if err != nil {
		fmt.Println("Ошибка при добавлении задачи:", err)
		return
	}
	fmt.Println("Задача успешно добавлена!")
}

func listTasksInteractive() {
	tasks, err := storage.GetAllTasks()
	if err != nil {
		fmt.Println("Error listing tasks:", err)
		return
	}
	fmt.Println("Tasks:")
	for _, task := range tasks {
		fmt.Println("ID:", task.ID)
		fmt.Println("Title:", task.Title)
		fmt.Println("Description:", task.Description)
		fmt.Println("CreatedAt:", task.CreatedAt)
		fmt.Println("Completed:", task.Completed)
		fmt.Println("--------------------------------")
	}
}

func completeTaskInteractive() {
	
	taskID := readIDInput("Enter task ID to mark as completed: ")

	err := storage.CompleteTask(taskID)
	if err != nil {
		fmt.Println("Error marking task as completed:", err)
		return
	}
	fmt.Println("Task marked as completed:", taskID)
}

func deleteTaskInteractive() {
	
	taskID := readIDInput("Enter task ID to delete: ")


	err  := storage.DeleteTask(taskID)
	if err != nil {
		fmt.Println("Error deleting task:", err)
		return
	}
	fmt.Println("Task deleted:", taskID)
}

func readIDInput(prompt string) int {
	fmt.Println(prompt)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	taskIDStr := strings.TrimSpace(scanner.Text())
	taskID, err := strconv.Atoi(taskIDStr)
	if err != nil {
		fmt.Println("Error converting task ID to int:", err)
		return 0
	}
	return taskID
}

func readStringInput(prompt string, multiline bool) string {
	if multiline {
		fmt.Println(prompt)
		fmt.Println("Enter multiple lines (press Enter twice to finish):")

		var lines []string
		scanner := bufio.NewScanner(os.Stdin)
		for {
			scanner.Scan()
			line := strings.TrimSpace(scanner.Text())
			if line == "" && len(lines) > 0 {
				break
			}
			lines = append(lines, line)
		}
		return strings.Join(lines, "\n")
	} else {
		fmt.Println(prompt)
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		return strings.TrimSpace(scanner.Text())
	}
}