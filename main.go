package main

import (
	"fmt"
	"example.com/todo/task"
)

var tasks []task.Task

func main() {
Loop:
	for {
		printAvailableChoices()
		choice := getUserChoice()
		switch choice {
		case 1:
			fmt.Print("LIST OF ALL TASKS")
			fmt.Println(tasks)

		case 2:
			fmt.Println("CHANGE STATUS OF TASK")

		case 3:
			fmt.Println("Add Task")
			newTaskData, err := task.GetUserData()
			if err != nil {
				fmt.Println(err)
			}
			newTask, err := task.New(newTaskData)
			if err != nil {
				fmt.Println(err)
			}
			tasks = append(tasks, *newTask)

		case 4:	
			fmt.Println("DELETE TASK")
		default:
			break Loop		
		}
	}
}

func printAvailableChoices() {
	fmt.Println("1. Get list of all tasks")
	fmt.Println("2. Change status of task")
	fmt.Println("3. Add task")
	fmt.Println("4. Delete task")
	fmt.Println("5. exit")
}

func getUserChoice() int {
	var value int
	fmt.Println("Enter your choice: ")
	fmt.Scan(&value)

	return value
}