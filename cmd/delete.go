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

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a task",
	Long: `Delete will remove a task from the tasks list.
You can specify the task ID as an argument.
For example: todo-tasks delete 1
	`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "Please provide a task ID.")
			return
		}
		t := task.NewTask()
		t.DeleteTask(args[0])
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
