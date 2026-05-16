package workerpool

type job func(data) (Result, error)
type data any
type Result any

type Task struct {
	Id int
	Fn job
}

func NewTask(id int, jobToDo job) Task {
	return Task{
		Id: id,
		Fn: jobToDo,
	}
}
