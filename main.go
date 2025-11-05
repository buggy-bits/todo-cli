package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// storage file name
const todoFileName = "todos.json"

func main() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		fmt.Println("Error: Could not find user config directory:", err)
		os.Exit(1)
	}

	// Create a folder for storing todos at  C:\Users\userName\AppData\Roaming\todo-cli
	appDir := filepath.Join(configDir, "todo-cli")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		fmt.Println("Error: Could not create app directory:", err)
		os.Exit(1)
	}
	//                              \todos.json
	dbPath := filepath.Join(appDir, todoFileName)

	if len(os.Args) < 2 {
		fmt.Println("Usage: todo <add|complete|delete|list> [arguments]")
		return
	}
	argsWithoutProg := os.Args[1:]
	operation := argsWithoutProg[0] // add, complete, delete, list, todos

    // Temporarily store data in memory here
    todos := TodoList{}
	storage := NewStorage[TodoList](dbPath)
	// Load the actual database file
	if err := storage.Load(&todos); err != nil {
		fmt.Println("Error: Could not load data file:", err)
		os.Exit(1)
	}

	switch operation {
	case "add":
		// add todo to storage
        if len(argsWithoutProg) < 2 {
            fmt.Println("Error: 'add' requires a title string.")
            return
        }
        title := strings.Join(argsWithoutProg[1:], " ")
		if title == "" {
			fmt.Println("Error: 'add' requires a title string.")
			return
		}
		todos.Add(title)
		// only save if new todo is added
		if err := storage.Save(todos); err != nil {
			fmt.Println("Error saving todos:", err)
			os.Exit(1)
		}
		fmt.Println("Todo added.")

    case "complete":
        // Mark the todo as completed by id
        if len(argsWithoutProg) < 2 {
            fmt.Println("Error: 'complete' requires the todo id.")
            return
        }
        id, err := strconv.Atoi(argsWithoutProg[1])
        if err != nil || id <= 0 {
            fmt.Println("Error: Invalid id. Please provide a positive number.")
            return
        }
        if err := todos.MarkComplete(id); err != nil {
            fmt.Println("Error:", err)
            return
        }
        // save to file
        if err := storage.Save(todos); err != nil {
            fmt.Println("Error saving todos:", err)
            os.Exit(1)
        }
        fmt.Println("Todo marked as completed.")

	case "list":
		// List all todos - both completed and incomplete
		todos.PrintList(false)

	case "todos":
		// List only incomplete todos
		todos.PrintList(true)

	case "delete":
		// Delete todo from the record
		if len(argsWithoutProg) < 2 {
            fmt.Println("Error: 'delete' requires the todo id.")
			return
		}

		idStr := argsWithoutProg[1]
		id, err := strconv.Atoi(idStr)
		if err != nil {
            fmt.Println("Error: Invalid id. Please provide a number.")
			return
		}

        if id <= 0 {
            fmt.Println("Error: Id must be a positive number.")
			return
		}

		if err := todos.Delete(id); err != nil {
			fmt.Println("Error:", err)
			return
		}

		if err := storage.Save(todos); err != nil {
			fmt.Println("Error saving todos:", err)
			os.Exit(1)
		}
		fmt.Println("Todo deleted.")

	case "help":
		PrintHelp()
	default:
        fmt.Println("Unknown command. Use 'todo help' for usage.")
	}

}
