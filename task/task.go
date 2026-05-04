package task

import (
	"fmt"
)

type Task struct {
	title       string
	description string
	status      string
	rank        string
}

func GetUserData() ([4]string, error) {
	taskDetails := [4]string{"title", "description", "status", "rank"}
	userData := [4]string{}
	
	for i:= 0 ; i < len(taskDetails) ; i++ {
		var value string
		fmt.Printf("Task %s: ", taskDetails[i])
		fmt.Scan(&value)
		userData[i] = value
	}
	return userData, nil
}

func New(data [4]string) (*Task, error) {
	return &Task{
		title: data[0],
		description: data[1],
		status: data[2],
		rank: data[3],
	}, nil
}