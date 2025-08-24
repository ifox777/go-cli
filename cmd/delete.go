package cmd

import (
	"fmt"
	"go-cli/internal/storage"
	"strconv"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [task_id]",
	Short: "Delete a task",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("delete called")
		taskID, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("Error converting task ID to int:", err)
			return
		}
		fmt.Println("Deleting task:", taskID)

		err = storage.DeleteTask(taskID)
		if err != nil {
			fmt.Println("Error deleting task:", err)
			return
		}
		fmt.Println("Task deleted:", taskID)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
