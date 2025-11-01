package main

import (
	"github.com/cjosue15/todo-tasks/cmd"
	"github.com/cjosue15/todo-tasks/internal/db"
	"github.com/cjosue15/todo-tasks/internal/task"
)

func main() {
	connection := db.ConnectDB()

	connection.AutoMigrate(&task.Task{})

	cmd.Execute()
}
