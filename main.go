package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Task structure
type Task struct {
	Description string
	Completed   bool
}

var tasks []Task

// ---------- Core Functions ----------
// Add task
func addTask(reader *bufio.Reader) {
	fmt.Print("Enter task description: ")
	desc, _ := reader.ReadString('\n')
	desc = strings.TrimSpace(desc)

	if desc == "" {
		fmt.Println("Task cannot be empty.")
		return
	}

	tasks = append(tasks, Task{Description: desc, Completed: false})
	fmt.Println("Task added successfully!")
}

// display task
func displayTasks() {
	if len(tasks) == 0 {
		fmt.Println("No tasks available.")
		return
	}

	fmt.Println("\n--- To-Do List ---")
	for i, task := range tasks {
		status := "❌"
		if task.Completed {
			status = "✅"
		}
		fmt.Printf("%d. [%s] %s\n", i+1, status, task.Description)
	}
}

// remove task
func removeTask(reader *bufio.Reader) {
	displayTasks()
	if len(tasks) == 0 {
		return
	}

	fmt.Print("Enter task number to remove: ")
	input, _ := reader.ReadString('\n')
	index, err := strconv.Atoi(strings.TrimSpace(input))

	if err != nil || index < 1 || index > len(tasks) {
		fmt.Println("Invalid task number.")
		return
	}

	tasks = append(tasks[:index-1], tasks[index:]...)
	fmt.Println("Task removed successfully!")
}

// mark task done
func markTaskCompleted(reader *bufio.Reader) {
	displayTasks()
	if len(tasks) == 0 {
		return
	}

	fmt.Print("Enter task number to mark as completed: ")
	input, _ := reader.ReadString('\n')
	index, err := strconv.Atoi(strings.TrimSpace(input))

	if err != nil || index < 1 || index > len(tasks) {
		fmt.Println("Invalid task number.")
		return
	}

	tasks[index-1].Completed = true
	fmt.Println("Task marked as completed!")
}

// ---------- File Handling ----------

func saveToFile() {
	file, err := os.Create("tasks.json")
	if err != nil {
		fmt.Println("Error saving file:", err)
		return
	}
	defer file.Close()

	json.NewEncoder(file).Encode(tasks)
	fmt.Println("Tasks saved successfully!")
}

func loadFromFile() {
	file, err := os.Open("tasks.json")
	if err != nil {
		fmt.Println("No saved tasks found.")
		return
	}
	defer file.Close()

	json.NewDecoder(file).Decode(&tasks)
	fmt.Println("Tasks loaded successfully!")
}

// display the menu
func displayMenu() {
	fmt.Println("\n--- To-Do -List Menu ----")
	fmt.Println("1 Add task")
	fmt.Println("2 display task")
	fmt.Println("3 Mark the task as completed")
	fmt.Println("4 Remove task")
	fmt.Println("5 save tasks to the File")
	fmt.Println("6 Load the task from file")
	fmt.Println("7 Exit")
}

// ---------- Main ----------

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		displayMenu()
		fmt.Print("Choose an option: ")

		input, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(input)

		switch choice {
		case "1":
			addTask(reader)
		case "2":
			displayTasks()
		case "3":
			removeTask(reader)
		case "4":
			markTaskCompleted(reader)
		case "5":
			saveToFile()
		case "6":
			loadFromFile()
		case "7":
			fmt.Println("Exiting program. Goodbye!")
			return
		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}
