package cmd

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"todo/domain"
	
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete [task-id]",
	Short: "Delete a task",
	Long:  `Delete a task from the list by providing its ID.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		idStr := args[0]
		idInt, err := strconv.Atoi(idStr)
		if err != nil {
			return fmt.Errorf("invalid ID: %q is not a number", idStr)
		}

		taskID := domain.ID(idInt)
		if err := service.DeleteTask(taskID); err != nil {
			if errors.Is(err, domain.ErrTaskNotFound) {
				return fmt.Errorf("task with ID %d not found", taskID)
			}
			return fmt.Errorf("failed to delete task: %w", err)
		}

		fmt.Printf("Deleted task with ID %d\n", taskID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}