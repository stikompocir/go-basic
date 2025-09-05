package cmd

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"todo/domain"
	
)

// completeCmd represents the complete command
var completeCmd = &cobra.Command{
	Use:   "complete [task-id]",
	Short: "Mark a task as completed",
	Long:  `Mark a task as completed by providing its ID.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		idStr := args[0]
		idInt, err := strconv.Atoi(idStr)
		if err != nil {
			return fmt.Errorf("invalid ID: %q is not a number", idStr)
		}

		taskID := domain.ID(idInt)
		completedTask, err := service.CompleteTask(taskID)
		if err != nil {
			if errors.Is(err, domain.ErrTaskNotFound) {
				return fmt.Errorf("task with ID %d not found", taskID)
			}
			return fmt.Errorf("failed to complete task: %w", err)
		}

		fmt.Printf("Completed task %d: \"%s\"\n", completedTask.ID, completedTask.Description)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(completeCmd)
}