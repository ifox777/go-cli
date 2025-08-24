package cmd

import (
	"fmt"
	"go-cli/internal/models"
	"time"
	 "go-cli/internal/storage"

	
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new task",
	Long:  `Add a new task with title and description`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("add called")
		title, _ := cmd.Flags().GetString("title")
		description, _ := cmd.Flags().GetString("description")
		fmt.Println("Title:", title)
		fmt.Println("Description:", description)

		task := models.Task{
			
			Title:       title,
			Description: description,
			CreatedAt:   time.Now(),
			Completed:   false,
		}

		err := storage.AddTask(task)
		if err != nil {
			fmt.Println("Error adding task:", err)
			return
		}
		fmt.Println("Task added successfully!")

	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().StringP("title", "t", "", "Title of the task")
	addCmd.Flags().StringP("description", "d", "", "Task description")

	addCmd.MarkFlagRequired("title")
}
