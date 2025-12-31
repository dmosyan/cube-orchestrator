package main

import (
	"fmt"
	"time"

	"github.com/dmosyan/cube-orchestrator/task"
	"github.com/dmosyan/cube-orchestrator/worker"
	"github.com/golang-collections/collections/queue"
	"github.com/google/uuid"
)

func main() {
	db := make(map[uuid.UUID]*task.Task)
	w := worker.Worker{
		Queue: *queue.New(),
		Db:    db,
	}

	t := task.Task{
		ID:    uuid.New(),
		Name:  "test-container-1",
		State: task.Scheduled,
		Image: "strm/helloworld-http",
	}

	// first time the worker will see the task
	fmt.Println("starting task")
	w.AddTask(t)
	result := w.RunTask()
	if result.Error != nil {
		panic(result.Error)
	}

	t.ContainerId = result.ContainerId

	fmt.Printf("task %s is running in container %s\n", t.ID, t.ContainerId)
	fmt.Println("Sleepy time")
	time.Sleep(time.Second * 30)

	fmt.Printf("stopping task %s\n", t.ID)
	t.State = task.Completed
	w.AddTask(t)
	result = w.RunTask()
	if result.Error != nil {
		panic(result.Error)
	}
}

// func createContainer() (*task.Docker, *task.DockerResult, error) {
// 	c := task.Config{
// 		Name:  "test-container-1",
// 		Image: "postgres:13",
// 		Env: []string{
// 			"POSTGRES_USER=cube",
// 			"POSTGRES_PASSWORD=secret",
// 		},
// 	}

// 	dc, err := client.NewClientWithOpts(client.FromEnv)
// 	if err != nil {
// 		fmt.Printf("Error when creating a new Docker Client: %v\n", err)
// 		return nil, nil, err
// 	}

// 	d := task.Docker{
// 		Client: dc,
// 		Config: c,
// 	}

// 	result := d.Run()
// 	if result.Error != nil {
// 		fmt.Printf("%v\n", result.Error)
// 		return nil, nil, result.Error
// 	}

// 	fmt.Printf("Container %s is running with config %v\n", result.ContainerId, c)
// 	return &d, &result, nil
// }

// // func stopContainer(d *task.Docker, id string) *task.DockerResult {
// // 	result := d.Stop(id)
// // 	if result.Error != nil {
// // 		fmt.Printf("%v\n", result.Error)
// // 		return nil
// // 	}

// // 	fmt.Printf("Container %s has been stopped and removed\n", result.ContainerId)
// // 	return &result
// // }
