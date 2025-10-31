/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/cjosue15/todo-tasks/internal/task"
	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add new task",
	Long: `Add will create a new task and store it in the tasks list.
You can specify the task description as an argument.
For example: todo-tasks add "Buy groceries"
	`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "Please provide a task description.")
			return
		}
		t := task.NewTask()
		t.CreateTask(args[0])
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
