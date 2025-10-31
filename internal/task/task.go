package task

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/mergestat/timediff"
)

type Task struct{}

func NewTask() *Task {
	return &Task{}
}

func (t *Task) getFile() *os.File {
	file, error := os.OpenFile("../tasks.csv", os.O_RDWR|os.O_APPEND|os.O_CREATE, 0644)

	if error != nil {
		log.Fatalf("Error opening CSV file : %v", error)
	}

	return file
}

func (t *Task) readFile() [][]string {
	file := t.getFile()
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()

	if err != nil {
		log.Fatalf("Unable to parse and read")
	}

	return records
}

func (t *Task) ListTasks(all bool) {
	records := t.readFile()
	finalRecords := [][]string{}

	for _, record := range records {

		if record[3] == "" {
			finalRecords = append(finalRecords, record)
		} else if all {
			finalRecords = append(finalRecords, record)
		}
	}

	w := new(tabwriter.Writer)
	w.Init(os.Stdout, 0, 8, 2, ' ', 0)

	header := "ID\tTask\tCreated\n"

	if all {
		header = "ID\tTask\tCreated\tDone\n"
	}

	fmt.Fprintf(w, "%s", header)

	for _, record := range finalRecords {
		date, _ := time.Parse(time.RFC3339, record[2])
		diff := timediff.TimeDiff(date)

		var completedAt string = "Not completed"

		if record[3] != "" {
			timeComplete, _ := time.Parse(time.RFC3339, record[3])
			completedAt = timediff.TimeDiff(timeComplete)
		}

		if all {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", record[0], record[1], diff, completedAt)
		} else {
			fmt.Fprintf(w, "%s\t%s\t%s\n", record[0], record[1], diff)
		}
	}

	w.Flush()
}

func (t *Task) CreateTask(title string) {
	file := t.getFile()
	defer file.Close()

	records := t.readFile()

	lastId := 0

	if len(records) > 0 {
		var error error
		lastId, error = strconv.Atoi(records[len(records)-1][0])

		if error != nil {
			log.Fatalf("Error converting ID to integer: %v", error)
		}
	}

	writter := csv.NewWriter(file)

	defer writter.Flush()

	today := time.Now().Format(time.RFC3339)
	err := writter.Write([]string{strconv.Itoa(lastId + 1), title, today, ""})

	if err != nil {
		log.Fatalf("Unable to write to file %v", err)
	}

	fmt.Print("Task added successfully")
}

func (t *Task) DeleteTask(id string) {
	file := t.getFile()
	defer file.Close()

	records := t.readFile()
	filteredRecords := [][]string{}

	found := false

	// check if the row with the given id exists
	for _, record := range records {
		if record[0] == id {
			found = true
			break
		}
	}

	if !found {
		fmt.Fprintln(os.Stderr, "Task with ID "+id+" does not exist")
		return
	}

	for _, record := range records {
		if record[0] != id {
			filteredRecords = append(filteredRecords, record)
		}
	}

	file.Truncate(0)
	file.Seek(0, 0)

	writter := csv.NewWriter(file)
	defer writter.Flush()

	writter.WriteAll(filteredRecords)

	fmt.Print(`Task with ID ` + id + ` deleted successfully`)
}

func (t *Task) MarkAsCompleted(id string) {
	file := t.getFile()
	defer file.Close()

	records := t.readFile()

	founded := false
	isCompleted := false

	// check if the row with the given id exists also check if the task is already completed
	for _, record := range records {
		if record[0] == id {
			founded = true

			if record[3] != "" {
				isCompleted = true
			}

			break
		}
	}

	if !founded {
		fmt.Fprintln(os.Stderr, "Task with ID "+id+" does not exist")
		return
	}

	if isCompleted {
		fmt.Fprintln(os.Stderr, "Task with ID "+id+" is already completed")
		return
	}

	file.Truncate(0)
	file.Seek(0, 0)

	for _, record := range records {
		if record[0] == id {
			record[3] = time.Now().Format(time.RFC3339)
		}
	}

	writter := csv.NewWriter(file)
	defer writter.Flush()

	writter.WriteAll(records)

	fmt.Print(`Task with ID ` + id + ` marked as completed successfully`)
}
