package cmd

import (
	"fmt"
	"go-cli/internal/storage"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("list called")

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
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
