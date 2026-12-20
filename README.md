# Cube Orchestrator

Cube Orchestrator is a Go project for running tasks as Docker containers. A worker queues tasks, tracks their state in memory, and uses the Docker Engine API to pull images, start containers, stream their logs, and stop and remove them.

## Run the demo

You need Go 1.25.5 or later and a running Docker Engine.

Run the demo from the repository root.

```sh
export DOCKER_HOST="unix://$HOME/.rd/docker.sock"
go run main.go
```

## Developer guide

See [Application logic](docs/application-logic.md) for the task lifecycle, package responsibilities, and worker HTTP API behavior.
