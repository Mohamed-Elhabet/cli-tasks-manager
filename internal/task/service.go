package task

import "fmt"

type TaskService struct {
	tasks []Task
}

func (s *TaskService) AddTask(title string) {
	id := len(s.tasks) + 1
	task := Task{ID: id, Title: title, Status: "pending"}
	s.tasks = append(s.tasks, task)
	fmt.Println("tasks was added successfully", title)
}

func (s *TaskService) ShowTasks() {
	if len(s.tasks) == 0 {
		fmt.Println("there are no tasks")
		return
	}
	fmt.Println("\n ----Tasks List----")
	for _, t := range s.tasks {
		fmt.Printf("%d. %s (%s) \n", t.ID, t.Title, t.Status)
	}
}

func (s *TaskService) MarkDone(id int) {
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Status = "done"
			fmt.Println("Done task : ", s.tasks[i].Title)
			return
		}
	}
	fmt.Println("Can't find task")
}

func (s *TaskService) DeleteTask(id int) {
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			fmt.Println("Task was deleted : ", s.tasks[i].Title)
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return
		}
	}
	fmt.Println("Task number is not found")
}