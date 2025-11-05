<div align="center">
  <a href="https://github.com/buggy-bits/todo-">
      <img src="assets/go.png" alt="QR Hunt logo" width="300" height="300">
  </a>
</div>

<h3 align="center">Go Todo CLI</h3>


A simple, persistent CLI to-do list manager built with Go. It's designed to be minimal and run globally from any terminal location. All data is saved to a file in your user's standard configuration directory.

## Features

* Create, list, complete, and delete tasks.
* Persistent data storage, a local file acts as database.
* Clean and aligned terminal outputs.
* Automatic, cross-platform data file location (Windows, macOS, and Linux).
* Distributed as a single binary, no dependencies needed.

## My Learning Journey

This was my first real project while learning the Go programming language.  
I decided to make a simple CLI todo list app to get started.

Here’s what I learned:

1. **Reading User Input:**  
   I learned how to use `os.Args` to read commands from the terminal, like `add`, `list`, and `delete`.

2. **Saving Data with JSON:**  
   I used `encoding/json` to save and load my todos from a `todos.json` file using `os.ReadFile` and `os.WriteFile`.

3. **Building a Real Command:**  
   I learned the difference between `go run`, `go build`, and `go install`, and how to add my built `.exe` file to the system `PATH` so I could run it from anywhere.

4. **Cross-Platform File Storage:**  
   At first, the file saved in the wrong folder. Then I found `os.UserConfigDir()`, which gives the correct place to store data on any OS.

5. **Cleaner Output:**  
   I used `fmt.Printf` with width specifiers to make the todo list print in a neat, aligned way.

6. **Sharing the Project:**  
   I learned how to build my app for Windows, Linux, and macOS using `GOOS` and `GOARCH`, and how to upload them as GitHub releases.

Overall, this project helped me understand Go better, from file handling and JSON to building real, cross-platform CLI tools.


## Installation

You have two options to install this tool.

### Option 1: If Go is installed in your computer

If you have Go installed on your system, you can use `go install` to build and install the application directly.

1.  Open your terminal.
2.  Run the following command:

    ```bash
    go install [github.com/buggy-bits/todo-cli](https://github.com/buggy-bits/todo-cli@latest)
    ```

3.  This command will compile the code and place the executable in your `$GOPATH/bin` directory.

**Note:** The executable will be named after the repository (`todo-cli`). You can rename the file in your `$GOPATH/bin` folder to just `todo` to use the shorter command. 

(Just rename it to `todo.exe`, so that you can easily type it everytime. It was just a misundertanding at first but i just didn't fix it.)

### Option 2: Go is unavailable 

You can download a pre-compiled, standalone executable from the **Releases**.

1.  Go to the **[Releases]** page of this repository.
2.  Download the correct file for your operating system.
3.  Follow the instructions for your OS to make the command global:


### **Windows**

1. Download the file: `todo-windows-amd64.exe`.  
2. Rename the file to `todo.exe`.  
3. Create a permanent folder to store your CLI tools, for example: `C:\CLI-Tools`.  
4. Move `todo.exe` into this folder.  
5. Add this folder (`C:\CLI-Tools`) to your system’s `PATH` environment variable so you can run the command from anywhere.  
   - [Guide to add folder to PATH on Windows](https://www.architectryan.com/2018/03/17/add-to-the-path-on-windows-10/)

---

### **Linux**

1. Download the file: `todo-linux-amd64`.  
2. Rename the file to `todo`.  
3. Move the file to a directory that is in your PATH. A common choice is `/usr/local/bin`:  
   ```bash
   sudo mv todo /usr/local/bin/
   ```
4. Make the file executable:
    ```bash
    sudo chmod +x /usr/local/bin/todo
    ```
---

### **macOS**

1. Download the file: `todo-macos-amd64`.
2. Rename the file to `todo`.
3. Move the file to a directory in your PATH, such as `/usr/local/bin`:
    ```bash
    sudo mv todo /usr/local/bin/
    ```
4. Make the file executable:
    ```bash
    sudo chmod +x /usr/local/bin/todo
    ```
After completing these steps for your OS, you should be able to run the todo command from any terminal window.

## Screenshots

![Todo List in Terminal](assets/screenshots/1.png)

## Command Documentation

Once installed, you can use the `todo` command from any directory in your terminal.

| Command              | Description                                                    | Example                        |
| :------------------- | :------------------------------------------------------------- | :----------------------------- |
| `todo add "..."`     | Adds a new, active task to your list. The quotes are required. | `todo add "Buy milk and eggs"` |
| `todo todos`         | Displays all *active* (incomplete) tasks.                      | `todo todos`                   |
| `todo list`          | Displays *all* tasks, including completed ones.                | `todo list`                    |
| `todo complete [ID]` | Marks a task as complete by its ID number.                     | `todo complete 2`              |
| `todo delete [ID]`   | Permanently deletes a task by its ID number.                   | `todo delete 5`                |
| `todo help`          | Prints the help and usage message.                             | `todo help`                    |

The output for `list` and `todos` is formatted for readability

## Data Storage 

This application automatically stores its data in a single json file `todos.json` in the standard user configuration directory for your operating system. You do not need to find or configure this file.

The application creates a sub-directory named `todo-cli` to store its data.

| Operating System | Data File Path                                                      |
| :--------------- | :------------------------------------------------------------------ |
| **Windows**      | `C:\Users\<YourName>\AppData\Roaming\todo-cli\todos.json`           |
| **Linux**        | `/home/<YourName>/.config/todo-cli/todos.json`                      |
| **macOS**        | `/Users/<YourName>/Library/Application Support/todo-cli/todos.json` |


---

<p align="center">This project is a good and simple first step into learning Go.
</p>