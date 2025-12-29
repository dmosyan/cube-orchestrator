package main

import (
	"fmt"
	"time"

	"github.com/dmosyan/cube-orchestrator/manager"
	"github.com/dmosyan/cube-orchestrator/node"
	"github.com/dmosyan/cube-orchestrator/task"
	"github.com/dmosyan/cube-orchestrator/worker"
	"github.com/docker/docker/client"
	"github.com/golang-collections/collections/queue"
	"github.com/google/uuid"
)

func main() {
	t := task.Task{
		ID:     uuid.New(),
		Name:   "Task-1",
		State:  task.Pending,
		Image:  "Image-1",
		Memory: 1024,
		Disk:   1,
	}

	te := task.TaskEvent{
		ID:        uuid.New(),
		State:     task.Pending,
		Timestamp: time.Now(),
		Task:      t,
	}

	fmt.Printf("task: %v\n", t)
	fmt.Printf("task event: %v\n", te)

	w := worker.Worker{
		Name:  "worker-1",
		Queue: *queue.New(),
		Db:    make(map[uuid.UUID]*task.Task),
	}

	fmt.Printf("worker: %v\n", w)
	w.CollectStats()
	w.StartTask(t)
	w.RunTask()
	w.StopTask(t)

	m := manager.Manager{
		Pending: *queue.New(),
		TaskDb:  make(map[string][]*task.Task),
		EventDb: make(map[string][]*task.TaskEvent),
		Workers: []string{},
	}

	fmt.Printf("manager: %v\n", m)
	m.SelectWorker()
	m.UpdateTasks()
	m.SendWork()

	n := node.Node{
		Name:   "node-1",
		Ip:     "192.168.1.1",
		Cores:  4,
		Memory: 1024,
		Disk:   25,
		Role:   "worker",
	}

	fmt.Printf("node: %v\n", n)

	fmt.Printf("Creating a test container\n")
	dockerTask, dockerResult, err := createContainer()
	if err != nil {
		fmt.Printf("Error when creating a new test container %v", err)
	}

	time.Sleep(time.Second * 5)
	fmt.Printf("Stopping the test container %s\n", dockerResult.ContainerId)
	_ = stopContainer(dockerTask, dockerResult.ContainerId)

}

func createContainer() (*task.Docker, *task.DockerResult, error) {
	c := task.Config{
		Name:  "test-container-1",
		Image: "postgres:13",
		Env: []string{
			"POSTGRES_USER=cube",
			"POSTGRES_PASSWORD=secret",
		},
	}

	dc, err := client.NewClientWithOpts(client.FromEnv)
	if err != nil {
		fmt.Printf("Error when creating a new Docker Client: %v\n", err)
		return nil, nil, err
	}

	d := task.Docker{
		Client: dc,
		Config: c,
	}

	result := d.Run()
	if result.Error != nil {
		fmt.Printf("%v\n", result.Error)
		return nil, nil, result.Error
	}

	fmt.Printf("Container %s is running with config %v\n", result.ContainerId, c)
	return &d, &result, nil
}

func stopContainer(d *task.Docker, id string) *task.DockerResult {
	result := d.Stop(id)
	if result.Error != nil {
		fmt.Printf("%v\n", result.Error)
		return nil
	}

	fmt.Printf("Container %s has been stopped and removed\n", result.ContainerId)
	return &result
}
