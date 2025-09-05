package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add [task description]",
	Short: "Add a new task to the todo list",
	Long:  `Add a new task to the todo list. The description is required.`,
	Args:  cobra.MinimumNArgs(1), // Ensures at least one argument is passed
	RunE: func(cmd *cobra.Command, args []string) error {
		description := strings.Join(args, " ")

		categories, _ := cmd.Flags().GetStringSlice("category")
		priority, _ := cmd.Flags().GetInt("priority")
		deadlineStr, _ := cmd.Flags().GetString("deadline")
		recurring, _ := cmd.Flags().GetString("recurring")

		var deadline *time.Time
		if deadlineStr != "" {
			parsedTime, err := time.Parse("2006-01-02", deadlineStr)
			if err != nil {
				return fmt.Errorf("invalid deadline format, please use YYYY-MM-DD: %w", err)
			}
			deadline = &parsedTime
		}

		addedTask, err := service.AddTask(description, categories, priority, deadline, recurring)
		if err != nil {
			return fmt.Errorf("failed to add task: %w", err)
		}

		fmt.Fprintf(os.Stdout, "Added task %d: \"%s\"\n", addedTask.ID, addedTask.Description)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringSliceP("category", "c", []string{}, "Categories for the task")
	addCmd.Flags().IntP("priority", "p", 0, "Priority of the task")
	addCmd.Flags().StringP("deadline", "d", "", "Deadline for the task (e.g., '2025-12-31')")
	addCmd.Flags().String("recurring", "", "Set the task as recurring (daily, weekly, monthly)")
}