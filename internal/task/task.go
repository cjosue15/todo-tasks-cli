package task

import (
	"errors"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/cjosue15/todo-tasks/internal/db"
	"github.com/mergestat/timediff"
	"gorm.io/gorm"
)

type Task struct {
	gorm.Model
	Title       string
	CreatedAt   time.Time
	CompletedAt *time.Time
}

var con *gorm.DB

func NewTask() *Task {
	return &Task{}
}

func getDbConnection() *gorm.DB {
	if con != nil {
		return con
	}
	con = db.ConnectDB()
	return con
}

func (t *Task) ListTasks(all bool) {
	connection := getDbConnection()
	var tasks []Task

	var err error
	if all {
		err = connection.Find(&tasks).Error
	} else {
		err = connection.Where("completed_at IS NULL").Find(&tasks).Error
	}

	fmt.Println(tasks)

	if err != nil {
		fmt.Fprintln(os.Stderr, "Error retrieving tasks:", err)
		return
	}

	w := new(tabwriter.Writer)
	w.Init(os.Stdout, 0, 8, 2, ' ', 0)

	header := "ID\tTask\tCreated\n"
	if all {
		header = "ID\tTask\tCreated\tDone\n"
	}
	fmt.Fprintf(w, "%s", header)

	for _, tk := range tasks {
		createTime := timediff.TimeDiff(tk.CreatedAt)
		if all {
			var completed string
			if tk.CompletedAt == nil {
				completed = "Not completed"
			} else {
				completed = timediff.TimeDiff(*tk.CompletedAt)
			}
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", tk.ID, tk.Title, createTime, completed)
		} else {
			fmt.Fprintf(w, "%d\t%s\t%s\n", tk.ID, tk.Title, createTime)
		}
	}
	w.Flush()

}

func (t *Task) CreateTask(title string) {
	connection := getDbConnection()
	today := time.Now()
	connection.Create(&Task{Title: title, CreatedAt: today, CompletedAt: nil})

	fmt.Print("Task added successfully")
}

func (t *Task) DeleteTask(id string) {
	connection := getDbConnection()

	var task Task

	result := connection.First(&task, id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			fmt.Fprintln(os.Stderr, "Task with ID "+id+" does not exist")
			return
		}
		panic(result.Error)
	}

	connection.Delete(&task, id)

	fmt.Print(`Task with ID ` + id + ` deleted successfully`)
}

func (t *Task) MarkAsCompleted(id string) {
	connection := getDbConnection()

	var task Task

	result := connection.First(&task, id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			fmt.Fprintln(os.Stderr, "Task with ID "+id+" does not exist")
			return
		}
		panic(result.Error)
	}

	if task.CompletedAt != nil {
		fmt.Fprintln(os.Stderr, "Task with ID "+id+" is already completed")
		return
	}

	connection.Model(&task).Update("CompletedAt", time.Now())

	fmt.Print(`Task with ID ` + id + ` marked as completed successfully`)
}
