/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/cjosue15/todo-tasks/internal/task"
	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List the tasks",
	Long: `
List will display the uncompleted tasks.
You can use the --all flag to include completed tasks.
For example: todo-tasks list --all
	`,
	Run: func(cmd *cobra.Command, args []string) {
		all, _ := cmd.Flags().GetBool("all")
		task := task.NewTask()
		task.ListTasks(all)
	},
}

func init() {
	rootCmd.AddCommand(listCmd)

	listCmd.Flags().BoolP("all", "a", false, "List all tasks including completed ones")
}
