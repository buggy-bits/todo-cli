package main

import (
	"fmt"
	"time"
)

type Todo struct {
	Title      string    `json:"title"`
	IsComplete bool      `json:"isCompleted"`
	CreatedAt  time.Time `json:"createdAt"`
	Id         int       `json:"id"`
}

type TodoList []Todo

func (tds *TodoList) Add(title string) {
    nextId := tds.findNextId()
    todo := Todo{
        Title:      title,
        IsComplete: false,
        CreatedAt:  time.Now(),
        Id:         nextId,
    }

    *tds = append(*tds, todo)
}

// findNextId returns the smallest positive integer not currently used as an ID.
func (tds *TodoList) findNextId() int {
    used := make(map[int]struct{}, len(*tds))
    for _, t := range *tds {
        used[t.Id] = struct{}{}
    }
    candidate := 1
    for {
        if _, exists := used[candidate]; !exists {
            return candidate
        }
        candidate++
    }
}

func (tds *TodoList) findIndexById(id int) int {
    for i := range *tds {
        if (*tds)[i].Id == id {
            return i
        }
    }
    return -1
}

func (tds *TodoList) Delete(id int) error {
    if id <= 0 {
        return fmt.Errorf("invalid id: %d", id)
    }
    idx := tds.findIndexById(id)
    if idx == -1 {
        return fmt.Errorf("todo with id %d not found", id)
    }
    *tds = append((*tds)[:idx], (*tds)[idx+1:]...)
    return nil
}

func (tds *TodoList) MarkComplete(id int) error {
    if id <= 0 {
        return fmt.Errorf("invalid id: %d", id)
    }
    idx := tds.findIndexById(id)
    if idx == -1 {
        return fmt.Errorf("todo with id %d not found", id)
    }
    (*tds)[idx].IsComplete = true
    return nil
}

func (t TodoList) PrintList(showActiveOnly bool) {
	if len(t) == 0 {
		fmt.Println("Your to-do list is empty! Time to add a task.")
		return
	}

	headerFormat := "%-4s %-60s %-7s\n"

	// Print the header labels
	fmt.Printf(headerFormat, "ID", "TITLE", "STATUS")

	// Print a separator line to deferentiate header from items
	fmt.Println("---- ------------------------------------------------------------ -------")

    for _, todo := range t {
		// Skip completed tasks if showActiveOnly is true
		if showActiveOnly && todo.IsComplete {
			continue
		}
		// Determine the status string
		status := "[ ]"
		if todo.IsComplete {
			status = "[X]"
		}
        // Show the stable todo ID
        id := todo.Id
		itemFormat := "%4d %-60s %-7s\n"

		fmt.Printf(itemFormat, id, todo.Title, status)
	}
}

func PrintHelp() {
	helpText := `Todo CLI Application
	Usage:	 todo <command> [arguments]

	Commands:
		add <title>         Add a new todo with the specified title.
		complete <id>       Mark the todo with the given id as completed.
		delete <id>         Delete the todo with the given id.
		list                List all todos (both completed and incomplete).
		todos               List only incomplete todos.
		help                Show this help message.`

	fmt.Println(helpText)
}
