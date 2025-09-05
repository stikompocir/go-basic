package cmd

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	"todo/domain"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Long:  `Lists all tasks in the todo list, showing their ID, description, completion status, and age.`,
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		

		sortBy, _ := cmd.Flags().GetString("sort-by")
		sortOrder, _ := cmd.Flags().GetString("sort-order")

		tasks, err := service.ListTasks(sortBy, sortOrder)
		if err != nil {
			return err
		}

		// Filter out completed tasks
		showAll, _ := cmd.Flags().GetBool("all")
		if !showAll {
			var activeTasks []domain.Task
			for _, t := range tasks {
				if !t.Completed {
					activeTasks = append(activeTasks, t)
				}
			}
			tasks = activeTasks
		}

		if len(tasks) == 0 {
			fmt.Println(`No tasks to show. You can add one like this: todo add "My new task"`)
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tDESCRIPTION\tCATEGORIES\tPRIORITY\tDEADLINE\tRECURRING\tCOMPLETED\tAGE")

		for _, t := range tasks {
			completedStr := "No"
			if t.Completed {
				completedStr = "Yes"
			}
			age := humanizeDuration(time.Since(t.CreatedAt))

			categoriesStr := strings.Join(t.Categories, ", ")
			if categoriesStr == "" {
				categoriesStr = "-"
			}

			deadlineStr := "-"
			if t.Deadline != nil {
				deadlineStr = t.Deadline.Format("2006-01-02")
			}

			priorityStr := fmt.Sprintf("%d", t.Priority)
			if t.Priority == 0 {
				priorityStr = "-"
			}

			recurringStr := "-"
			if t.Recurring != "" {
				recurringStr = t.Recurring
			}

			fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", t.ID, t.Description, categoriesStr, priorityStr, deadlineStr, recurringStr, completedStr, age)
		}

		return w.Flush()
	},
}

// humanizeDuration makes the duration more readable.
func humanizeDuration(d time.Duration) string {
	if d.Hours() >= 48 {
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
	if d.Hours() >= 1 {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	if d.Minutes() >= 1 {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%ds", int(d.Seconds()))
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().String("sort-by", "id", "Field to sort by (id, description, priority, deadline, created)")
	listCmd.Flags().String("sort-order", "asc", "Sort order (asc, desc)")
	listCmd.Flags().Bool("all", false, "Show all tasks including completed ones")
}