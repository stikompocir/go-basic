package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"todo/infrastructure/storage"
	"todo/usecase"
)

var service *usecase.TaskService

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "todo",
	Short: "A simple CLI todo list application",
	Long:  `todo is a simple yet powerful CLI application to manage your daily tasks.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		service = newService()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	// This is where we provide a custom error message for the user.
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// getTasksFilePath determines the path for the tasks.json file.
// It ensures the parent directory (~/.todo) exists.
func getTasksFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		// Fallback to current directory if home is not available
		home = "."
	}

	dataDir := filepath.Join(home, ".todo")

	// Ensure the directory exists
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		// This is a critical failure, we can panic as the app is unusable.
		panic(fmt.Sprintf("could not create data directory: %v", err))
	}

	return filepath.Join(dataDir, "tasks.json")
}

func newService() *usecase.TaskService {
	repo := storage.NewJSONTaskRepository(getTasksFilePath())
	return usecase.NewTaskService(repo)
}