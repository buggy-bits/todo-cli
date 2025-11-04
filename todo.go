package main

import (
	"fmt"
	"time"
)

type Todo struct {
	Title      string    `json:"title"`
	IsComplete bool      `json:"isCompleted"`
	CreatedAt  time.Time `json:"createdAt"`
}

type TodoList []Todo

func (tds *TodoList) Add(title string) {
	todo := Todo{
		Title:      title,
		IsComplete: false,
		CreatedAt:  time.Now(),
	}
	*tds = append(*tds, todo)
}

func (tds *TodoList) isValidIndex(index int) bool {
	return index >= 0 && index < len(*tds)
}

func (tds *TodoList) Delete(index int) error {
	if index < 0 || index >= len(*tds) {
		// Return an error instead of panicking
		return fmt.Errorf("invalid index: %d", index+1) // +1 to show user 1-based
	}

	// This is the slice deletion logic
	*tds = append((*tds)[:index], (*tds)[index+1:]...)
	return nil
}

func (tds *TodoList) MarkComplete(index int) error {
	if index < 0 || index >= len(*tds) {
		return fmt.Errorf("invalid index: %d", index+1)
	}

	(*tds)[index].IsComplete = true // Or whatever your logic is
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

	for i, todo := range t {
		// Skip completed tasks if showActiveOnly is true
		if showActiveOnly && todo.IsComplete {
			continue
		}
		// Determine the status string
		status := "[ ]"
		if todo.IsComplete {
			status = "[X]"
		}
		// 1-based index for the user (i + 1)
		id := i + 1
		itemFormat := "%4d %-60s %-7s\n"

		fmt.Printf(itemFormat, id, todo.Title, status)
	}
}
