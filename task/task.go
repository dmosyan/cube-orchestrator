package task

import (
	"context"
	"io"
	"log"
	"math"
	"os"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
	"github.com/google/uuid"
	"github.com/moby/moby/pkg/stdcopy"
)

type Task struct {
	ID            uuid.UUID
	ContainerId   string
	Name          string
	State         State
	Image         string
	Cmd           []string
	Env           []string
	Memory        int64
	Disk          int64
	Cpu           float64
	ExposedPorts  nat.PortSet
	PortBindings  map[string]string
	RestartPolicy string
	StartTime     time.Time
	FinishTime    time.Time
}

type TaskEvent struct {
	ID        uuid.UUID
	State     State
	Timestamp time.Time
	Task      Task
}

type Config struct {
	Name          string
	AttachStdin   bool
	AttachStdout  bool
	AttachStderr  bool
	ExposedPorts  nat.PortSet
	PortBindings  map[string]string
	Cmd           []string
	Image         string
	Memory        int64
	Disk          int64
	Cpu           float64
	Env           []string
	RestartPolicy string // e.g., "", "always", "unless-stopped", "on-failure"
}

func NewConfig(t *Task) *Config {
	return &Config{
		Name:          t.Name,
		ExposedPorts:  t.ExposedPorts,
		PortBindings:  t.PortBindings,
		Cmd:           t.Cmd,
		Image:         t.Image,
		Env:           t.Env,
		Cpu:           t.Cpu,
		Memory:        t.Memory,
		Disk:          t.Disk,
		RestartPolicy: t.RestartPolicy,
	}
}

type Docker struct {
	Client *client.Client
	Config Config
}

func NewDocker(c *Config) *Docker {
	dc, _ := client.NewClientWithOpts(client.FromEnv)
	return &Docker{
		Client: dc,
		Config: *c,
	}
}

type DockerResult struct {
	Error       error
	Action      string // e.g., "start", "stop"
	ContainerId string
	Result      string // e.g., "success", "failure"
}

func (d *Docker) Run() DockerResult {
	ctx := context.Background()
	reader, err := d.Client.ImagePull(ctx, d.Config.Image, image.PullOptions{})
	if err != nil {
		log.Printf("Error pulling image: %s: %v\n", d.Config.Image, err)
		return DockerResult{Error: err}
	}
	io.Copy(os.Stdout, reader)

	rp := container.RestartPolicy{
		Name: container.RestartPolicyMode(d.Config.RestartPolicy),
	}

	r := container.Resources{
		Memory:   d.Config.Memory,
		NanoCPUs: int64(d.Config.Cpu * math.Pow(10, 9)),
	}

	cc := container.Config{
		Image:        d.Config.Image,
		Cmd:          d.Config.Cmd,
		Tty:          false,
		Env:          d.Config.Env,
		ExposedPorts: d.Config.ExposedPorts,
	}

	hc := container.HostConfig{
		RestartPolicy:   rp,
		Resources:       r,
		PortBindings:    portBindings(d.Config.PortBindings),
		PublishAllPorts: true,
	}

	resp, err := d.Client.ContainerCreate(ctx, &cc, &hc, nil, nil, d.Config.Name)
	if err != nil {
		log.Printf("Error creating container using image: %s: %v\n", d.Config.Image, err)
		return DockerResult{Error: err}
	}

	if err = d.Client.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		log.Printf("Error starting container: %s: %v\n", resp.ID, err)
		return DockerResult{Error: err}
	}

	out, err := d.Client.ContainerLogs(ctx, resp.ID, container.LogsOptions{ShowStdout: true, ShowStderr: true, Follow: true})
	if err != nil {
		log.Printf("Error getting logs for container: %s: %v\n", resp.ID, err)
	} else {
		go func() {
			defer out.Close()
			if _, err := stdcopy.StdCopy(os.Stdout, os.Stderr, out); err != nil {
				log.Printf("Error streaming logs for container: %s: %v\n", resp.ID, err)
			}
		}()
	}

	return DockerResult{
		ContainerId: resp.ID,
		Action:      "start",
		Result:      "success",
	}
}

func (d *Docker) Stop(containerId string) DockerResult {
	log.Printf("Attempting to stop container: %s\n", containerId)
	ctx := context.Background()

	err := d.Client.ContainerStop(ctx, containerId, container.StopOptions{})
	if err != nil {
		log.Printf("Error stopping container: %s: %v\n", containerId, err)
		return DockerResult{Error: err}
	}

	err = d.Client.ContainerRemove(ctx, containerId, container.RemoveOptions{})
	if err != nil {
		log.Printf("Error removing container %s: %v\n", containerId, err)
		return DockerResult{Error: err}
	}

	return DockerResult{Action: "stop", Result: "success", ContainerId: containerId, Error: nil}
}

func portBindings(bindings map[string]string) nat.PortMap {
	portMap := nat.PortMap{}
	for containerPort, hostPort := range bindings {
		proto, portNumber := nat.SplitProtoPort(containerPort)
		if proto == "" {
			proto = "tcp"
		}

		port, err := nat.NewPort(strings.ToLower(proto), portNumber)
		if err != nil {
			log.Printf("Invalid port binding %q -> %q: %v\n", containerPort, hostPort, err)
			continue
		}

		portMap[port] = []nat.PortBinding{{HostPort: hostPort}}
	}

	return portMap
}
