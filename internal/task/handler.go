package task

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	// "strings"
	"todoapp/pkg/utils"
)

func RunCLI() {
	reader := bufio.NewReader(os.Stdin)
	service := TaskService{}

	for {
		fmt.Println("\n====== Task List======")
		fmt.Println("1. Enter Task")
		fmt.Println("2. Show Tasks")
		fmt.Println("3. Mark Done")
		fmt.Println("4. Delete Task")
		fmt.Println("5. Exit")
		fmt.Print("Choice: ")

		choiceLine, _ := reader.ReadString('\n')
		choiceLine = utils.CleanInput(choiceLine)
		choice, err := strconv.Atoi(choiceLine)

		if err != nil {
			fmt.Println("Please enter valid number")
			continue
		}

		switch choice {
		case 1:
			fmt.Println("Enter task")
			title, _ := reader.ReadString('\n')
			// title = strings.TrimSpace(title)
			title = utils.CleanInput(title)
			service.AddTask(title)

		case 2:
			service.ShowTasks()
		
		case 3:
			fmt.Print("Enter number of task to mark done")
			idLine, _ := reader.ReadString('\n')
			idLine = utils.CleanInput(idLine)
			id, _ := strconv.Atoi(idLine)
			service.MarkDone(id)

		case 4:
			fmt.Println("Enter number of task to delete")
			idLine, _ := reader.ReadString('\n')
			idLine = utils.CleanInput(idLine)
			id, _ := strconv.Atoi(idLine)
			service.DeleteTask(id)

		case 5:
			fmt.Println("Good Bye")
			return

		default:
			fmt.Println("Please enter valid choice")
		}
	}
}