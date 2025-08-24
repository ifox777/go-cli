package cmd

import (
	"fmt"
	"go-cli/internal/storage"
	"strconv"

	"github.com/spf13/cobra"
)

var completeCmd = &cobra.Command{
	Use:   "complete [task_id]",
	Short: "Mark a task as completed",
	Run: func(cmd *cobra.Command, args []string) {
		taskID, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("Error converting task ID to int:", err)
			return
		}
		err = storage.CompleteTask(taskID)
		if err != nil {
			fmt.Println("Error marking task as completed:", err)
			return
		}
		fmt.Println("Task marked as completed:", taskID)
	},
}

func init() {
	rootCmd.AddCommand(completeCmd)

}
