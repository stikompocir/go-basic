package cmd

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"todo/domain"
)

// reportCmd represents the report command
var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate a report of tasks",
	Long:  `Generate a report of tasks, providing statistics and allowing to export to CSV.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		

		tasks, err := service.ListTasks("id", "asc")
		if err != nil {
			return err
		}

		output, _ := cmd.Flags().GetString("output")

		if output != "" {
			// Export to CSV
			if output == "-" { // a way to signify default filename
				output = fmt.Sprintf("todo_report_%s.csv", time.Now().Format("2006-01-02"))
			}
			return exportToCSV(tasks, output)
		}

		// Display summary report
		return displaySummary(tasks)
	},
}

func init() {
	rootCmd.AddCommand(reportCmd)
	reportCmd.Flags().StringP("output", "o", "", "Export to CSV file. Use '-' for default filename (e.g., todo_report_YYYY-MM-DD.csv)")
}

func displaySummary(tasks []domain.Task) error {
	var total, completed, active, overdue int
	total = len(tasks)
	for _, t := range tasks {
		if t.Completed {
			completed++
		} else {
			active++
			if t.Deadline != nil && t.Deadline.Before(time.Now()) {
				overdue++
			}
		}
	}

	fmt.Println("---" + " Task Report ---")
	fmt.Printf("Total tasks: %d\n", total)
	fmt.Printf("Completed tasks: %d\n", completed)
	fmt.Printf("Active tasks: %d\n", active)
	fmt.Printf("Overdue tasks: %d\n", overdue)
	fmt.Println("-------------------")

	return nil
}

func exportToCSV(tasks []domain.Task, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"ID", "Description", "Completed", "CreatedAt", "Categories", "Priority", "Deadline", "Recurring", "NextDueDate", "ParentID"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	// Write task data
	for _, t := range tasks {
		deadline := ""
		if t.Deadline != nil {
			deadline = t.Deadline.Format(time.RFC3339)
		}
		nextDueDate := ""
		if t.NextDueDate != nil {
			nextDueDate = t.NextDueDate.Format(time.RFC3339)
		}

		record := []string{
			fmt.Sprintf("%d", t.ID),
			t.Description,
			fmt.Sprintf("%t", t.Completed),
			t.CreatedAt.Format(time.RFC3339),
			strings.Join(t.Categories, ","),
			fmt.Sprintf("%d", t.Priority),
			deadline,
			t.Recurring,
			nextDueDate,
			fmt.Sprintf("%d", t.ParentID),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write CSV record: %w", err)
		}
	}

	fmt.Printf("Report exported to %s\n", filename)
	return nil
}
